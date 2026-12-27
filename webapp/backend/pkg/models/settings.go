package models

import (
	"math"
	"time"
)

const (
	DefaultTemperatureThresholdCelsius = 55
	DefaultTemperatureDurationMinutes  = 30
	MinTemperatureThresholdCelsius     = 1
	MaxTemperatureThresholdCelsius     = 150
	MaxTemperatureDurationMinutes      = int(math.MaxInt64 / int64(time.Minute))
	// MaxFilesystemUsageThresholdPercent bounds the Btrfs and ZFS usage alert; 0 disables it.
	MaxFilesystemUsageThresholdPercent = 100
	// MaxAutoArchiveStaleDays bounds auto-archiving of silent devices; 0 disables it.
	MaxAutoArchiveStaleDays = 3650
	// MaxSelfTestAgeDays bounds the overdue self-test warning; 0 disables it.
	MaxSelfTestAgeDays = 3650
)

// Settings is made up of parsed SettingEntry objects retrieved from the database
//type Settings struct {
//	MetricsNotifyLevel            pkg.MetricsNotifyLevel            `json:"metrics.notify.level" mapstructure:"metrics.notify.level"`
//	MetricsStatusFilterAttributes pkg.MetricsStatusFilterAttributes `json:"metrics.status.filter_attributes" mapstructure:"metrics.status.filter_attributes"`
//	MetricsStatusThreshold        pkg.MetricsStatusThreshold        `json:"metrics.status.threshold" mapstructure:"metrics.status.threshold"`
//}

type Settings struct {
	Metrics struct {
		NotifyOnTemperature             bool   `json:"notify_on_temperature" mapstructure:"notify_on_temperature"`
		TemperatureThresholdCelsius     int    `json:"temperature_threshold_celsius" mapstructure:"temperature_threshold_celsius"`
		TemperatureDurationMinutes      int    `json:"temperature_duration_minutes" mapstructure:"temperature_duration_minutes"`
		FilesystemUsageThresholdPercent int    `json:"filesystem_usage_threshold_percent" mapstructure:"filesystem_usage_threshold_percent"`
		NotificationQuietStart          string `json:"notification_quiet_start" mapstructure:"notification_quiet_start"`
		ReportMonthlyTime               string `json:"report_monthly_time" mapstructure:"report_monthly_time"`
		ReportWeeklyTime                string `json:"report_weekly_time" mapstructure:"report_weekly_time"`
		ReportDailyTime                 string `json:"report_daily_time" mapstructure:"report_daily_time"`
		UptimeKumaPushURL               string `json:"uptime_kuma_push_url" mapstructure:"uptime_kuma_push_url"`
		ReplacementRiskNotifyCategory   string `json:"replacement_risk_notify_category" mapstructure:"replacement_risk_notify_category"`
		NotificationQuietEnd            string `json:"notification_quiet_end" mapstructure:"notification_quiet_end"`
		MissedPingCooldownMinutes       int    `json:"missed_ping_cooldown_minutes" mapstructure:"missed_ping_cooldown_minutes"`
		NotificationRateLimit           int    `json:"notification_rate_limit" mapstructure:"notification_rate_limit"`
		NotifyLevel                     int    `json:"notify_level" mapstructure:"notify_level"`
		StatusFilterAttributes          int    `json:"status_filter_attributes" mapstructure:"status_filter_attributes"`
		StatusThreshold                 int    `json:"status_threshold" mapstructure:"status_threshold"`
		MissedPingCheckIntervalMins     int    `json:"missed_ping_check_interval_mins" mapstructure:"missed_ping_check_interval_mins"`
		ReportMonthlyDay                int    `json:"report_monthly_day" mapstructure:"report_monthly_day"`
		HeartbeatIntervalHours          int    `json:"heartbeat_interval_hours" mapstructure:"heartbeat_interval_hours"`
		ReportWeeklyDay                 int    `json:"report_weekly_day" mapstructure:"report_weekly_day"`
		MissedPingTimeoutMinutes        int    `json:"missed_ping_timeout_minutes" mapstructure:"missed_ping_timeout_minutes"`
		AutoArchiveStaleDays            int    `json:"auto_archive_stale_days" mapstructure:"auto_archive_stale_days"`
		SelfTestMaxAgeDays              int    `json:"self_test_max_age_days" mapstructure:"self_test_max_age_days"`
		UptimeKumaIntervalSeconds       int    `json:"uptime_kuma_interval_seconds" mapstructure:"uptime_kuma_interval_seconds"`
		ConsumerDriveProfilesDenylist   string `json:"consumer_drive_profiles_denylist" mapstructure:"consumer_drive_profiles_denylist"`
		ReportEnabled                   bool   `json:"report_enabled" mapstructure:"report_enabled"`
		ReportDailyEnabled              bool   `json:"report_daily_enabled" mapstructure:"report_daily_enabled"`
		ConsumerDriveProfilesEnabled    bool   `json:"consumer_drive_profiles_enabled" mapstructure:"consumer_drive_profiles_enabled"`
		NotifyOnMissedPing              bool   `json:"notify_on_missed_ping" mapstructure:"notify_on_missed_ping"`
		ReportWeeklyEnabled             bool   `json:"report_weekly_enabled" mapstructure:"report_weekly_enabled"`
		UptimeKumaEnabled               bool   `json:"uptime_kuma_enabled" mapstructure:"uptime_kuma_enabled"`
		RepeatNotifications             bool   `json:"repeat_notifications" mapstructure:"repeat_notifications"`
		ReportMonthlyEnabled            bool   `json:"report_monthly_enabled" mapstructure:"report_monthly_enabled"`
		HeartbeatEnabled                bool   `json:"heartbeat_enabled" mapstructure:"heartbeat_enabled"`
		NotifyOnReplacementRisk         bool   `json:"notify_on_replacement_risk" mapstructure:"notify_on_replacement_risk"`
		ReportPDFEnabled                bool   `json:"report_pdf_enabled" mapstructure:"report_pdf_enabled"`
		NotifyOnCollectorError          bool   `json:"notify_on_collector_error" mapstructure:"notify_on_collector_error"`
	} `json:"metrics" mapstructure:"metrics"`
	Theme                 string `json:"theme" mapstructure:"theme"`
	Layout                string `json:"layout" mapstructure:"layout"`
	DashboardDisplay      string `json:"dashboard_display" mapstructure:"dashboard_display"`
	DashboardSort         string `json:"dashboard_sort" mapstructure:"dashboard_sort"`
	DashboardDensity      string `json:"dashboard_density" mapstructure:"dashboard_density"`
	TemperatureUnit       string `json:"temperature_unit" mapstructure:"temperature_unit"`
	LineStroke            string `json:"line_stroke" mapstructure:"line_stroke"`
	PoweredOnHoursUnit    string `json:"powered_on_hours_unit" mapstructure:"powered_on_hours_unit"`
	TimeFormat            string `json:"time_format" mapstructure:"time_format"`
	DashboardColumns      int    `json:"dashboard_columns" mapstructure:"dashboard_columns"`
	DashboardPageSize     int    `json:"dashboard_page_size" mapstructure:"dashboard_page_size"`
	DashboardHostPageSize int    `json:"dashboard_host_page_size" mapstructure:"dashboard_host_page_size"`
	FileSizeSIUnits       bool   `json:"file_size_si_units" mapstructure:"file_size_si_units"`
	Collector             struct {
		RetrieveSCTHistory bool `json:"retrieve_sct_temperature_history" mapstructure:"retrieve_sct_temperature_history"`
		StoreTempHistory   bool `json:"store_temperature_history" mapstructure:"store_temperature_history"`
	} `json:"collector" mapstructure:"collector"` // Missed collector ping notification settings
	Navigation struct {
		ShowZFSPools bool `json:"show_zfs_pools" mapstructure:"show_zfs_pools"`
		ShowMDADM    bool `json:"show_mdadm" mapstructure:"show_mdadm"`
		ShowBtrfs    bool `json:"show_btrfs" mapstructure:"show_btrfs"`
		ShowWorkload bool `json:"show_workload" mapstructure:"show_workload"`
	} `json:"navigation" mapstructure:"navigation"`
	// Scheduled report settings
}

// Redacted returns a copy with every secret-bearing field cleared, for callers below admin scope.
// The Uptime Kuma push URL carries its push token in the path, so it lets the holder forge heartbeats.
// TestSettingsRedactedClearsEverythingNotAllowlisted forces a decision for each new string field.
func (s *Settings) Redacted() Settings {
	c := *s
	c.Metrics.UptimeKumaPushURL = ""
	return c
}

// defaultStr sets *p to def if *p is empty.
func defaultStr(p *string, def string) {
	if *p == "" {
		*p = def
	}
}

// defaultInt sets *p to def if *p is zero.
func defaultInt(p *int, def int) {
	if *p == 0 {
		*p = def
	}
}

// ApplyDefaults fills in zero-value fields with known-good defaults.
// This prevents the API from returning empty strings that break the frontend
// (e.g. theme="" produces invalid CSS class "treo-theme-", layout="" matches
// no template case). Called after loading settings from the database.
//
// Note: bool fields whose intended default is true (e.g. NotifyOnCollectorError,
// RepeatNotifications, NotifyOnMissedPing) cannot be safely defaulted here because
// Go's zero value for bool is false, making it impossible to distinguish between
// "user explicitly set to false" and "setting was never written to the database".
// These fields rely on the database migration to seed the correct default value on
// fresh installations. ApplyDefaults only covers string and int fields where 0/"" is
// an unambiguous sentinel for "not configured".
func (s *Settings) ApplyDefaults() {
	// Top-level string settings
	defaultStr(&s.Theme, "system")
	defaultStr(&s.Layout, "material")
	defaultStr(&s.DashboardDisplay, "name")
	defaultStr(&s.DashboardSort, "status")
	defaultStr(&s.DashboardDensity, "comfortable")
	defaultStr(&s.TemperatureUnit, "celsius")
	defaultStr(&s.LineStroke, "smooth")
	defaultStr(&s.PoweredOnHoursUnit, "humanize")
	defaultStr(&s.TimeFormat, "24")
	defaultInt(&s.DashboardColumns, 2)
	defaultInt(&s.DashboardPageSize, 25)
	defaultInt(&s.DashboardHostPageSize, 10)

	// Metrics: numeric fields where 0 is not a valid value.
	defaultInt(&s.Metrics.TemperatureThresholdCelsius, DefaultTemperatureThresholdCelsius)
	// Note: StatusFilterAttributes defaults to 0 (All), which is the zero value, so no check needed.
	defaultInt(&s.Metrics.NotifyLevel, 2)     // MetricsNotifyLevelFail
	defaultInt(&s.Metrics.StatusThreshold, 3) // MetricsStatusThresholdBoth
	defaultInt(&s.Metrics.MissedPingTimeoutMinutes, 60)
	defaultInt(&s.Metrics.MissedPingCheckIntervalMins, 5)
	defaultInt(&s.Metrics.HeartbeatIntervalHours, 24)
	defaultInt(&s.Metrics.UptimeKumaIntervalSeconds, 60)

	// Replacement risk notification default
	defaultStr(&s.Metrics.ReplacementRiskNotifyCategory, "replace_soon")

	// Metrics: scheduled report defaults
	defaultStr(&s.Metrics.ReportDailyTime, "08:00")
	defaultInt(&s.Metrics.ReportWeeklyDay, 1) // Monday
	defaultStr(&s.Metrics.ReportWeeklyTime, "08:00")
	defaultInt(&s.Metrics.ReportMonthlyDay, 1) // 1st of the month
	defaultStr(&s.Metrics.ReportMonthlyTime, "08:00")
}
