package collector

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/analogj/scrutiny/collector/pkg/detect"
	"github.com/analogj/scrutiny/pkg/secrets"
	smartmodel "github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/smartctl"
)

const (
	configKeySelfTestShortDays = "self_test.short_interval_days"
	configKeySelfTestLongDays  = "self_test.long_interval_days"
	configKeySelfTestMaxLong   = "self_test.max_concurrent_long"
	configKeySelfTestWindow    = "self_test.window"
	configKeySelfTestExclude   = "self_test.exclude"
	configKeySelfTestShortOnly = "self_test.short_only"
	configKeySelfTestStateFile = "self_test.state_file"
)

const (
	selfTestErrorType = "selftest"

	// ATA self-test types, without the captive bit (0x80).
	ataShortTest = 1
	ataLongTest  = 2

	// A drive keeps its last 21 tests. If short tests ran much more often than long ones,
	// they would push the last long test out of the log and a new one would start too early.
	maxShortTestsPerLong = 18

	ataHourPeriod = 65536
	// neverTested sorts drives without a completed long test first.
	neverTested = math.MaxInt64
)

// selfTestPlan decides which drives get a self-test at the end of one collection run. The
// drive's own log says when it was last tested. starts covers drives whose log cannot: some
// accept a test and never log it, and on some the hour counter has stopped.
type selfTestPlan struct {
	matched    map[string]bool
	starts     selfTestStarts
	stateFile  string
	window     *selfTestWindow
	exclude    []string
	shortOnly  []string
	candidates []selfTestCandidate
	shortDays  int64
	longDays   int64
	maxLong    int
	running    int
	mu         sync.Mutex
}

type selfTestCandidate struct {
	deviceID   string
	deviceName string
	deviceType string
	hour       int64 // power-on hours now
	longAge    int64
	unlogged   bool // the last test that was started is missing from the drive's log
	shortDue   bool
	longDue    bool
}

// selfTestWindow is a daily period in minutes after local midnight. It may cross midnight.
type selfTestWindow struct {
	start, end int
}

func parseSelfTestWindow(value string) (*selfTestWindow, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	from, to, _ := strings.Cut(value, "-")
	start, startErr := time.Parse("15:04", strings.TrimSpace(from))
	end, endErr := time.Parse("15:04", strings.TrimSpace(to))
	if startErr != nil || endErr != nil || start.Equal(end) {
		return nil, fmt.Errorf("%s must be two different times such as \"22:00-06:00\", not %q", configKeySelfTestWindow, value)
	}
	return &selfTestWindow{start: start.Hour()*60 + start.Minute(), end: end.Hour()*60 + end.Minute()}, nil
}

func (w *selfTestWindow) contains(now time.Time) bool {
	if w == nil {
		return true
	}
	minute := now.Hour()*60 + now.Minute()
	if w.start < w.end {
		return minute >= w.start && minute < w.end
	}
	return minute >= w.start || minute < w.end
}

// newSelfTestPlan reads the self_test settings. It returns nil when no interval is set,
// which is the default: Scrutiny then never starts a test.
func newSelfTestPlan(cfg config.Interface) (*selfTestPlan, error) {
	plan := &selfTestPlan{
		matched:   map[string]bool{},
		exclude:   cfg.GetStringSlice(configKeySelfTestExclude),
		shortOnly: cfg.GetStringSlice(configKeySelfTestShortOnly),
		shortDays: int64(cfg.GetInt(configKeySelfTestShortDays)),
		longDays:  int64(cfg.GetInt(configKeySelfTestLongDays)),
		maxLong:   cfg.GetInt(configKeySelfTestMaxLong),
	}
	if plan.shortDays == 0 && plan.longDays == 0 {
		return nil, nil
	}
	if plan.shortDays < 0 || plan.longDays < 0 {
		return nil, fmt.Errorf("%s and %s must not be negative", configKeySelfTestShortDays, configKeySelfTestLongDays)
	}
	if plan.shortDays > 0 && plan.longDays > maxShortTestsPerLong*plan.shortDays {
		return nil, fmt.Errorf("%s must be at most %d times %s, because a drive only remembers its last 21 tests",
			configKeySelfTestLongDays, maxShortTestsPerLong, configKeySelfTestShortDays)
	}
	if plan.maxLong < 1 {
		return nil, fmt.Errorf("%s must be at least 1", configKeySelfTestMaxLong)
	}
	window, err := parseSelfTestWindow(cfg.GetString(configKeySelfTestWindow))
	if err != nil {
		return nil, err
	}
	plan.window = window
	plan.stateFile = cfg.GetString(configKeySelfTestStateFile)
	if plan.stateFile == "" {
		if plan.stateFile, err = defaultSelfTestStateFile(); err != nil {
			return nil, fmt.Errorf("set %s: %w", configKeySelfTestStateFile, err)
		}
	}
	if plan.starts, err = loadSelfTestStarts(plan.stateFile); err != nil {
		return nil, err
	}
	return plan, nil
}

// selfTestStarts holds, by device ID and test type, the power-on hour of the last start.
type selfTestStarts map[string]map[int]int64

func (s selfTestStarts) set(deviceID string, kind int, hour int64) {
	if s[deviceID] == nil {
		s[deviceID] = map[int]int64{}
	}
	s[deviceID][kind] = hour
}

// defaultSelfTestStateFile uses the config directory of the Docker images, which is usually a
// volume, and otherwise the cache directory of the user that runs the collector.
func defaultSelfTestStateFile() (string, error) {
	if info, err := os.Stat(secrets.DefaultDir); err == nil && info.IsDir() {
		return filepath.Join(secrets.DefaultDir, ".self-tests.json"), nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "scrutiny", "self-tests.json"), nil
}

func loadSelfTestStarts(path string) (selfTestStarts, error) {
	starts := selfTestStarts{}
	data, err := os.ReadFile(path) // #nosec G304 -- the path comes from the collector's own config
	if os.IsNotExist(err) {
		return starts, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &starts)
	}
	if err != nil {
		return nil, fmt.Errorf("the self-test state file %s cannot be read: %w", path, err)
	}
	if starts == nil { // the file holds "null"
		starts = selfTestStarts{}
	}
	return starts, nil
}

func (p *selfTestPlan) save() error {
	data, err := json.Marshal(p.starts)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p.stateFile), 0o750); err != nil {
		return err
	}
	// Replace the file in one step, so a crash cannot leave half of it.
	temporary := p.stateFile + ".tmp"
	if err := os.WriteFile(temporary, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, p.stateFile)
}

// prepareSelfTests sets up the plan for this run. A mistake in the settings stops the
// self-tests, never the SMART collection.
func (mc *MetricsCollector) prepareSelfTests() {
	plan, err := newSelfTestPlan(mc.config)
	if err != nil {
		mc.logger.Errorf("No self-tests are started: %v", err)
		mc.ReportScanError(selfTestErrorType, fmt.Sprintf("no self-tests are started: %v", err), "")
	}
	mc.selfTests = plan
}

// lists reports whether a drive is named in entries, by serial number or device path.
func (p *selfTestPlan) lists(entries []string, serial, path string) bool {
	found := false
	for _, entry := range entries {
		name := strings.TrimSpace(entry)
		if name != "" && (strings.EqualFold(name, strings.TrimSpace(serial)) || name == path) {
			p.matched[entry] = true
			found = true
		}
	}
	return found
}

// observeSelfTests notes from one drive's SMART data whether it is testing and what is due.
func (mc *MetricsCollector) observeSelfTests(deviceID, deviceName, deviceType, payload string) {
	if mc.selfTests == nil {
		return
	}
	var info smartmodel.SmartInfo
	if err := json.Unmarshal([]byte(payload), &info); err != nil {
		mc.logger.Warnf("No self-test for %s: its SMART data could not be read: %v", deviceName, err)
		return
	}
	candidate := selfTestCandidate{deviceID: deviceID, deviceName: deviceName, deviceType: deviceType}
	if skipped := mc.selfTests.add(&candidate, &info); skipped != "" {
		mc.logger.Infof("Self-test skipped on %s: %s", deviceName, skipped)
	}
	if candidate.unlogged {
		const reason = "a self-test was started, but its result is not in the drive's self-test log"
		mc.logger.Warnf("%s: %s", deviceName, reason)
		mc.ReportDeviceError(deviceID, selfTestErrorType, reason)
	}
}

// add records a drive in the plan. skipped says why a drive cannot be tested in this run.
func (p *selfTestPlan) add(candidate *selfTestCandidate, info *smartmodel.SmartInfo) (skipped string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	path := detect.DeviceFullPath(candidate.deviceName)
	excluded := p.lists(p.exclude, info.SerialNumber, path)
	shortOnly := p.lists(p.shortOnly, info.SerialNumber, path)

	// The status does not say which kind of test is running, so any test counts as a long one.
	if info.AtaSmartData.SelfTest.Status.Value>>4 == 0xf {
		p.running++
		return "it is already running one"
	}
	if excluded {
		return "it is in self_test.exclude"
	}
	selfTestLog := &info.AtaSmartSelfTestLog
	if info.Device.Protocol != "ATA" || !info.AtaSmartData.Capabilities.SelfTestsSupported ||
		(selfTestLog.Standard.Revision == 0 && selfTestLog.Extended.Revision == 0) {
		return "only ATA drives with a self-test log are supported"
	}

	candidate.hour = info.PowerOnTime.Hours
	if candidate.hour <= 0 {
		return "it reports no power-on hours"
	}
	p.due(candidate, selfTestLog.Entries())
	if candidate.longDue && info.Smartctl.ExitStatus&smartctl.ExitDiskFailing != 0 {
		shortOnly = true
		skipped = "a long test could make it worse, because the drive reports that it is failing"
	}
	candidate.longDue = candidate.longDue && !shortOnly
	if candidate.shortDue || candidate.longDue {
		p.candidates = append(p.candidates, *candidate)
	}
	return skipped
}

// selfTestAges holds the power-on hours since the last test of one kind: the last one that
// completed, and the last one that was tried.
type selfTestAges struct {
	completed, tried int64
}

func (a *selfTestAges) add(age int64, completed bool) {
	a.tried = min(a.tried, age)
	if completed {
		a.completed = min(a.completed, age)
	}
}

// due compares the last tests of a drive with the intervals.
func (p *selfTestPlan) due(candidate *selfTestCandidate, entries []smartmodel.AtaSmartSelfTestLogEntry) {
	short, long, known := p.loggedAges(entries, candidate.hour)

	for _, kind := range []int{ataShortTest, ataLongTest} {
		days := p.shortDays
		if kind == ataLongTest {
			days = p.longDays
		}
		if days == 0 {
			continue
		}
		started, ok := p.starts[candidate.deviceID][kind]
		if !known && (!ok || started > candidate.hour) {
			// Count from now. Starting a test at once could repeat on every run if the
			// state file does not last.
			p.starts.set(candidate.deviceID, kind, candidate.hour)
			started, ok = candidate.hour, true
		}
		if !ok || started > candidate.hour {
			continue
		}
		age := candidate.hour - started
		ages := &short
		if kind == ataLongTest {
			ages = &long
		}
		// The log has the test, with its real result. It can round to an hour earlier.
		if known && ages.tried <= age+1 {
			continue
		}
		// Later on, newer tests may have pushed it out of the log.
		candidate.unlogged = candidate.unlogged || (known && age < (days+1)*24)
		ages.add(age, true)
		if kind == ataLongTest {
			short.add(age, true)
		}
	}

	candidate.longAge = long.completed
	candidate.shortDue = selfTestDue(p.shortDays, short)
	candidate.longDue = selfTestDue(p.longDays, long)
}

// loggedAges reads the drive's newest-first log. known is false when the log does not say how
// old a test is.
func (p *selfTestPlan) loggedAges(entries []smartmodel.AtaSmartSelfTestLogEntry, powerOnHours int64) (short, long selfTestAges, known bool) {
	never := selfTestAges{completed: neverTested, tried: neverTested}
	short, long = never, never
	// Some drives log every test with the same hour.
	if len(entries) >= 3 && entries[0].LifetimeHours == entries[1].LifetimeHours && entries[1].LifetimeHours == entries[2].LifetimeHours {
		return never, never, false
	}
	for i := range entries {
		kind := entries[i].Type.Value & 0x7f
		if kind != ataShortTest && kind != ataLongTest {
			continue
		}
		// Older entries do not matter once every scheduled kind has a completed test.
		if (p.shortDays == 0 || short.completed != neverTested) && (p.longDays == 0 || long.completed != neverTested) {
			break
		}
		age, ok := selfTestAge(int64(entries[i].LifetimeHours), powerOnHours)
		if !ok {
			return never, never, false
		}
		// 1 to 3 are tests that were aborted, interrupted or could not finish.
		result := entries[i].Status.Value >> 4
		completed := result == 0 || result > 3
		// A long test covers what a short one does.
		short.add(age, completed)
		if kind == ataLongTest {
			long.add(age, completed)
		}
	}
	return short, long, true
}

// selfTestDue allows one hour of rounding, so a daily run does not slip by a day. A test
// that did not finish is tried again after a day.
func selfTestDue(days int64, ages selfTestAges) bool {
	return days > 0 && ages.completed >= days*24-1 && ages.tried >= 23
}

// selfTestAge returns the power-on hours since a test. The log has 16 bits for the hour: most
// drives start again at 0 and some stop at 65,535, where the age can no longer be known.
func selfTestAge(loggedHour, powerOnHours int64) (age int64, known bool) {
	if loggedHour == ataHourPeriod-1 && powerOnHours >= ataHourPeriod-1 {
		return 0, false
	}
	age = powerOnHours - loggedHour
	if age == -1 {
		return 0, true // the two counters round differently
	}
	if age < 0 && powerOnHours < ataHourPeriod {
		return 0, false
	}
	return (age%ataHourPeriod + ataHourPeriod) % ataHourPeriod, true
}

// startSelfTests starts the tests that are due, after every drive has been read.
func (mc *MetricsCollector) startSelfTests(now time.Time) {
	plan := mc.selfTests
	if plan == nil {
		return
	}
	for _, entry := range slices.Concat(plan.exclude, plan.shortOnly) {
		if !plan.matched[entry] {
			mc.logger.Warnf("%q in the self_test settings matches no drive read in this run; use a serial number or device path", entry)
		}
	}
	// Without a record of its start, a test that the drive never logs would repeat on every run.
	if err := plan.save(); err != nil {
		reason := fmt.Sprintf("no self-tests are started, because %s cannot be written: %v", plan.stateFile, err)
		mc.logger.Error(reason)
		mc.ReportScanError(selfTestErrorType, reason, "")
		return
	}
	if !plan.window.contains(now) {
		mc.logger.Debugf("%d drives are due for a self-test, but it is outside self_test.window", len(plan.candidates))
		return
	}

	// The drive that has waited longest gets the next free long test.
	slices.SortFunc(plan.candidates, func(a, b selfTestCandidate) int {
		return cmp.Or(cmp.Compare(b.longAge, a.longAge), cmp.Compare(a.deviceName, b.deviceName))
	})
	for i := range plan.candidates {
		candidate := &plan.candidates[i]
		if candidate.longDue && plan.running < plan.maxLong {
			if mc.startSelfTest(candidate, ataLongTest) {
				plan.running++
			}
			continue
		}
		if candidate.longDue {
			mc.logger.Infof("Long self-test for %s waits: %d of %d are running", candidate.deviceName, plan.running, plan.maxLong)
		}
		if candidate.shortDue {
			mc.startSelfTest(candidate, ataShortTest)
		}
	}
}

// startSelfTest starts one test and reports whether the drive is now testing.
func (mc *MetricsCollector) startSelfTest(candidate *selfTestCandidate, testType int) bool {
	kind := "short"
	if testType == ataLongTest {
		kind = "long"
	}
	fullDeviceName := detect.DeviceFullPath(candidate.deviceName)
	args := detect.AppendDeviceTypeArgs([]string{"-t", kind}, mc.config.GetDeviceOverrides(), fullDeviceName, candidate.deviceType)
	args = append(args, fullDeviceName)

	timeout := time.Duration(mc.config.GetInt("commands.metrics_smartctl_timeout")) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	output, err := mc.shell.CommandContext(ctx, mc.logger, mc.config.GetString(configKeySmartctlBin), args, "", os.Environ())
	if err == nil {
		mc.logger.Infof("Started a %s self-test on %s", kind, candidate.deviceName)
		mc.selfTests.starts.set(candidate.deviceID, testType, candidate.hour)
		if saveErr := mc.selfTests.save(); saveErr != nil {
			mc.logger.Errorf("Could not record the self-test start in %s: %v", mc.selfTests.stateFile, saveErr)
		}
		return true
	}
	// smartctl refuses by itself when another program started a test since the drive was read.
	if strings.Contains(output, "without aborting current test") {
		mc.logger.Infof("%s is already running a self-test", candidate.deviceName)
		return true
	}
	lines := strings.Split(strings.TrimSpace(output), "\n")
	reason := fmt.Sprintf("the %s self-test did not start: %v: %s", kind, err, strings.TrimSpace(lines[len(lines)-1]))
	mc.logger.Errorf("%s: %s", candidate.deviceName, reason)
	mc.ReportDeviceError(candidate.deviceID, selfTestErrorType, reason)
	return false
}
