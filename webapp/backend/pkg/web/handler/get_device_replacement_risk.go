package handler

import (
	"math"
	"net/http"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/thresholds"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// GetDeviceReplacementRisk computes and returns a replacement risk score for the
// given device based on its latest SMART data, plus a trend bonus derived from
// the rate of change observed over the requested time window.
//
// Query parameters:
//   - trend_window: time window for rate-of-change analysis ("7d", "30d", "90d").
//     Defaults to "30d".
//
// Response: models.ReplacementRiskResponse, with null data for an eMMC chip.
func GetDeviceReplacementRisk(c *gin.Context) {
	logger := c.MustGet("LOGGER").(*logrus.Entry)
	deviceRepo := c.MustGet("DEVICE_REPOSITORY").(database.DeviceRepo)
	appConfig := c.MustGet("CONFIG").(config.Interface)

	device, err := ResolveDevice(c, logger, deviceRepo)
	if err != nil {
		return
	}

	// There are no risk weights for eMMC. A score of 0 would read as healthy, so send none.
	if device.IsEmmc() {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
		return
	}

	trendWindowParam := c.DefaultQuery("trend_window", string(models.TrendWindow30Days))
	trendWindow := models.TrendWindow(trendWindowParam)
	switch trendWindow {
	case models.TrendWindow7Days, models.TrendWindow30Days, models.TrendWindow90Days:
		// valid
	default:
		trendWindow = models.TrendWindow30Days
	}

	// Latest SMART snapshot for static attribute scoring.
	latestResults, err := deviceRepo.GetLatestSmartSubmission(c, device.DeviceID)
	if err != nil {
		logger.Errorln("An error occurred retrieving latest SMART submission for replacement risk", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	var latestAttrs map[string]measurements.SmartAttribute
	if len(latestResults) > 0 {
		latestAttrs = latestResults[0].Attributes
	}

	c.JSON(http.StatusOK, models.ReplacementRiskResponse{
		Success: true,
		Data:    assessReplacementRisk(c, logger, appConfig, deviceRepo, &device, latestAttrs, trendWindow),
	})
}

// assessReplacementRisk computes the replacement risk for one device. The drive page, the
// notifications and the score stored for the dashboard all use it, so they cannot disagree.
func assessReplacementRisk(
	c *gin.Context,
	logger logrus.FieldLogger,
	appConfig config.Interface,
	deviceRepo database.DeviceRepo,
	device *models.Device,
	latestAttrs map[string]measurements.SmartAttribute,
	trendWindow models.TrendWindow,
) models.ReplacementRiskScore {
	// Historical snapshots over the trend window for rate-of-change analysis.
	// We request all entries so we can compare oldest vs. newest within the window.
	durationKey := trendWindowToDurationKey(trendWindow)
	history, err := deviceRepo.GetSmartAttributeHistory(c, device.DeviceID, durationKey, 0, 0, nil)
	if err != nil {
		// Non-fatal: trend analysis is best-effort; proceed with static score only.
		logger.Warnf("Could not retrieve SMART history for trend analysis: %v", err)
		history = nil
	}

	oldestAttrs := oldestAttributesFromHistory(history, trendWindowCutoff(trendWindow, time.Now().UTC()))

	weights := thresholds.ReplacementRiskWeightsForProtocol(device.DeviceProtocol)
	profilesEnabled := consumerDriveProfilesEnabled(appConfig)
	var match *thresholds.ConsumerDriveProfileMatch
	var profile *thresholds.ConsumerDriveProfile
	if profilesEnabled {
		match = thresholds.MatchConsumerDriveProfile(device.DeviceProtocol, device.ModelFamily, device.ModelName, consumerDriveProfileDenylist(appConfig))
		if match != nil && match.Applied {
			profile = match.Profile
		}
	}
	contributions, totalScore, totalTrendBonus := computeRiskContributions(weights, latestAttrs, oldestAttrs, profile)

	score, trendBonus := clampRiskTotals(totalScore, totalTrendBonus)

	riskScore := models.ReplacementRiskScore{
		DeviceWWN:                    device.WWN,
		DeviceProtocol:               device.DeviceProtocol,
		Score:                        score,
		Category:                     models.ScoreToRiskCategory(score),
		Contributions:                contributions,
		TrendWindow:                  trendWindow,
		TrendBonus:                   trendBonus,
		ComputedAt:                   time.Now().UTC(),
		ConsumerDriveProfilesEnabled: profilesEnabled,
		ConsumerDriveProfileApplied:  profile != nil,
	}
	if profile != nil {
		riskScore.ConsumerDriveProfileObservedThresholds = len(profile.AtaObservedThresholds) > 0
		riskScore.ConsumerDriveProfileFamily = profile.ModelFamily
		riskScore.ConsumerDriveProfileSource = profile.Source
		riskScore.ConsumerDriveProfileSampleCount = profile.SampleCount
		riskScore.ConsumerDriveProfileMatchMethod = string(match.Method)
		riskScore.ConsumerDriveProfileCatalogVersion = match.CatalogVersion
	}
	return riskScore
}

func consumerDriveProfilesEnabled(cfg config.Interface) bool {
	if cfg == nil {
		return true
	}
	key := config.DB_USER_SETTINGS_SUBKEY + ".metrics.consumer_drive_profiles_enabled"
	if !cfg.IsSet(key) {
		return true
	}
	return cfg.GetBool(key)
}

// consumerDriveProfileDenylist returns the set of normalized family keys the
// operator has excluded from profile matching via settings.
func consumerDriveProfileDenylist(cfg config.Interface) map[string]struct{} {
	if cfg == nil {
		return nil
	}
	return thresholds.ParseConsumerDriveProfileDenylist(
		cfg.GetString(config.DB_USER_SETTINGS_SUBKEY + ".metrics.consumer_drive_profiles_denylist"))
}

// computeRiskContributions builds the per-attribute contribution list and returns
// the total score and total trend bonus.
//
// Contributions are per-attribute and pre-clamp: each row reports what that one
// attribute contributed, so the rows can sum past the response's clamped score
// and clamped trend bonus on a badly degraded drive. Scaling the rows down to
// match the clamped totals would make every row misreport its own attribute, so
// the rows stay truthful and the totals carry the ceiling.
func computeRiskContributions(
	weights []thresholds.ReplacementRiskWeight,
	latestAttrs map[string]measurements.SmartAttribute,
	oldestAttrs map[string]measurements.SmartAttribute,
	profile *thresholds.ConsumerDriveProfile,
) ([]models.AttributeContribution, float64, float64) {
	if weights == nil {
		return []models.AttributeContribution{}, 0, 0
	}

	contributions := make([]models.AttributeContribution, 0, len(weights))
	totalScore := 0.0
	totalTrendBonus := 0.0

	for _, w := range weights {
		contrib := computeSingleContribution(w, latestAttrs, oldestAttrs, profile)
		totalScore += contrib.Score + contrib.TrendScore
		totalTrendBonus += contrib.TrendScore
		contributions = append(contributions, contrib)
	}

	return contributions, totalScore, totalTrendBonus
}

// computeSingleContribution computes the static score and trend score for one
// weighted attribute.
func computeSingleContribution(
	w thresholds.ReplacementRiskWeight,
	latestAttrs map[string]measurements.SmartAttribute,
	oldestAttrs map[string]measurements.SmartAttribute,
	profile *thresholds.ConsumerDriveProfile,
) models.AttributeContribution {
	contrib := models.AttributeContribution{
		AttributeID: w.AttributeID,
		DisplayName: w.DisplayName,
		Weight:      w.Weight,
	}

	latest, hasLatest := latestAttrs[w.AttributeID]
	if hasLatest {
		severity, value := replacementRiskSeverity(latest, w.AttributeID, profile)
		contrib.Score = math.Round(severity*w.Weight*100) / 100
		contrib.Value = value
	}

	if hasLatest && oldestAttrs != nil {
		if oldest, ok := oldestAttrs[w.AttributeID]; ok {
			trendSev := trendSeverity(oldest, latest, w.AttributeID, profile)
			rawTrend := math.Round(trendSev*w.Weight*w.TrendMultiplier*100) / 100
			maxTrend := math.Max(0, w.Weight*2-contrib.Score)
			contrib.TrendScore = math.Min(rawTrend, maxTrend)
		}
	}

	return contrib
}

// oldestAttributesFromHistory returns the attributes of the oldest entry that
// still falls inside the trend window, or nil when the slice holds none.
//
// Two things make this more than an index. GetSmartAttributeHistory returns
// entries newest-first, so the oldest entry is the last one; reading history[0]
// instead compares the latest submission against itself and makes every trend
// score zero. And the InfluxDB duration keys are coarser than the advertised
// windows - a 90-day window queries the "year" key, which reaches back a full
// year - so the last entry can be far older than the window the caller asked
// for. Entries with no timestamp are kept; only a stored row predating the
// cutoff is skipped.
//
// The cutoff resolves to one day, not to the instant. History rows are daily
// aggregates whose timestamp is the end of their UTC day
// (`duplicate(column: "_stop", as: "_time")` in generateSmartAttributesSubquery),
// so a sample taken hours before the cutoff is kept when its day ends after it.
// Narrowing that further means filtering inside the history query, which is a
// wire contract shared with every other history caller.
func oldestAttributesFromHistory(history []measurements.Smart, cutoff time.Time) map[string]measurements.SmartAttribute {
	for index := len(history) - 1; index >= 0; index-- {
		entry := history[index]
		if !entry.Date.IsZero() && entry.Date.Before(cutoff) {
			continue
		}
		return entry.Attributes
	}
	return nil
}

// trendWindowCutoff returns the earliest timestamp that belongs to a trend
// window, so rate-of-change is measured over the window the caller asked for
// rather than over whatever range the backing bucket happens to cover.
func trendWindowCutoff(trendWindow models.TrendWindow, now time.Time) time.Time {
	switch trendWindow {
	case models.TrendWindow7Days:
		return now.AddDate(0, 0, -7)
	case models.TrendWindow90Days:
		return now.AddDate(0, 0, -90)
	default: // TrendWindow30Days
		return now.AddDate(0, 0, -30)
	}
}

// clampRiskTotals converts a raw score and trend bonus into the reported pair.
// The score ceiling is 100, and the reported bonus is the part of the trend
// that fits under that ceiling: reporting the raw bonus beside a clamped score
// lets a card read "100 /100 +118 trend".
//
// It clamps the totals only. Per-attribute contributions stay at their own
// values, so on a clamped drive the rows can sum past what this reports.
func clampRiskTotals(totalScore float64, totalTrendBonus float64) (int, float64) {
	staticScore := totalScore - totalTrendBonus
	bonus := totalTrendBonus
	if headroom := 100 - staticScore; bonus > headroom {
		bonus = math.Max(0, headroom)
	}

	score := int(math.Round(staticScore + bonus))
	if score > 100 {
		score = 100
	}
	return score, math.Round(bonus*100) / 100
}

// trendWindowToDurationKey maps a TrendWindow constant to the InfluxDB duration
// key used by GetSmartAttributeHistory.
func trendWindowToDurationKey(tw models.TrendWindow) string {
	switch tw {
	case models.TrendWindow7Days:
		return "week"
	case models.TrendWindow90Days:
		return "year"
	default: // TrendWindow30Days
		return "month"
	}
}

// trendSeverity computes a severity in [0.0, 1.0] representing how much an
// attribute has worsened between two SMART snapshots. Returns 0 if the
// attribute has not changed or has improved.
func trendSeverity(old, new measurements.SmartAttribute, attributeID string, profile *thresholds.ConsumerDriveProfile) float64 {
	switch o := old.(type) {
	case *measurements.SmartAtaAttribute:
		n, ok := new.(*measurements.SmartAtaAttribute)
		if !ok {
			return 0.0
		}
		return ataTrendSeverity(o, n, attributeID, profile)
	case *measurements.SmartNvmeAttribute:
		n, ok := new.(*measurements.SmartNvmeAttribute)
		if !ok {
			return 0.0
		}
		return nvmeTrendSeverity(o, n, attributeID)
	case *measurements.SmartScsiAttribute:
		n, ok := new.(*measurements.SmartScsiAttribute)
		if !ok {
			return 0.0
		}
		return scsiTrendSeverity(o, n, attributeID)
	}
	return 0.0
}

func ataTrendSeverity(old, new *measurements.SmartAtaAttribute, id string, profile *thresholds.ConsumerDriveProfile) float64 {
	if isAtaCounterAttribute(id) {
		// Counter attributes: score the delta between oldest and newest raw value.
		delta := new.RawValue - old.RawValue
		return counterSeverityWithProfile(delta, profile, id)
	}
	// For status-based attributes, detect a status regression.
	return statusRegressionSeverity(old.GetStatus(), new.GetStatus())
}

// ataCounterAttributeIDs lists the ATA attributes scored from their raw counter
// value rather than from Scrutiny's status. They are counters that should stay
// at zero, so the raw number carries more signal than a threshold crossing.
// Static scoring and trend scoring must agree on this set.
var ataCounterAttributeIDs = map[string]struct{}{
	"5":   {}, // Reallocated Sector Count
	"10":  {}, // Spin Retry Count
	"187": {}, // Reported Uncorrectable Errors
	"196": {}, // Reallocated Event Count
	"197": {}, // Current Pending Sector Count
	"198": {}, // Offline Uncorrectable
}

func isAtaCounterAttribute(id string) bool {
	_, ok := ataCounterAttributeIDs[id]
	return ok
}

func nvmeTrendSeverity(old, new *measurements.SmartNvmeAttribute, id string) float64 {
	switch id {
	case "percentage_used":
		// Rate of wear increase: 10% growth in the window = max severity.
		delta := new.Value - old.Value
		if delta <= 0 {
			return 0.0
		}
		return math.Min(float64(delta)/10.0, 1.0)
	case "media_errors":
		delta := new.Value - old.Value
		return counterSeverity(delta)
	default:
		return statusRegressionSeverity(old.GetStatus(), new.GetStatus())
	}
}

func scsiTrendSeverity(old, new *measurements.SmartScsiAttribute, id string) float64 {
	switch id {
	case "scsi_grown_defect_list",
		"read_total_uncorrected_errors",
		"write_total_uncorrected_errors":
		delta := new.Value - old.Value
		return counterSeverity(delta)
	default:
		return statusRegressionSeverity(old.GetStatus(), new.GetStatus())
	}
}

// statusRegressionSeverity returns a severity if the attribute status has
// worsened (e.g., passed → warning, or warning → failed). Returns 0.0 if
// status is unchanged or improved.
func statusRegressionSeverity(old, new pkg.AttributeStatus) float64 {
	oldFailed := pkg.AttributeStatusHas(old, pkg.AttributeStatusFailedSmart) ||
		pkg.AttributeStatusHas(old, pkg.AttributeStatusFailedScrutiny)
	newFailed := pkg.AttributeStatusHas(new, pkg.AttributeStatusFailedSmart) ||
		pkg.AttributeStatusHas(new, pkg.AttributeStatusFailedScrutiny)
	newWarn := pkg.AttributeStatusHas(new, pkg.AttributeStatusWarningScrutiny)

	if !oldFailed && newFailed {
		return 1.0 // newly failed
	}
	if old == pkg.AttributeStatusPassed && newWarn {
		return 0.5 // newly warned
	}
	return 0.0
}

// replacementRiskSeverity returns a severity in [0.0, 1.0] for a single SMART
// attribute, together with the attribute value that severity was derived from.
// The caller multiplies the severity by the attribute's weight to get the point
// contribution to the total score, and reports the value beside it, so the two
// can never describe different numbers.
func replacementRiskSeverity(attr measurements.SmartAttribute, attributeID string, profile *thresholds.ConsumerDriveProfile) (float64, int64) {
	switch a := attr.(type) {
	case *measurements.SmartAtaAttribute:
		return ataAttributeSeverity(a, attributeID, profile)
	case *measurements.SmartNvmeAttribute:
		return nvmeAttributeSeverity(a, attributeID)
	case *measurements.SmartScsiAttribute:
		return scsiAttributeSeverity(a, attributeID)
	}
	// Unreachable for every weighted attribute: the remaining implementations
	// (device statistics, FARM) key as devstat_*/farm_* and no weight table
	// carries those IDs. Both set TransformedValue from their own value, so the
	// pair stays consistent if a weight is ever added.
	return attributeStatusSeverity(attr.GetStatus()), attr.GetTransformedValue()
}

// ataAttributeSeverity computes severity for an ATA SMART attribute, and returns
// the value that severity came from. Counter attributes (reallocated sectors,
// pending sectors, etc.) are scored by raw value because any non-zero count is a
// surface degradation signal, regardless of whether the drive's internal
// threshold has been crossed. Every other attribute is scored from its status,
// so it reports the value the detail charts plot for it.
func ataAttributeSeverity(a *measurements.SmartAtaAttribute, id string, profile *thresholds.ConsumerDriveProfile) (float64, int64) {
	if isAtaCounterAttribute(id) {
		return counterSeverityWithProfile(a.RawValue, profile, id), a.RawValue
	}
	return attributeStatusSeverity(a.GetStatus()), a.DisplayValue()
}

func counterSeverityWithProfile(value int64, profile *thresholds.ConsumerDriveProfile, attributeID string) float64 {
	if profile != nil {
		if override, ok := profile.AtaCounterSeverityOverrides[attributeID]; ok {
			switch {
			case value <= override.Low:
				return 0.0
			case value <= override.Moderate:
				return 0.25
			case value <= override.High:
				return 0.50
			case value <= override.Critical:
				return 0.75
			default:
				return 1.0
			}
		}
	}
	return counterSeverity(value)
}

// nvmeAttributeSeverity computes severity for an NVMe SMART attribute.
// Wear indicators (percentage_used, available_spare) are scored from their raw
// values. Error counters use the same stepped scale as ATA counters.
func nvmeAttributeSeverity(a *measurements.SmartNvmeAttribute, id string) (float64, int64) {
	switch id {
	case "percentage_used":
		// Direct wear indicator: 0% used = 0.0 severity, 100% used = 1.0 severity.
		return math.Min(float64(a.Value)/100.0, 1.0), a.Value
	case "available_spare":
		// The drive firmware sets its own threshold; Status reflects whether spare
		// has dropped below that threshold. Use status rather than a fixed scale.
		return attributeStatusSeverity(a.GetStatus()), a.Value
	case "media_errors":
		return counterSeverity(a.Value), a.Value
	case "critical_warning":
		// Bitfield: any non-zero bit indicates a critical controller condition.
		if a.Value > 0 {
			return 1.0, a.Value
		}
		return 0.0, a.Value
	default:
		return attributeStatusSeverity(a.GetStatus()), a.Value
	}
}

// scsiAttributeSeverity computes severity for a SCSI SMART attribute.
func scsiAttributeSeverity(a *measurements.SmartScsiAttribute, id string) (float64, int64) {
	switch id {
	case "scsi_grown_defect_list",
		"read_total_uncorrected_errors",
		"write_total_uncorrected_errors":
		return counterSeverity(a.Value), a.Value
	default:
		return attributeStatusSeverity(a.GetStatus()), a.Value
	}
}

// counterSeverity converts a raw counter value to a severity in [0.0, 1.0].
// The scale is stepped rather than linear: even a single event is a warning
// signal on attributes that should remain at zero (reallocated sectors, etc.).
//
//	0     -> 0.00
//	1–4   -> 0.25
//	5–19  -> 0.50
//	20–49 -> 0.75
//	50+   -> 1.00
func counterSeverity(value int64) float64 {
	switch {
	case value <= 0:
		return 0.0
	case value < 5:
		return 0.25
	case value < 20:
		return 0.50
	case value < 50:
		return 0.75
	default:
		return 1.0
	}
}

// attributeStatusSeverity maps Scrutiny's bitwise AttributeStatus to a severity
// value. Failed takes precedence over Warning.
func attributeStatusSeverity(status pkg.AttributeStatus) float64 {
	if pkg.AttributeStatusHas(status, pkg.AttributeStatusFailedSmart) ||
		pkg.AttributeStatusHas(status, pkg.AttributeStatusFailedScrutiny) {
		return 1.0
	}
	if pkg.AttributeStatusHas(status, pkg.AttributeStatusWarningScrutiny) {
		return 0.5
	}
	return 0.0
}
