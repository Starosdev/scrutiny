package database

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
)

const defaultDashboardPageSize = 25
const defaultDashboardHostPageSize = 10

var validDashboardPageSizes = map[int]struct{}{
	25:  {},
	50:  {},
	100: {},
	250: {},
}

var validDashboardHostPageSizes = map[int]struct{}{
	5:  {},
	10: {},
	25: {},
	50: {},
}

func (sr *scrutinyRepository) GetSummaryPage(ctx context.Context, options models.DeviceSummaryPageOptions) (*models.DeviceSummaryPage, error) {
	summaries, err := sr.getSummary(ctx, false)
	if err != nil {
		return nil, err
	}

	normalizeSummaryPageOptions(sr, &options)
	return buildSummaryPage(summaries, options), nil
}

func buildSummaryPage(summaries map[string]*models.DeviceSummary, options models.DeviceSummaryPageOptions) *models.DeviceSummaryPage {
	ordered := make([]*models.DeviceSummary, 0, len(summaries))
	attentionCount := 0
	viewHosts := make(map[string]struct{})
	hostSearch := strings.ToLower(strings.TrimSpace(options.HostSearch))
	for _, summary := range summaries {
		if !summary.Device.Archived && summaryNeedsAttention(summary, options.StatusThreshold) {
			attentionCount++
		}
		if summary.Device.Archived != options.Archived {
			continue
		}
		viewHosts[summary.Device.HostId] = struct{}{}
		if hostSearch == "" || strings.Contains(strings.ToLower(summary.Device.HostId), hostSearch) {
			ordered = append(ordered, summary)
		}
	}

	var register *models.RegisterMetadata
	if options.Register {
		register, ordered = registerSummaries(ordered, &options)
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if options.Register {
			// Missing samples have no place ahead of measured temperatures in either direction.
			if strings.HasPrefix(options.Sort, "temperature") {
				left, right := ordered[i].SmartResults, ordered[j].SmartResults
				hasLeft, hasRight := left != nil && left.Temp != nil, right != nil && right.Temp != nil
				if hasLeft != hasRight {
					return hasLeft
				}
			}
			return compareSummaryField(ordered[i], ordered[j], options.Sort, options.Display, options.StatusThreshold) < 0
		}
		return compareDeviceSummaries(ordered[i], ordered[j], options.Sort, options.Display, options.StatusThreshold) < 0
	})

	totalItems := len(ordered)
	if options.GroupByHost {
		hosts := make([]string, 0)
		// compareDeviceSummaries sorts by host first, so each group is contiguous.
		for _, summary := range ordered {
			host := summary.Device.HostId
			if len(hosts) == 0 || hosts[len(hosts)-1] != host {
				hosts = append(hosts, host)
			}
		}

		totalItems = len(hosts)
		start, end := summaryPageBounds(totalItems, options.Page, options.PageSize)
		selectedHosts := make(map[string]struct{}, end-start)
		for _, host := range hosts[start:end] {
			selectedHosts[host] = struct{}{}
		}
		ordered = summariesForHosts(ordered, selectedHosts)
	}

	totalPages := 0
	if totalItems > 0 {
		totalPages = (totalItems + options.PageSize - 1) / options.PageSize
	}

	start, end := 0, len(ordered)
	if !options.GroupByHost {
		start, end = summaryPageBounds(totalItems, options.Page, options.PageSize)
	}

	pageSummaries := make(map[string]*models.DeviceSummary, end-start)
	for _, summary := range ordered[start:end] {
		pageSummaries[summary.Device.DeviceID] = summary
		if register != nil {
			register.Order = append(register.Order, summary.Device.DeviceID)
		}
	}

	return &models.DeviceSummaryPage{
		Summary: pageSummaries,
		Pagination: models.PaginationMetadata{
			Register:            register,
			Page:                options.Page,
			PageSize:            options.PageSize,
			TotalItems:          totalItems,
			UnfilteredHostCount: len(viewHosts),
			TotalPages:          totalPages,
			AttentionCount:      attentionCount,
		},
	}
}

func summaryPageBounds(totalItems, page, pageSize int) (int, int) {
	start := (page - 1) * pageSize
	if page < 1 || page-1 > totalItems/pageSize || start > totalItems {
		start = totalItems
	}
	end := start + pageSize
	if end > totalItems {
		end = totalItems
	}
	return start, end
}

func summariesForHosts(summaries []*models.DeviceSummary, hosts map[string]struct{}) []*models.DeviceSummary {
	selected := make([]*models.DeviceSummary, 0)
	for _, summary := range summaries {
		if _, ok := hosts[summary.Device.HostId]; ok {
			selected = append(selected, summary)
		}
	}
	return selected
}

func normalizeSummaryPageOptions(sr *scrutinyRepository, options *models.DeviceSummaryPageOptions) {
	if options.Page < 1 {
		options.Page = 1
	}
	validPageSizes := validDashboardPageSizes
	settingKey := "user.dashboard_page_size"
	defaultPageSize := defaultDashboardPageSize
	if options.GroupByHost {
		validPageSizes = validDashboardHostPageSizes
		settingKey = "user.dashboard_host_page_size"
		defaultPageSize = defaultDashboardHostPageSize
	}
	if _, ok := validPageSizes[options.PageSize]; !ok {
		options.PageSize = sr.appConfig.GetInt(settingKey)
	}
	if _, ok := validPageSizes[options.PageSize]; !ok {
		options.PageSize = defaultPageSize
	}
	if options.Sort == "" {
		options.Sort = sr.appConfig.GetString("user.dashboard_sort")
	}
	if options.Display == "" {
		options.Display = sr.appConfig.GetString("user.dashboard_display")
	}
	if options.StatusThreshold == 0 {
		options.StatusThreshold = pkg.MetricsStatusThreshold(sr.appConfig.GetInt("user.metrics.status_threshold"))
	}
}

func compareDeviceSummaries(left, right *models.DeviceSummary, sortBy, display string, threshold pkg.MetricsStatusThreshold) int {
	if hostComparison := strings.Compare(left.Device.HostId, right.Device.HostId); hostComparison != 0 {
		return hostComparison
	}

	return compareSummaryField(left, right, sortBy, display, threshold)
}

func compareSummaryField(left, right *models.DeviceSummary, sortBy, display string, threshold pkg.MetricsStatusThreshold) int {
	normalizedSort := normalizeDashboardSort(sortBy)
	descending := strings.HasSuffix(normalizedSort, "_desc")
	sortField := strings.TrimSuffix(strings.TrimSuffix(normalizedSort, "_asc"), "_desc")

	comparison := 0
	switch sortField {
	case "title":
		comparison = strings.Compare(deviceTitleForType(&left.Device, display), deviceTitleForType(&right.Device, display))
	case "age":
		comparison = compareInt64(summaryPowerOnHours(left), summaryPowerOnHours(right))
	case "capacity":
		comparison = compareInt64(left.Device.Capacity, right.Device.Capacity)
	case "temperature":
		comparison = compareInt64(summaryTemperature(left), summaryTemperature(right))
	default:
		comparison = compareInt64(summaryStatusValue(left, threshold), summaryStatusValue(right, threshold))
	}

	if descending {
		comparison *= -1
	}
	if comparison != 0 {
		return comparison
	}
	return strings.Compare(left.Device.DeviceID, right.Device.DeviceID)
}

func normalizeDashboardSort(sortBy string) string {
	switch sortBy {
	case "status":
		return "status_desc"
	case "title":
		return "title_asc"
	case "age":
		return "age_asc"
	case "":
		return "status_desc"
	default:
		return sortBy
	}
}

// summaryStatusValue ranks device health by severity, higher is worse, so status_desc
// lists failing drives first. Like the dashboard badge, it applies the status threshold
// to DeviceStatus and treats a forced failure as failed regardless of the threshold.
// Mirrors statusCompareFn in the frontend device sort pipe.
func summaryStatusValue(summary *models.DeviceSummary, threshold pkg.MetricsStatusThreshold) int64 {
	if summary.SmartResults == nil && !summaryNeedsAttention(summary, threshold) {
		return 1
	}
	if summary.Device.HasForcedFailure {
		return 5
	}
	if threshold == 0 {
		threshold = pkg.MetricsStatusThresholdBoth
	}
	status := int64(summary.Device.DeviceStatus) & int64(threshold)
	if status == 0 {
		return 0
	}
	return status + 1 // failed smart 2, scrutiny 3, both 4
}

// summaryNeedsAttention reports whether a device counts toward the dashboard attention
// count: a forced failure, or a DeviceStatus failure that the status threshold keeps.
// A device without SMART results still counts when its stored status failed.
func summaryNeedsAttention(summary *models.DeviceSummary, threshold pkg.MetricsStatusThreshold) bool {
	if summary.Device.HasForcedFailure {
		return true
	}
	if threshold == 0 {
		threshold = pkg.MetricsStatusThresholdBoth
	}
	return int64(summary.Device.DeviceStatus)&int64(threshold) != 0
}

func summaryPowerOnHours(summary *models.DeviceSummary) int64 {
	if summary.SmartResults == nil {
		return 0
	}
	return summary.SmartResults.PowerOnHours
}

func summaryTemperature(summary *models.DeviceSummary) int64 {
	if summary.SmartResults == nil || summary.SmartResults.Temp == nil {
		return int64(^uint64(0) >> 1)
	}
	return *summary.SmartResults.Temp
}

func compareInt64(left, right int64) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}

func deviceTitleForType(device *models.Device, display string) string {
	title := ""
	switch display {
	case "serial_id":
		if device.DeviceSerialID != "" {
			title = "/by-id/" + device.DeviceSerialID
		}
	case "uuid":
		if device.DeviceUUID != "" {
			title = "/by-uuid/" + device.DeviceUUID
		}
	case "label":
		switch {
		case device.Label != "":
			title = device.Label
		case device.DeviceLabel != "":
			title = "/by-label/" + device.DeviceLabel
		}
	default:
		title = deviceNameTitle(device)
	}
	if title == "" {
		title = deviceNameTitle(device)
	}
	return title
}

func deviceNameTitle(device *models.Device) string {
	parts := make([]string, 0, 3)
	if device.DeviceName != "" {
		if strings.HasPrefix(device.DeviceName, "/dev/") {
			parts = append(parts, device.DeviceName)
		} else {
			parts = append(parts, "/dev/"+device.DeviceName)
		}
	}
	if device.DeviceType != "" && device.DeviceType != "scsi" && device.DeviceType != "ata" {
		parts = append(parts, device.DeviceType)
	}
	if device.ModelName != "" {
		parts = append(parts, device.ModelName)
	}
	return strings.Join(parts, " - ")
}

func registerSummaries(rows []*models.DeviceSummary, options *models.DeviceSummaryPageOptions) (*models.RegisterMetadata, []*models.DeviceSummary) {
	// Name order is stable across filters and unrelated to physical bay order.
	sort.Slice(rows, func(i, j int) bool {
		return compareDeviceSummaries(rows[i], rows[j], "title_asc", "label", options.StatusThreshold) < 0
	})
	result := &models.RegisterMetadata{Order: []string{}, Hosts: []models.RegisterHost{}}
	search := strings.ToLower(strings.TrimSpace(options.Search))
	selected := rows[:0]
	now := time.Now()
	notReporting := 0
	if options.Staleness != nil && options.Staleness.Enabled {
		result.NotReporting = &notReporting
	}
	for _, item := range rows {
		d := &item.Device
		if len(result.Hosts) == 0 || result.Hosts[len(result.Hosts)-1].Host != d.HostId {
			result.Hosts = append(result.Hosts, models.RegisterHost{Host: d.HostId})
		}
		host := &result.Hosts[len(result.Hosts)-1]
		health := countRegisterDrive(item, host, result, options.StatusThreshold)
		stale := options.Staleness.Check(d, now)
		silent := stale != nil && *stale
		if silent {
			notReporting++
		}
		if options.NotReporting && !silent {
			continue
		}
		if options.Health != "" && options.Health != health || options.ExactHost != "" && options.ExactHost != d.HostId {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(strings.Join([]string{d.HostId, d.Label, d.DeviceName, d.DeviceLabel, d.ModelName, d.DeviceID, d.DeviceSerialID, d.DeviceUUID}, " ")), search) {
			continue
		}
		selected = append(selected, item)
	}
	return result, selected
}

func countRegisterDrive(item *models.DeviceSummary, host *models.RegisterHost, result *models.RegisterMetadata, threshold pkg.MetricsStatusThreshold) string {
	health := "passed"
	switch {
	case summaryNeedsAttention(item, threshold):
		health = "failed"
		host.Failed++
		result.Failed++
	case item.SmartResults == nil:
		health = "unknown"
		host.Unknown++
		result.Unknown++
	default:
		host.Passed++
		result.Passed++
	}
	if host.Passed+host.Failed+host.Unknown <= 20 {
		host.Marks = append(host.Marks, health)
	} else {
		host.Marks = nil
	}
	return health
}
