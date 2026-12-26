package database

import (
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	mock_config "github.com/analogj/scrutiny/webapp/backend/pkg/config/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCompareDeviceSummariesKeepsHostsTogetherBeforeDeviceSort(t *testing.T) {
	summaries := []*models.DeviceSummary{
		{Device: models.Device{DeviceID: "b-2", HostId: "beta", DeviceName: "sdb"}},
		{Device: models.Device{DeviceID: "a-2", HostId: "alpha", DeviceName: "sdb"}},
		{Device: models.Device{DeviceID: "a-1", HostId: "alpha", DeviceName: "sda"}},
	}

	sort.SliceStable(summaries, func(i, j int) bool {
		return compareDeviceSummaries(summaries[i], summaries[j], "title_asc", "name", pkg.MetricsStatusThresholdBoth) < 0
	})

	require.Equal(t, []string{"a-1", "a-2", "b-2"}, []string{
		summaries[0].Device.DeviceID,
		summaries[1].Device.DeviceID,
		summaries[2].Device.DeviceID,
	})
}

func TestCompareDeviceSummariesStatusSortOrdersBySeverity(t *testing.T) {
	summary := func(id string, status pkg.DeviceStatus, forced bool, smart bool) *models.DeviceSummary {
		s := &models.DeviceSummary{Device: models.Device{DeviceID: id, DeviceStatus: status, HasForcedFailure: forced}}
		if smart {
			s.SmartResults = &models.SmartSummary{}
		}
		return s
	}
	newSummaries := func() []*models.DeviceSummary {
		return []*models.DeviceSummary{
			summary("passed", pkg.DeviceStatusPassed, false, true),
			summary("both", pkg.DeviceStatusFailedSmart|pkg.DeviceStatusFailedScrutiny, false, true),
			summary("unknown", pkg.DeviceStatusPassed, false, false),
			summary("forced", pkg.DeviceStatusPassed, true, true),
			summary("smart", pkg.DeviceStatusFailedSmart, false, true),
			summary("scrutiny", pkg.DeviceStatusFailedScrutiny, false, true),
		}
	}
	ids := func(summaries []*models.DeviceSummary) []string {
		out := make([]string, len(summaries))
		for i, s := range summaries {
			out[i] = s.Device.DeviceID
		}
		return out
	}
	sortedWith := func(sortBy string, threshold pkg.MetricsStatusThreshold) []string {
		summaries := newSummaries()
		sort.SliceStable(summaries, func(i, j int) bool {
			return compareDeviceSummaries(summaries[i], summaries[j], sortBy, "name", threshold) < 0
		})
		return ids(summaries)
	}
	sorted := func(sortBy string) []string { return sortedWith(sortBy, pkg.MetricsStatusThresholdBoth) }

	failedFirst := []string{"forced", "both", "scrutiny", "smart", "unknown", "passed"}
	require.Equal(t, failedFirst, sorted("status_desc"))
	require.Equal(t, failedFirst, sorted("status"))
	require.Equal(t, failedFirst, sorted(""))
	require.Equal(t, []string{"passed", "unknown", "smart", "scrutiny", "both", "forced"}, sorted("status_asc"))

	// An unset threshold behaves like "both", the settings default.
	require.Equal(t, failedFirst, sortedWith("status_desc", 0))

	// With the SMART-only threshold the badge shows a Scrutiny-only failure as passed,
	// so the sort ranks it with the passed drive and orders the tie by device ID.
	require.Equal(t, []string{"forced", "both", "smart", "unknown", "passed", "scrutiny"},
		sortedWith("status_desc", pkg.MetricsStatusThresholdSmart))
	require.Equal(t, []string{"forced", "both", "scrutiny", "unknown", "passed", "smart"},
		sortedWith("status_desc", pkg.MetricsStatusThresholdScrutiny))
}

func TestDeviceTitleForTypeFallsBackToDeviceName(t *testing.T) {
	device := models.Device{DeviceName: "sda", DeviceType: "sat", ModelName: "Example"}

	require.Equal(t, "/dev/sda - sat - Example", deviceTitleForType(&device, "label"))
}

func TestBuildSummaryPageFiltersSlicesAndCountsAttention(t *testing.T) {
	summaries := make(map[string]*models.DeviceSummary)
	for index := 1; index <= 60; index++ {
		deviceID := fmt.Sprintf("device-%03d", index)
		summaries[deviceID] = &models.DeviceSummary{
			Device: models.Device{
				DeviceID:     deviceID,
				DeviceName:   fmt.Sprintf("sd%03d", index),
				DeviceStatus: pkg.DeviceStatusPassed,
			},
		}
	}
	summaries["device-001"].Device.DeviceStatus = pkg.DeviceStatusFailedSmart
	summaries["archived"] = &models.DeviceSummary{
		Device: models.Device{DeviceID: "archived", DeviceName: "archived", Archived: true},
	}

	page := buildSummaryPage(summaries, models.DeviceSummaryPageOptions{
		Page:     2,
		PageSize: 25,
		Sort:     "title_asc",
		Display:  "name",
	})

	require.Len(t, page.Summary, 25)
	require.Equal(t, 60, page.Pagination.TotalItems)
	require.Equal(t, 3, page.Pagination.TotalPages)
	require.Equal(t, 1, page.Pagination.AttentionCount)
	require.NotContains(t, page.Summary, "archived")
	require.Contains(t, page.Summary, "device-026")
	require.Contains(t, page.Summary, "device-050")
}

func TestBuildSummaryPageAttentionCountAppliesThresholdAndForcedFailure(t *testing.T) {
	summaries := map[string]*models.DeviceSummary{
		"passed":   {Device: models.Device{DeviceID: "passed"}},
		"smart":    {Device: models.Device{DeviceID: "smart", DeviceStatus: pkg.DeviceStatusFailedSmart}},
		"scrutiny": {Device: models.Device{DeviceID: "scrutiny", DeviceStatus: pkg.DeviceStatusFailedScrutiny}},
		"forced":   {Device: models.Device{DeviceID: "forced", HasForcedFailure: true}},
		"archived": {Device: models.Device{DeviceID: "archived", DeviceStatus: pkg.DeviceStatusFailedSmart, HasForcedFailure: true, Archived: true}},
	}
	attention := func(threshold pkg.MetricsStatusThreshold) int {
		page := buildSummaryPage(summaries, models.DeviceSummaryPageOptions{Page: 1, PageSize: 25, StatusThreshold: threshold})
		return page.Pagination.AttentionCount
	}

	require.Equal(t, 3, attention(0))
	require.Equal(t, 3, attention(pkg.MetricsStatusThresholdBoth))
	require.Equal(t, 2, attention(pkg.MetricsStatusThresholdSmart))
	require.Equal(t, 2, attention(pkg.MetricsStatusThresholdScrutiny))
}

func TestNormalizeSummaryPageOptionsReadsStatusThresholdSetting(t *testing.T) {
	appConfig := mock_config.NewMockInterface(gomock.NewController(t))
	appConfig.EXPECT().GetInt("user.metrics.status_threshold").Return(int(pkg.MetricsStatusThresholdSmart)).Times(1)
	sr := &scrutinyRepository{appConfig: appConfig}

	options := models.DeviceSummaryPageOptions{Page: 1, PageSize: 25, Sort: "status_desc", Display: "name"}
	normalizeSummaryPageOptions(sr, &options)
	require.Equal(t, pkg.MetricsStatusThresholdSmart, options.StatusThreshold)

	// A threshold already set on the options is kept, and the setting is not read again.
	options = models.DeviceSummaryPageOptions{Page: 1, PageSize: 25, Sort: "status_desc", Display: "name", StatusThreshold: pkg.MetricsStatusThresholdScrutiny}
	normalizeSummaryPageOptions(sr, &options)
	require.Equal(t, pkg.MetricsStatusThresholdScrutiny, options.StatusThreshold)
}

func TestBuildSummaryPageFiltersHostsBeforePagination(t *testing.T) {
	summaries := map[string]*models.DeviceSummary{
		"alpha-1": {Device: models.Device{DeviceID: "alpha-1", HostId: "Alpha"}},
		"alpha-2": {Device: models.Device{DeviceID: "alpha-2", HostId: "Alpha"}},
		"beta-1":  {Device: models.Device{DeviceID: "beta-1", HostId: "Beta"}},
	}

	page := buildSummaryPage(summaries, models.DeviceSummaryPageOptions{
		Page:       1,
		PageSize:   25,
		HostSearch: " alp ",
	})

	require.Equal(t, 2, page.Pagination.TotalItems)
	require.Contains(t, page.Summary, "alpha-1")
	require.Contains(t, page.Summary, "alpha-2")
	require.NotContains(t, page.Summary, "beta-1")
}

func TestBuildSummaryPageCountsHostsInViewBeforeSearch(t *testing.T) {
	summaries := map[string]*models.DeviceSummary{
		"a": {Device: models.Device{DeviceID: "a", HostId: "Alpha"}},
		"b": {Device: models.Device{DeviceID: "b", HostId: "Alpha"}},
		"c": {Device: models.Device{DeviceID: "c"}},
		"d": {Device: models.Device{DeviceID: "d", HostId: "Beta", Archived: true}},
	}
	options := models.DeviceSummaryPageOptions{Page: 1, PageSize: 5, GroupByHost: true}
	page := buildSummaryPage(summaries, options)
	require.Equal(t, 2, page.Pagination.UnfilteredHostCount)
	require.Equal(t, 2, page.Pagination.TotalItems)

	options.HostSearch = "alp"
	page = buildSummaryPage(summaries, options)
	require.Equal(t, 2, page.Pagination.UnfilteredHostCount)
	require.Equal(t, 1, page.Pagination.TotalItems)

	options.Archived = true
	page = buildSummaryPage(summaries, options)
	require.Equal(t, 1, page.Pagination.UnfilteredHostCount)
	require.Zero(t, page.Pagination.TotalItems)
	require.Zero(t, buildSummaryPage(nil, options).Pagination.UnfilteredHostCount)
}

func TestBuildSummaryPagePaginatesHostsWithoutSplittingDevices(t *testing.T) {
	summaries := map[string]*models.DeviceSummary{
		"host-1-a": {Device: models.Device{DeviceID: "host-1-a", HostId: "host-1"}},
		"host-1-b": {Device: models.Device{DeviceID: "host-1-b", HostId: "host-1"}},
		"host-2":   {Device: models.Device{DeviceID: "host-2", HostId: "host-2"}},
		"host-3":   {Device: models.Device{DeviceID: "host-3", HostId: "host-3"}},
		"host-4":   {Device: models.Device{DeviceID: "host-4", HostId: "host-4"}},
		"host-5":   {Device: models.Device{DeviceID: "host-5", HostId: "host-5"}},
		"host-6":   {Device: models.Device{DeviceID: "host-6", HostId: "host-6"}},
	}

	firstPage := buildSummaryPage(summaries, models.DeviceSummaryPageOptions{
		Page:        1,
		PageSize:    5,
		GroupByHost: true,
	})

	require.Len(t, firstPage.Summary, 6)
	require.Equal(t, 6, firstPage.Pagination.TotalItems)
	require.Equal(t, 2, firstPage.Pagination.TotalPages)
	require.Contains(t, firstPage.Summary, "host-1-a")
	require.Contains(t, firstPage.Summary, "host-1-b")
	require.NotContains(t, firstPage.Summary, "host-6")

	secondPage := buildSummaryPage(summaries, models.DeviceSummaryPageOptions{
		Page:        2,
		PageSize:    5,
		GroupByHost: true,
	})
	require.Equal(t, 6, secondPage.Pagination.UnfilteredHostCount)
	require.Equal(t, map[string]*models.DeviceSummary{"host-6": summaries["host-6"]}, secondPage.Summary)
}

func TestRegisterAcrossHosts(t *testing.T) {
	rows := map[string]*models.DeviceSummary{}
	for j := 0; j < 120; j++ {
		id := fmt.Sprintf("unit-%03d", j)
		rows[id] = &models.DeviceSummary{Device: models.Device{DeviceID: id, HostId: fmt.Sprintf("group-%02d", j/10)}, SmartResults: &models.SmartSummary{}}
	}
	rows["unit-119"].Device.DeviceStatus = pkg.DeviceStatusFailedSmart
	rows["unit-119"].SmartResults = nil
	rows["unit-118"].SmartResults = nil
	rows["unit-117"].Device.Archived = true
	rows["unit-117"].Device.HasForcedFailure = true
	opts := models.DeviceSummaryPageOptions{Register: true, Page: 1, PageSize: 25}
	page := buildSummaryPage(rows, opts)
	m := page.Pagination.Register
	require.Len(t, page.Summary, 25)
	require.Len(t, m.Hosts, 12)
	require.Equal(t, 117, m.Passed)
	require.Equal(t, 1, m.Unknown)
	require.Equal(t, 1, m.Failed)
	require.Equal(t, []string{"unit-119", "unit-118"}, m.Order[:2])
	require.Len(t, m.Hosts[11].Marks, 9)
	opts.Health = "unknown"
	opts.Search = "UNIT-11"
	opts.ExactHost = "group-11"
	m = buildSummaryPage(rows, opts).Pagination.Register
	require.Equal(t, []string{"unit-118"}, m.Order)
	require.Equal(t, 1, m.Failed)
	opts.ExactHost = "group-01"
	require.Empty(t, buildSummaryPage(rows, opts).Summary)
	for _, d := range rows {
		d.Device.HostId = "large"
	}
	opts = models.DeviceSummaryPageOptions{Register: true, Page: 1, PageSize: 25, StatusThreshold: pkg.MetricsStatusThresholdScrutiny}
	m = buildSummaryPage(rows, opts).Pagination.Register
	require.Len(t, m.Hosts, 1)
	require.Empty(t, m.Hosts[0].Marks)
	require.Equal(t, 2, m.Unknown)
	opts.Archived = true
	require.Equal(t, 1, buildSummaryPage(rows, opts).Pagination.Register.Failed)
	opts.Register = false
	require.Nil(t, buildSummaryPage(rows, opts).Pagination.Register)
}

func TestRegisterHottestFirstSkipsMissingReadings(t *testing.T) {
	rows := map[string]*models.DeviceSummary{
		"a": {Device: models.Device{DeviceID: "a"}},
		"b": {Device: models.Device{DeviceID: "b"}, SmartResults: &models.SmartSummary{Temp: tempPtr(38)}},
		"c": {Device: models.Device{DeviceID: "c"}, SmartResults: &models.SmartSummary{Temp: tempPtr(42)}},
	}
	page := buildSummaryPage(rows, models.DeviceSummaryPageOptions{Register: true, Page: 1, PageSize: 25, Sort: "temperature_desc"})
	require.Equal(t, []string{"c", "b", "a"}, page.Pagination.Register.Order)
}

func TestRegisterNotReporting(t *testing.T) {
	old, recent := time.Now().Add(-48*time.Hour), time.Now()
	rows := map[string]*models.DeviceSummary{}
	staleness := &models.Staleness{LastSeen: map[string]time.Time{}, TimeoutMinutes: 60, Enabled: true}
	for j := 0; j < 60; j++ {
		id := fmt.Sprintf("unit-%02d", j)
		rows[id] = &models.DeviceSummary{Device: models.Device{DeviceID: id}, SmartResults: &models.SmartSummary{}}
		staleness.LastSeen[id] = recent
	}
	// Name order puts these on the last page, so filtering after paging would miss them.
	staleness.LastSeen["unit-57"] = old
	staleness.LastSeen["unit-58"] = old
	rows["unit-58"].Device.DeviceStatus = pkg.DeviceStatusFailedSmart
	staleness.LastSeen["unit-59"] = old
	rows["unit-59"].Device.MissedPingTimeoutOverride = 4320
	staleness.LastSeen["unit-56"] = old
	rows["unit-56"].Device.Archived = true
	delete(staleness.LastSeen, "unit-55")

	opts := models.DeviceSummaryPageOptions{Register: true, Page: 1, PageSize: 25, Sort: "title_asc", Staleness: staleness}
	m := buildSummaryPage(rows, opts).Pagination.Register
	require.Equal(t, 2, *m.NotReporting)

	opts.NotReporting = true
	page := buildSummaryPage(rows, opts)
	require.Equal(t, []string{"unit-57", "unit-58"}, page.Pagination.Register.Order)
	require.Equal(t, 2, page.Pagination.TotalItems)
	require.Equal(t, 58, page.Pagination.Register.Passed, "counts stay fleet-wide")

	opts.Health = "failed"
	m = buildSummaryPage(rows, opts).Pagination.Register
	require.Equal(t, []string{"unit-58"}, m.Order)
	require.Equal(t, 2, *m.NotReporting, "the count must not shrink with other filters")

	staleness.Enabled = false
	m = buildSummaryPage(rows, opts).Pagination.Register
	require.Empty(t, m.Order)
	require.Nil(t, m.NotReporting)
}
