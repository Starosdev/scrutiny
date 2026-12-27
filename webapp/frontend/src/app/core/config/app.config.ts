import { Layout } from 'app/layout/layout.types';

// Theme type
export type Theme = 'light' | 'dark' | 'system';

// Device title to display on the dashboard
export type DashboardDisplay = 'name' | 'serial_id' | 'uuid' | 'label';

export type DashboardColumns = 2 | 3 | 4 | 5;

export type DashboardDensity = 'comfortable' | 'compact';

export type DashboardPageSize = 25 | 50 | 100 | 250;
export type DashboardHostPageSize = 5 | 10 | 25 | 50;

export type DashboardSort =
    | 'status'
    | 'status_asc'
    | 'status_desc'
    | 'title'
    | 'title_asc'
    | 'title_desc'
    | 'age'
    | 'age_asc'
    | 'age_desc'
    | 'capacity_asc'
    | 'capacity_desc'
    | 'temperature_asc'
    | 'temperature_desc';

// Settings saved before sort directions existed, and the seeded default, have no suffix.
const LEGACY_DASHBOARD_SORTS: Partial<Record<DashboardSort, DashboardSort>> = {
    status: 'status_desc',
    title: 'title_asc',
    age: 'age_asc',
};

export function normalizeDashboardSort(sort: DashboardSort = 'status'): DashboardSort {
    return LEGACY_DASHBOARD_SORTS[sort] ?? sort;
}

export type TemperatureUnit = 'celsius' | 'fahrenheit';

export const DEFAULT_TEMPERATURE_THRESHOLD_CELSIUS = 55;
export const DEFAULT_TEMPERATURE_DURATION_MINUTES = 30;
export const MIN_TEMPERATURE_THRESHOLD_CELSIUS = 1;
export const MAX_TEMPERATURE_THRESHOLD_CELSIUS = 150;
// Largest whole-minute duration representable by the backend's int64 nanoseconds.
export const MAX_TEMPERATURE_DURATION_MINUTES = 153722867;

export type LineStroke = 'smooth' | 'straight' | 'stepline';

export type DevicePoweredOnUnit = 'humanize' | 'device_hours';

export type TimeFormat = '12' | '24';

export enum MetricsNotifyLevel {
    Warn = 1,
    Fail = 2,
}

export enum MetricsStatusFilterAttributes {
    All = 0,
    Critical = 1,
}

export enum MetricsStatusThreshold {
    Smart = 1,
    Scrutiny = 2,

    // shortcut
    Both = 3,
}

// Protocol types for SMART attribute overrides
export type OverrideProtocol = 'ATA' | 'NVMe' | 'SCSI' | 'eMMC';

// Action types for attribute overrides
export type OverrideAction = 'ignore' | 'force_status' | 'acknowledge' | '';

// Status types for force_status action
export type OverrideStatus = 'passed' | 'warn' | 'failed';

// Source of the override
export type OverrideSource = 'config' | 'ui';

/**
 * AttributeOverride interface for UI-configurable SMART attribute overrides
 */
export interface AttributeOverride {
    id?: number;
    protocol: OverrideProtocol;
    attribute_id: string;
    device_id?: string;
    wwn?: string;
    action?: OverrideAction;
    status?: OverrideStatus;
    warn_above?: number;
    fail_above?: number;
    // Set by the server for 'acknowledge' overrides: the value the pass is pinned to.
    pinned_value?: number;
    source?: OverrideSource;
}

// Source of a notification URL entry
export type NotifyUrlSource = 'ui' | 'config' | 'env';

export interface NotifyUrlEntry {
    id?: number;
    url: string;
    label?: string;
    source: NotifyUrlSource;
    heartbeatEnabled?: boolean;
    skipReason?: string;
}

/**
 * AppConfig interface. Update this interface to strictly type your config
 * object.
 */
export interface AppConfig {
    theme?: Theme;
    layout?: Layout;

    // Dashboard options
    dashboard_display?: DashboardDisplay;
    dashboard_sort?: DashboardSort;
    dashboard_columns?: DashboardColumns;
    dashboard_density?: DashboardDensity;
    dashboard_page_size?: DashboardPageSize;
    dashboard_host_page_size?: DashboardHostPageSize;

    temperature_unit?: TemperatureUnit;

    file_size_si_units?: boolean;

    powered_on_hours_unit?: DevicePoweredOnUnit;

    time_format?: TimeFormat;

    line_stroke?: LineStroke;

    // Settings from Scrutiny API

    collector?: {
        retrieve_sct_temperature_history?: boolean;
        store_temperature_history?: boolean;
    };

    metrics?: {
        notify_on_temperature?: boolean;
        temperature_threshold_celsius?: number;
        temperature_duration_minutes?: number;
        // Btrfs and ZFS usage alert, percent; 0 disables it
        filesystem_usage_threshold_percent?: number;
        notify_level?: MetricsNotifyLevel;
        status_filter_attributes?: MetricsStatusFilterAttributes;
        status_threshold?: MetricsStatusThreshold;
        repeat_notifications?: boolean;
        // Collector error notifications
        notify_on_collector_error?: boolean;
        // Missed collector ping notifications
        notify_on_missed_ping?: boolean;
        missed_ping_timeout_minutes?: number;
        auto_archive_stale_days?: number;
        // Overdue self-test warning, days of power-on time; 0 disables it
        self_test_max_age_days?: number;
        missed_ping_check_interval_mins?: number;
        // Notification cooldown / rate limiting
        missed_ping_cooldown_minutes?: number;
        notification_rate_limit?: number;
        // Quiet hours
        notification_quiet_start?: string;
        notification_quiet_end?: string;
        // Heartbeat notifications
        heartbeat_enabled?: boolean;
        heartbeat_interval_hours?: number;
        // Uptime Kuma push monitor
        uptime_kuma_enabled?: boolean;
        uptime_kuma_push_url?: string;
        uptime_kuma_interval_seconds?: number;
        // Scheduled reports
        report_enabled?: boolean;
        report_daily_enabled?: boolean;
        consumer_drive_profiles_enabled?: boolean;
        consumer_drive_profiles_denylist?: string;
        report_daily_time?: string;
        report_weekly_enabled?: boolean;
        report_weekly_day?: number;
        report_weekly_time?: string;
        report_monthly_enabled?: boolean;
        report_monthly_day?: number;
        report_monthly_time?: string;
        report_pdf_enabled?: boolean;
    };

    navigation?: {
        show_zfs_pools?: boolean;
        show_mdadm?: boolean;
        show_btrfs?: boolean;
        show_workload?: boolean;
    };

    // Server capabilities (populated from API response, not stored in settings)
    server_version?: string;
    collector_trigger_enabled?: boolean;
    zfs_pool_modifications_allowed?: boolean;
    // Above 0 when the configuration overrides metrics.auto_archive_stale_days
    auto_archive_stale_days_config?: number;
    uptime_kuma_config?: { enabled: boolean | null; push_url_set: boolean };
}

/**
 * Default configuration for the entire application. This object is used by
 * "ConfigService" to set the default configuration.
 *
 * If you need to store global configuration for your app, you can use this
 * object to set the defaults. To access, update and reset the config, use
 * "ConfigService".
 */
export const appConfig: AppConfig = {
    theme: 'light',
    layout: 'material',

    dashboard_display: 'name',
    dashboard_sort: 'status',
    dashboard_columns: 2,
    dashboard_density: 'comfortable',
    dashboard_page_size: 25,
    dashboard_host_page_size: 10,

    temperature_unit: 'celsius',
    file_size_si_units: false,
    powered_on_hours_unit: 'humanize',

    time_format: '24',
    line_stroke: 'smooth',

    // Server must explicitly enable mutation controls after remote config loads.
    zfs_pool_modifications_allowed: false,

    collector: {
        retrieve_sct_temperature_history: true,
        store_temperature_history: true,
    },

    navigation: {
        show_zfs_pools: true,
        show_mdadm: true,
        show_btrfs: true,
        show_workload: true,
    },

    metrics: {
        notify_on_temperature: false,
        temperature_threshold_celsius: DEFAULT_TEMPERATURE_THRESHOLD_CELSIUS,
        temperature_duration_minutes: DEFAULT_TEMPERATURE_DURATION_MINUTES,
        filesystem_usage_threshold_percent: 0,
        notify_level: MetricsNotifyLevel.Fail,
        status_filter_attributes: MetricsStatusFilterAttributes.All,
        status_threshold: MetricsStatusThreshold.Both,
        repeat_notifications: true,
        notify_on_collector_error: true,
        notify_on_missed_ping: false,
        missed_ping_timeout_minutes: 60,
        auto_archive_stale_days: 0,
        self_test_max_age_days: 0,
        missed_ping_check_interval_mins: 5,
        missed_ping_cooldown_minutes: 0,
        notification_rate_limit: 0,
        notification_quiet_start: '',
        notification_quiet_end: '',
        heartbeat_enabled: false,
        heartbeat_interval_hours: 24,
        uptime_kuma_enabled: false,
        uptime_kuma_push_url: '',
        uptime_kuma_interval_seconds: 60,
        report_enabled: false,
        report_daily_enabled: false,
        consumer_drive_profiles_enabled: true,
        consumer_drive_profiles_denylist: '',
        report_daily_time: '08:00',
        report_weekly_enabled: false,
        report_weekly_day: 1,
        report_weekly_time: '08:00',
        report_monthly_enabled: false,
        report_monthly_day: 1,
        report_monthly_time: '08:00',
        report_pdf_enabled: false,
    },
};
