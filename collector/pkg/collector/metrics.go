package collector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/analogj/scrutiny/collector/pkg/common/shell"
	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/analogj/scrutiny/collector/pkg/detect"
	"github.com/analogj/scrutiny/collector/pkg/emmc"
	collectorerrors "github.com/analogj/scrutiny/collector/pkg/errors"
	"github.com/analogj/scrutiny/collector/pkg/models"
	smartmodel "github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/smartctl"
	"github.com/sirupsen/logrus"
)

const configKeySmartctlBin = "commands.metrics_smartctl_bin"
const configKeyMetricsParallelism = "commands.metrics_parallelism"
const configKeyMetricsAPIRetryCount = "commands.metrics_api_retry_count"
const configKeyMetricsAPIRetryDelay = "commands.metrics_api_retry_delay"

// lowPowerSkipPattern matches the message smartctl prints when `-n <mode>` makes it
// skip a drive that is in a low-power state, for example
// "Device is in STANDBY mode, exit(2)". The exit status is 2 by default and N with
// `-n standby,N`, so the message, not the status, identifies the skip.
var lowPowerSkipPattern = regexp.MustCompile(`Device is in (\S+) mode, exit\(\d+\)`)

type MetricsCollector struct {
	config config.Interface
	BaseCollector
	apiEndpoint *url.URL
	shell       shell.Interface

	// selfTests is set for the duration of one run, and nil when no self-tests are scheduled.
	selfTests *selfTestPlan

	emmcHost       emmc.Host
	readEmmcHealth func(path string) (smartmodel.EmmcHealth, error)
}

func CreateMetricsCollector(appConfig config.Interface, logger *logrus.Entry, apiEndpoint string) (MetricsCollector, error) {
	apiEndpointUrl, err := url.Parse(apiEndpoint)
	if err != nil {
		return MetricsCollector{}, err
	}

	sc := MetricsCollector{
		config:      appConfig,
		apiEndpoint: apiEndpointUrl,
		BaseCollector: BaseCollector{
			logger:     logger,
			httpClient: NewAuthHTTPClient(appConfig.GetAPITimeout(), appConfig.GetAPIToken()),
		},
		shell:          shell.Create(),
		readEmmcHealth: emmc.ReadHealth,
	}

	return sc, nil
}

func (mc *MetricsCollector) Run() error {
	err := mc.Validate()
	if err != nil {
		return err
	}

	apiEndpoint, _ := url.Parse(mc.apiEndpoint.String())
	apiEndpoint, _ = apiEndpoint.Parse("api/devices/register") //this acts like filepath.Join()

	deviceRespWrapper := new(models.DeviceWrapper)

	deviceDetector := detect.Detect{
		Logger:   mc.logger,
		Config:   mc.config,
		EmmcHost: mc.emmcHost,
	}
	rawDetectedStorageDevices, err := deviceDetector.Start()
	if err != nil {
		mc.ReportScanError("scan", err.Error(), "")
		return err
	}

	// Devices that could not be identified are not registered, but the failure must still
	// raise a collector error every cycle.
	mc.reportSkipped(deviceDetector.Skipped)
	rawDetectedStorageDevices = append(rawDetectedStorageDevices, deviceDetector.EmmcDevices()...)

	mc.logger.Infoln("Sending detected devices to API, for filtering & validation")
	detectedStorageDevices := rawDetectedStorageDevices
	jsonObj, _ := json.Marshal(detectedStorageDevices)
	mc.logger.Debugf("Detected devices: %v", string(jsonObj))
	err = mc.postJson(apiEndpoint.String(), models.DeviceWrapper{
		Data: detectedStorageDevices,
	}, &deviceRespWrapper)
	if err != nil {
		return err
	}

	if !deviceRespWrapper.Success {
		mc.logger.Errorln("An error occurred while retrieving filtered devices")
		mc.logger.Debugln(deviceRespWrapper)
		return collectorerrors.ApiServerCommunicationError("An error occurred while retrieving filtered devices")
	} else {
		mc.logger.Debugln(deviceRespWrapper)
		mc.collectAll(deviceRespWrapper.Data)
		mc.logger.Infoln("Main: Completed")
	}

	return nil
}

// reportSkipped posts one scan error per device that could not be identified.
func (mc *MetricsCollector) reportSkipped(skipped []detect.SkippedDevice) {
	for _, s := range skipped {
		mc.ReportScanError("info", s.Reason, s.DeviceName)
	}
}

// collectAll collects every device through a bounded worker pool.
func (mc *MetricsCollector) collectAll(devices []models.Device) {
	// Bounded worker pool. The slot is taken before the goroutine starts, so with the
	// default parallelism of 1 devices are collected one at a time in response order.
	parallelism := mc.config.GetInt(configKeyMetricsParallelism)
	if parallelism < 1 {
		parallelism = 1
	}
	wait := time.Duration(mc.config.GetInt("commands.metrics_smartctl_wait")) * time.Second
	mc.prepareSelfTests()
	slots := make(chan struct{}, parallelism)
	var wg sync.WaitGroup
	for ndx := range devices {
		device := &devices[ndx]
		// Use device_id as the primary identifier for API calls.
		// Fall back to WWN for compatibility with older backends that do not return device_id.
		deviceIdentifier := device.DeviceID
		if deviceIdentifier == "" {
			deviceIdentifier = device.WWN
		}
		slots <- struct{}{}
		wg.Add(1)
		go func(id, name, deviceType string) {
			defer wg.Done()
			defer func() { <-slots }()
			mc.Collect(id, name, deviceType)
			if wait > 0 {
				time.Sleep(wait)
			}
		}(deviceIdentifier, device.DeviceName, device.DeviceType)
	}
	wg.Wait()
	mc.startSelfTests(time.Now())
}

func (mc *MetricsCollector) Validate() error {
	mc.logger.Infoln("Verifying required tools")
	_, lookErr := exec.LookPath(mc.config.GetString(configKeySmartctlBin))

	if lookErr != nil {
		return collectorerrors.DependencyMissingError(fmt.Sprintf("%s binary is missing", mc.config.GetString(configKeySmartctlBin)))
	}

	mc.checkAppArmor()

	return nil
}

// checkAppArmor reads /proc/self/attr/apparmor/current (or the legacy
// /proc/self/attr/current) to determine if the container is confined by
// AppArmor. When the default docker-default profile is active, smartctl
// may fail with permission errors even when SYS_RAWIO and SYS_ADMIN
// capabilities are granted. This method logs a warning with remediation
// steps so users do not have to debug cryptic ioctl failures.
func (mc *MetricsCollector) checkAppArmor() {
	// Try the modern path first, then fall back to the legacy path.
	paths := []string{
		"/proc/self/attr/apparmor/current",
		"/proc/self/attr/current",
	}

	var profile string
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		profile = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(string(data)), "(enforce)"))
		break
	}

	if profile == "" || profile == "unconfined" {
		mc.logger.Debugln("AppArmor: not confined or not available")
		return
	}

	mc.logger.Infof("AppArmor: running under profile %q", profile)

	if profile == "docker-default" || profile == "cri-containerd.apparmor.d" {
		mc.logger.Warnln("AppArmor: the container is using the default Docker/containerd profile. If smartctl reports permission errors, check host audit logs, device mappings, and capabilities.")
		mc.logger.Warnln("AppArmor: apply the custom scrutiny-collector profile only after confirming a policy denial.")
		mc.logger.Warnln("AppArmor: see https://github.com/Starosdev/scrutiny/blob/master/docs/TROUBLESHOOTING_APPARMOR.md for details.")
	}
}

// hintAppArmorOnDeviceOpenFailure logs an additional hint when smartctl
// fails to open a device (exit code bit 0x02). On AppArmor-confined
// systems this is the most common symptom.
func (mc *MetricsCollector) hintAppArmorOnDeviceOpenFailure(deviceName string) {
	data, err := os.ReadFile("/proc/self/attr/apparmor/current")
	if err != nil {
		data, err = os.ReadFile("/proc/self/attr/current")
	}
	if err != nil {
		return
	}
	profile := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(string(data)), "(enforce)"))
	if profile != "" && profile != "unconfined" {
		mc.logger.Warnf("AppArmor: device open failure for %s may be caused by AppArmor profile %q blocking raw device I/O", deviceName, profile)
		mc.logger.Warnln("AppArmor: see https://github.com/Starosdev/scrutiny/blob/master/docs/TROUBLESHOOTING_APPARMOR.md")
	}
}

// func (mc *MetricsCollector) Collect(wg *sync.WaitGroup, deviceID string, deviceName string, deviceType string) {
func (mc *MetricsCollector) Collect(deviceID string, deviceName string, deviceType string) {
	//defer wg.Done()
	if len(deviceID) == 0 {
		mc.logger.Errorf("no device identifier detected for %s. Skipping collection for this device (no data association possible).\n", deviceName)
		mc.ReportScanError("info", fmt.Sprintf("no WWN detected for device %s; smartctl --info may have failed", deviceName), deviceName)
		return
	}
	if deviceType == emmc.DeviceType {
		mc.collectEmmc(deviceID, deviceName)
		return
	}
	mc.logger.Infof("Collecting smartctl results for %s\n", deviceName)

	fullDeviceName := detect.DeviceFullPath(deviceName)
	args := strings.Split(mc.config.GetCommandMetricsSmartArgs(fullDeviceName), " ")
	args = detect.AppendDeviceTypeArgs(args, mc.config.GetDeviceOverrides(), fullDeviceName, deviceType)
	args = append(args, fullDeviceName)

	timeout := time.Duration(mc.config.GetInt("commands.metrics_smartctl_timeout")) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	result, err := mc.shell.CommandContext(ctx, mc.logger, mc.config.GetString(configKeySmartctlBin), args, "", os.Environ())
	resultBytes := []byte(result)
	// fixes #911: a drive skipped by `-n standby` is asleep, not failing. It keeps
	// its last good data, so skip it without an error report.
	if match := lowPowerSkipPattern.FindStringSubmatch(result); match != nil {
		mc.logger.Infof("smartctl skipped %s because it is in %s mode (-n option); keeping its last collected data", deviceName, match[1])
		return
	}
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode := exitError.ExitCode()
			// Only a command line parse error or a device open failure mean the
			// JSON output cannot be trusted. Every other bit describes a condition
			// of the disk, and the payload is still complete. See
			// webapp/backend/pkg/smartctl for the bit definitions.
			if smartctl.IsFatal(exitCode) {
				mc.logger.Errorf("smartctl returned a fatal error code (%d) while processing %s", exitCode, deviceName)
				mc.LogSmartctlExitCode(exitCode, deviceName)
				if exitCode&smartctl.ExitDeviceOpenFailed != 0 {
					mc.hintAppArmorOnDeviceOpenFailure(deviceName)
				}
				mc.ReportDeviceError(deviceID, "xall", fmt.Sprintf("smartctl exited with fatal code %d while reading %s", exitCode, deviceName))
				return
			}
			mc.logger.Warnf("smartctl returned a non-fatal exit code (%d) while processing %s; data will still be published", exitCode, deviceName)
			mc.LogSmartctlExitCode(exitCode, deviceName)
		} else {
			mc.logger.Errorf("error while attempting to execute smartctl: %s\n", deviceName)
			mc.logger.Errorf("ERROR MESSAGE: %v", err)
			mc.logger.Errorf("IGNORING RESULT: %v", result)
			mc.ReportDeviceError(deviceID, "xall", err.Error())
			return
		}
	}

	mc.observeSelfTests(deviceID, deviceName, deviceType, result)

	// Attempt FARM log collection if enabled
	if mc.config.GetBool("commands.metrics_farm_enabled") {
		resultBytes = mc.collectAndMergeFarm(resultBytes, fullDeviceName, deviceType, deviceName)
	}

	if err := mc.Publish(deviceID, resultBytes); err != nil {
		mc.logger.Errorf("Failed to publish SMART data for %s: %v", deviceName, err)
	}
}

// collectAndMergeFarm runs a second smartctl call to collect the Seagate FARM log
// and merges it into the main SMART JSON payload. Returns the original payload
// unmodified if FARM collection fails or the drive does not support FARM.
func (mc *MetricsCollector) collectAndMergeFarm(smartJson []byte, fullDeviceName string, deviceType string, deviceName string) []byte {
	farmArgs := strings.Split(mc.config.GetString("commands.metrics_farm_args"), " ")
	farmArgs = detect.AppendDeviceTypeArgs(farmArgs, mc.config.GetDeviceOverrides(), fullDeviceName, deviceType)
	farmArgs = append(farmArgs, fullDeviceName)

	farmTimeout := time.Duration(mc.config.GetInt("commands.metrics_smartctl_timeout")) * time.Second
	farmCtx, farmCancel := context.WithTimeout(context.Background(), farmTimeout)
	defer farmCancel()
	farmResult, farmErr := mc.shell.CommandContext(farmCtx, mc.logger, mc.config.GetString(configKeySmartctlBin), farmArgs, "", os.Environ())
	if farmErr != nil {
		mc.logger.Debugf("FARM log collection failed for %s (drive may not support FARM): %v", deviceName, farmErr)
		return smartJson
	}

	// Parse FARM JSON and check if supported
	var farmMap map[string]interface{}
	if unmarshalErr := json.Unmarshal([]byte(farmResult), &farmMap); unmarshalErr != nil {
		mc.logger.Debugf("Failed to parse FARM JSON for %s: %v", deviceName, unmarshalErr)
		return smartJson
	}

	farmLog, ok := farmMap["seagate_farm_log"]
	if !ok {
		mc.logger.Debugf("No seagate_farm_log key in FARM output for %s", deviceName)
		return smartJson
	}

	// Check the supported field
	if farmLogMap, ok := farmLog.(map[string]interface{}); ok {
		if supported, ok := farmLogMap["supported"].(bool); ok && !supported {
			mc.logger.Debugf("FARM log not supported for %s", deviceName)
			return smartJson
		}
	}

	// Merge FARM data into SMART JSON
	var smartMap map[string]interface{}
	if unmarshalErr := json.Unmarshal(smartJson, &smartMap); unmarshalErr != nil {
		mc.logger.Debugf("Failed to parse SMART JSON for FARM merge on %s: %v", deviceName, unmarshalErr)
		return smartJson
	}

	smartMap["seagate_farm_log"] = farmLog
	merged, mergeErr := json.Marshal(smartMap)
	if mergeErr != nil {
		mc.logger.Debugf("Failed to marshal merged SMART+FARM JSON for %s: %v", deviceName, mergeErr)
		return smartJson
	}

	mc.logger.Infof("Successfully collected and merged FARM log for %s", deviceName)
	return merged
}

func (mc *MetricsCollector) Publish(deviceID string, payload []byte) error {
	mc.logger.Infof("Publishing smartctl results for %s\n", deviceID)

	apiEndpoint, _ := url.Parse(mc.apiEndpoint.String())
	apiEndpoint, _ = apiEndpoint.Parse(fmt.Sprintf("api/device/%s/smart", strings.ToLower(deviceID)))

	maxAttempts := mc.config.GetInt(configKeyMetricsAPIRetryCount) + 1
	retryDelay := time.Duration(mc.config.GetInt(configKeyMetricsAPIRetryDelay)) * time.Second

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		lastErr = mc.publishOnce(apiEndpoint.String(), payload)
		if lastErr == nil {
			return nil
		}

		if !isRetriablePublishError(lastErr) || attempt == maxAttempts {
			mc.logger.Errorf("An error occurred while publishing SMART data for device (%s): %v", deviceID, lastErr)
			return lastErr
		}

		delay := publishRetryBackoff(retryDelay, attempt)
		mc.logger.Warnf("Retrying SMART publish for device (%s) after attempt %d/%d failed: %v", deviceID, attempt, maxAttempts, lastErr)
		if delay > 0 {
			time.Sleep(delay)
		}
	}

	return lastErr
}

func (mc *MetricsCollector) publishOnce(endpoint string, payload []byte) error {
	resp, err := mc.httpClient.Post(endpoint, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return err
	}
	defer drainAndClose(resp.Body)

	if err := validateAPIResponse(mc.logger, resp); err != nil {
		return err
	}

	return nil
}

func isRetriablePublishError(err error) bool {
	statusErr, ok := err.(*httpStatusError)
	if !ok {
		return true
	}

	switch statusErr.StatusCode {
	case 408, 425, 429, 500, 502, 503, 504:
		return true
	default:
		return false
	}
}

func publishRetryBackoff(baseDelay time.Duration, attempt int) time.Duration {
	if baseDelay <= 0 || attempt <= 0 {
		return 0
	}
	return baseDelay * time.Duration(1<<(attempt-1))
}

// collectorErrorPayload is the JSON body sent to the backend collector-error endpoints.
type collectorErrorPayload struct {
	ErrorType    string `json:"error_type"`
	ErrorMessage string `json:"error_message"`
	// DeviceName is an optional hint used when no WWN is available (scan/info errors).
	DeviceName string `json:"device_name,omitempty"`
	// HostID tells the backend which host a scan error came from; device errors resolve it from the device.
	HostID string `json:"host_id,omitempty"`
}

// ReportDeviceError posts a collector error to /api/device/:id/collector-error.
// deviceID may be a device_id (UUID) or a legacy WWN; the backend accepts both.
// Errors from this call are logged but do not abort the collection run.
func (mc *MetricsCollector) ReportDeviceError(deviceID string, errorType string, errorMessage string) {
	if deviceID == "" {
		mc.logger.Debugf("Cannot report device error without device identifier; skipping")
		return
	}
	apiEndpoint, _ := url.Parse(mc.apiEndpoint.String())
	apiEndpoint, _ = apiEndpoint.Parse(fmt.Sprintf("api/device/%s/collector-error", strings.ToLower(deviceID)))

	body := collectorErrorPayload{ErrorType: errorType, ErrorMessage: errorMessage}
	var result map[string]interface{}
	if err := mc.postJson(apiEndpoint.String(), body, &result); err != nil {
		mc.logger.Warnf("Failed to report collector device error for %s: %v", deviceID, err)
	}
}

// ReportScanError posts a collector scan-level error to /api/collector/scan-error.
// deviceName is an optional hint included in the payload so the backend can produce
// a more informative notification subject when no WWN is available.
// Errors from this call are logged but do not abort the collection run.
func (mc *MetricsCollector) ReportScanError(errorType string, errorMessage string, deviceName string) {
	apiEndpoint, _ := url.Parse(mc.apiEndpoint.String())
	apiEndpoint, _ = apiEndpoint.Parse("api/collector/scan-error")

	body := collectorErrorPayload{ErrorType: errorType, ErrorMessage: errorMessage, DeviceName: deviceName, HostID: mc.config.GetHostID()}
	var result map[string]interface{}
	if err := mc.postJson(apiEndpoint.String(), body, &result); err != nil {
		mc.logger.Warnf("Failed to report collector scan error: %v", err)
	}
}
