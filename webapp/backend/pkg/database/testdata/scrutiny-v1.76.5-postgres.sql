CREATE TABLE api_tokens (
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    last_used_at timestamp with time zone,
    expires_at timestamp with time zone,
    name text NOT NULL,
    token_hash text NOT NULL,
    scope text DEFAULT 'full'::text,
    id bigint NOT NULL,
    revoked boolean DEFAULT false
);

CREATE SEQUENCE api_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE api_tokens_id_seq OWNED BY api_tokens.id;

CREATE TABLE attribute_overrides (
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    warn_above bigint,
    fail_above bigint,
    pinned_value bigint,
    protocol text NOT NULL,
    attribute_id text NOT NULL,
    device_id text,
    wwn text,
    action text,
    status text,
    source text DEFAULT 'ui'::text,
    id bigint NOT NULL
);

CREATE SEQUENCE attribute_overrides_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE attribute_overrides_id_seq OWNED BY attribute_overrides.id;

CREATE TABLE btrfs_devices (
    filesystem_uuid text NOT NULL,
    path text,
    read_io_errors bigint,
    write_io_errors bigint,
    flush_io_errors bigint,
    corruption_errors bigint,
    generation_errors bigint,
    size bigint,
    id bigint NOT NULL,
    device_id bigint,
    missing boolean
);

CREATE SEQUENCE btrfs_devices_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE btrfs_devices_id_seq OWNED BY btrfs_devices.id;

CREATE TABLE btrfs_filesystems (
    uuid text NOT NULL,
    host_id text,
    label text,
    mount_point text,
    data_profile text,
    metadata_profile text,
    system_profile text,
    scrub_duration text,
    scrub_error_summary text,
    deleted_at timestamp with time zone,
    scrub_started_at timestamp with time zone,
    scrub_finished_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    device_size bigint,
    device_allocated bigint,
    device_unallocated bigint,
    device_missing bigint,
    used bigint,
    free_estimated bigint,
    free_min bigint,
    statfs_used bigint,
    statfs_available bigint,
    data_ratio numeric,
    metadata_ratio numeric,
    data_total bigint,
    data_used bigint,
    metadata_total bigint,
    metadata_used bigint,
    system_total bigint,
    system_used bigint,
    scrub_total_bytes bigint,
    scrub_scrubbed_bytes bigint,
    scrub_read_errors bigint,
    scrub_csum_errors bigint,
    scrub_verify_errors bigint,
    scrub_super_errors bigint,
    status text,
    scrub_state text,
    device_count bigint,
    multiple_profiles boolean,
    archived boolean,
    muted boolean
);

CREATE TABLE device_endurance_overrides (
    wwn text NOT NULL,
    max_tbw numeric
);

CREATE TABLE device_self_tests (
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    device_identity text,
    device_id text,
    device_wwn text,
    type_string text,
    status_string text,
    id bigint NOT NULL,
    type_value bigint,
    status_value bigint,
    lifetime_hours bigint,
    effective_lifetime_hours bigint,
    observed_at bigint,
    log_index bigint,
    observation_power_on_hours bigint,
    status_passed boolean
);

CREATE SEQUENCE device_self_tests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE device_self_tests_id_seq OWNED BY device_self_tests.id;

CREATE TABLE devices (
    updated_at timestamp with time zone,
    created_at timestamp with time zone,
    deleted_at timestamp with time zone,
    interface_speed text,
    firmware text,
    device_id text NOT NULL,
    wwn text,
    device_name text,
    device_uuid text,
    device_serial_id text,
    device_label text,
    manufacturer text,
    model_family text,
    model_name text,
    interface_type text,
    smart_display_mode text DEFAULT 'scrutiny'::text,
    serial_number text,
    collector_version text,
    host_id text,
    label text,
    form_factor text,
    smart_support jsonb,
    device_protocol text,
    device_type text,
    capacity bigint,
    rotation_speed bigint,
    missed_ping_timeout_override bigint DEFAULT 0,
    muted boolean,
    archived boolean,
    device_status smallint,
    has_forced_failure boolean DEFAULT false
);

CREATE TABLE filesystem_capacities (
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    host_id text NOT NULL,
    mount_point text NOT NULL,
    source_device text,
    filesystem_type text,
    total_bytes bigint,
    used_bytes bigint,
    available_bytes bigint,
    used_percent numeric
);

CREATE TABLE filesystem_host_statuses (
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    host_id text NOT NULL,
    status text,
    reason text,
    filesystem_count bigint
);

CREATE TABLE mdadm_arrays (
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    uuid text NOT NULL,
    name text,
    level text,
    devices text,
    label text,
    archived boolean,
    muted boolean,
    host_id text
);

CREATE TABLE migrations (
    id character varying(255) NOT NULL
);

CREATE TABLE notification_outbox (
    body text NOT NULL,
    state text NOT NULL,
    dedupe_key text,
    id bigint NOT NULL,
    created_at_unix_ms bigint NOT NULL,
    bypass_quiet_hours boolean DEFAULT false NOT NULL
);

CREATE SEQUENCE notification_outbox_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE notification_outbox_id_seq OWNED BY notification_outbox.id;

CREATE TABLE notify_urls (
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    url text NOT NULL,
    label text,
    source text DEFAULT 'ui'::text,
    heartbeat_enabled boolean,
    id bigint NOT NULL
);

CREATE SEQUENCE notify_urls_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE notify_urls_id_seq OWNED BY notify_urls.id;

CREATE TABLE scheduler_leases (
    name text NOT NULL,
    holder text NOT NULL,
    expires_at_unix_ms bigint NOT NULL
);

CREATE TABLE settings (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    setting_key_name text NOT NULL,
    setting_key_description text,
    setting_data_type text,
    setting_value_string text,
    setting_value_numeric bigint,
    setting_value_bool boolean
);

CREATE SEQUENCE settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE settings_id_seq OWNED BY settings.id;

CREATE TABLE zfs_pools (
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    last_seen_at timestamp with time zone,
    last_inventory_at timestamp with time zone,
    deleted_at timestamp with time zone,
    scrub_end_time timestamp with time zone,
    scrub_start_time timestamp with time zone,
    scrub_state text,
    host_id text,
    health text,
    label text,
    guid text NOT NULL,
    status text,
    name text,
    fragmentation bigint,
    scrub_errors_count bigint,
    capacity_percent numeric,
    free bigint,
    scrub_scanned_bytes bigint,
    scrub_issued_bytes bigint,
    scrub_total_bytes bigint,
    ashift bigint,
    scrub_percent_complete numeric,
    total_read_errors bigint,
    total_write_errors bigint,
    total_checksum_errors bigint,
    allocated bigint,
    size bigint,
    usable_used bigint,
    usable_free bigint,
    muted boolean,
    archived boolean
);

CREATE TABLE zfs_vdevs (
    parent_id bigint,
    guid text,
    pool_guid text NOT NULL,
    name text,
    type text,
    status text,
    path text,
    id bigint NOT NULL,
    read_errors bigint,
    write_errors bigint,
    checksum_errors bigint,
    size bigint,
    allocated bigint
);

CREATE SEQUENCE zfs_vdevs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE zfs_vdevs_id_seq OWNED BY zfs_vdevs.id;

ALTER TABLE ONLY api_tokens ALTER COLUMN id SET DEFAULT nextval('api_tokens_id_seq'::regclass);

ALTER TABLE ONLY attribute_overrides ALTER COLUMN id SET DEFAULT nextval('attribute_overrides_id_seq'::regclass);

ALTER TABLE ONLY btrfs_devices ALTER COLUMN id SET DEFAULT nextval('btrfs_devices_id_seq'::regclass);

ALTER TABLE ONLY device_self_tests ALTER COLUMN id SET DEFAULT nextval('device_self_tests_id_seq'::regclass);

ALTER TABLE ONLY notification_outbox ALTER COLUMN id SET DEFAULT nextval('notification_outbox_id_seq'::regclass);

ALTER TABLE ONLY notify_urls ALTER COLUMN id SET DEFAULT nextval('notify_urls_id_seq'::regclass);

ALTER TABLE ONLY settings ALTER COLUMN id SET DEFAULT nextval('settings_id_seq'::regclass);

ALTER TABLE ONLY zfs_vdevs ALTER COLUMN id SET DEFAULT nextval('zfs_vdevs_id_seq'::regclass);

INSERT INTO api_tokens VALUES ('2026-10-13 00:00:00+00', '2026-10-13 00:00:00+00', NULL, NULL, NULL, 'legacy', 'legacy-hash', 'full', 1, false);

INSERT INTO devices VALUES ('2026-10-13 00:00:00+00', '2026-10-13 00:00:00+00', NULL, NULL, NULL, 'd1', '0x5000c500a0b1c2d3', 'sda', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'scrutiny', 'ZDH1ABCD', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 0, NULL, false, NULL, false);
INSERT INTO devices VALUES ('2026-10-13 00:00:00+00', '2026-10-13 00:00:00+00', NULL, NULL, NULL, 'd2', '0x5000c500a0b1c2d4', 'sdb', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'scrutiny', 'ZDH1EFGH', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 0, NULL, true, NULL, false);

INSERT INTO migrations VALUES ('SCHEMA_INIT');
INSERT INTO migrations VALUES ('20201107210306');
INSERT INTO migrations VALUES ('20220503113100');
INSERT INTO migrations VALUES ('20220503120000');
INSERT INTO migrations VALUES ('m20220509170100');
INSERT INTO migrations VALUES ('m20220709181300');
INSERT INTO migrations VALUES ('m20220716214900');
INSERT INTO migrations VALUES ('m20221115214900');
INSERT INTO migrations VALUES ('m20231123123300');
INSERT INTO migrations VALUES ('m20240722082740');
INSERT INTO migrations VALUES ('m20250221084400');
INSERT INTO migrations VALUES ('m20250609210800');
INSERT INTO migrations VALUES ('m20251108044508');
INSERT INTO migrations VALUES ('m20260108000000');
INSERT INTO migrations VALUES ('m20260122000000');
INSERT INTO migrations VALUES ('m20260124000000');
INSERT INTO migrations VALUES ('m20260129000000');
INSERT INTO migrations VALUES ('m20260131000000');
INSERT INTO migrations VALUES ('m20260202000000');
INSERT INTO migrations VALUES ('m20260207000000');
INSERT INTO migrations VALUES ('m20260217000000');
INSERT INTO migrations VALUES ('m20260219000000');
INSERT INTO migrations VALUES ('m20260225000000');
INSERT INTO migrations VALUES ('m20260226000000');
INSERT INTO migrations VALUES ('m20260301000000');
INSERT INTO migrations VALUES ('m20260315000000');
INSERT INTO migrations VALUES ('m20260401000000');
INSERT INTO migrations VALUES ('m20260402000000');
INSERT INTO migrations VALUES ('m20260410000000');
INSERT INTO migrations VALUES ('m20260411000000');
INSERT INTO migrations VALUES ('m20260413000000');
INSERT INTO migrations VALUES ('m20260414000000');
INSERT INTO migrations VALUES ('m20260421000000');
INSERT INTO migrations VALUES ('m20260508000000');
INSERT INTO migrations VALUES ('m20260510000000');
INSERT INTO migrations VALUES ('m20260514000000');
INSERT INTO migrations VALUES ('m20260516000000');
INSERT INTO migrations VALUES ('m20260523000000');
INSERT INTO migrations VALUES ('m20260524000000');
INSERT INTO migrations VALUES ('m20260528000000');
INSERT INTO migrations VALUES ('m20260608000000');
INSERT INTO migrations VALUES ('m20260609000000');
INSERT INTO migrations VALUES ('m20260610000000');
INSERT INTO migrations VALUES ('m20260616000000');
INSERT INTO migrations VALUES ('m20260617000000');
INSERT INTO migrations VALUES ('m20260701000000');
INSERT INTO migrations VALUES ('m20260728000000');
INSERT INTO migrations VALUES ('m20260729000000');
INSERT INTO migrations VALUES ('m20260803000000');
INSERT INTO migrations VALUES ('m20260809000000');
INSERT INTO migrations VALUES ('m20260823000000');
INSERT INTO migrations VALUES ('m20260905000000');
INSERT INTO migrations VALUES ('m20260906000000');
INSERT INTO migrations VALUES ('m20260907000000');
INSERT INTO migrations VALUES ('m20260908000000');
INSERT INTO migrations VALUES ('m20260908000001');
INSERT INTO migrations VALUES ('m20260910000000');
INSERT INTO migrations VALUES ('m20260914000000');
INSERT INTO migrations VALUES ('m20260914000001');
INSERT INTO migrations VALUES ('m20260924000000');
INSERT INTO migrations VALUES ('m20260925000000');
INSERT INTO migrations VALUES ('m20260926000000');
INSERT INTO migrations VALUES ('m20260930000000');
INSERT INTO migrations VALUES ('m20261002000000');

INSERT INTO settings VALUES (1, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'theme', 'Frontend theme (''light'' | ''dark'' | ''system'')', 'string', 'system', 0, false);
INSERT INTO settings VALUES (2, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'layout', 'Frontend layout (''material'')', 'string', 'material', 0, false);
INSERT INTO settings VALUES (3, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'dashboard_display', 'Frontend device display title (''name'' | ''serial_id'' | ''uuid'' | ''label'')', 'string', 'name', 0, false);
INSERT INTO settings VALUES (4, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'dashboard_sort', 'Frontend device sort by (''status'' | ''title'' | ''age'')', 'string', 'status', 0, false);
INSERT INTO settings VALUES (5, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'temperature_unit', 'Frontend temperature unit (''celsius'' | ''fahrenheit'')', 'string', 'celsius', 0, false);
INSERT INTO settings VALUES (6, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'file_size_si_units', 'File size in SI units (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (7, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'metrics.notify_level', 'Determines which device status will cause a notification (fail or warn)', 'numeric', '', 2, false);
INSERT INTO settings VALUES (8, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'metrics.status_filter_attributes', 'Determines which attributes should impact device status', 'numeric', '', 0, false);
INSERT INTO settings VALUES (9, '2026-12-26 00:31:59.876863+00', '2026-12-26 00:31:59.876863+00', NULL, 'metrics.status_threshold', 'Determines which threshold should impact device status', 'numeric', '', 3, false);
INSERT INTO settings VALUES (10, '2026-12-26 00:31:59.876976+00', '2026-12-26 00:31:59.876976+00', NULL, 'line_stroke', 'Temperature chart line stroke (''smooth'' | ''straight'' | ''stepline'')', 'string', 'smooth', 0, false);
INSERT INTO settings VALUES (11, '2026-12-26 00:31:59.877016+00', '2026-12-26 00:31:59.877016+00', NULL, 'metrics.repeat_notifications', 'Whether to repeat all notifications or just when values change (true | false)', 'bool', '', 0, true);
INSERT INTO settings VALUES (12, '2026-12-26 00:31:59.877053+00', '2026-12-26 00:31:59.877053+00', NULL, 'powered_on_hours_unit', 'Presentation format for device powered on time (''humanize'' | ''device_hours'')', 'string', 'humanize', 0, false);
INSERT INTO settings VALUES (13, '2026-12-26 00:31:59.877398+00', '2026-12-26 00:31:59.877398+00', NULL, 'collector.retrieve_sct_temperature_history', 'Whether to retrieve SCT Temperature history (true | false)', 'bool', '', 0, true);
INSERT INTO settings VALUES (14, '2026-12-26 00:31:59.878034+00', '2026-12-26 00:31:59.878034+00', NULL, 'metrics.notify_on_missed_ping', 'Enable notifications when collectors miss their scheduled pings (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (15, '2026-12-26 00:31:59.878034+00', '2026-12-26 00:31:59.878034+00', NULL, 'metrics.missed_ping_timeout_minutes', 'Minutes to wait before considering a collector missed (default: 60)', 'numeric', '', 60, false);
INSERT INTO settings VALUES (16, '2026-12-26 00:31:59.878034+00', '2026-12-26 00:31:59.878034+00', NULL, 'metrics.missed_ping_check_interval_mins', 'How often to check for missed pings in minutes (default: 5)', 'numeric', '', 5, false);
INSERT INTO settings VALUES (17, '2026-12-26 00:31:59.879031+00', '2026-12-26 00:31:59.879031+00', NULL, 'metrics.heartbeat_enabled', 'Enable periodic heartbeat notifications when all drives are healthy (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (18, '2026-12-26 00:31:59.879031+00', '2026-12-26 00:31:59.879031+00', NULL, 'metrics.heartbeat_interval_hours', 'Hours between heartbeat notifications (default: 24)', 'numeric', '', 24, false);
INSERT INTO settings VALUES (19, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_enabled', 'Enable scheduled health reports (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (20, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_daily_enabled', 'Enable daily reports (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (21, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_daily_time', 'Time of day for daily report in 24h format (default: 08:00)', 'string', '08:00', 0, false);
INSERT INTO settings VALUES (22, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_weekly_enabled', 'Enable weekly reports (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (23, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_weekly_day', 'Day of week for weekly report (0=Sunday, 1=Monday, default: 1)', 'numeric', '', 1, false);
INSERT INTO settings VALUES (24, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_weekly_time', 'Time of day for weekly report in 24h format (default: 08:00)', 'string', '08:00', 0, false);
INSERT INTO settings VALUES (25, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_monthly_enabled', 'Enable monthly reports (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (26, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_monthly_day', 'Day of month for monthly report (1-28, default: 1)', 'numeric', '', 1, false);
INSERT INTO settings VALUES (27, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_monthly_time', 'Time of day for monthly report in 24h format (default: 08:00)', 'string', '08:00', 0, false);
INSERT INTO settings VALUES (28, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_pdf_enabled', 'Generate PDF alongside notification report (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (29, '2026-12-26 00:31:59.879081+00', '2026-12-26 00:31:59.879081+00', NULL, 'metrics.report_pdf_path', 'Directory to save PDF reports (default: /opt/scrutiny/reports)', 'string', '/opt/scrutiny/reports', 0, false);
INSERT INTO settings VALUES (30, '2026-12-26 00:31:59.87917+00', '2026-12-26 00:31:59.87917+00', NULL, 'metrics.report_last_daily_run', 'Timestamp of last daily report run (internal, do not edit)', 'string', '', 0, false);
INSERT INTO settings VALUES (31, '2026-12-26 00:31:59.87917+00', '2026-12-26 00:31:59.87917+00', NULL, 'metrics.report_last_weekly_run', 'Timestamp of last weekly report run (internal, do not edit)', 'string', '', 0, false);
INSERT INTO settings VALUES (32, '2026-12-26 00:31:59.87917+00', '2026-12-26 00:31:59.87917+00', NULL, 'metrics.report_last_monthly_run', 'Timestamp of last monthly report run (internal, do not edit)', 'string', '', 0, false);
INSERT INTO settings VALUES (33, '2026-12-26 00:31:59.879736+00', '2026-12-26 00:31:59.879736+00', NULL, 'metrics.missed_ping_cooldown_minutes', 'Minutes between repeated missed ping notifications for the same device (0 = use timeout value)', 'numeric', '', 0, false);
INSERT INTO settings VALUES (34, '2026-12-26 00:31:59.879736+00', '2026-12-26 00:31:59.879736+00', NULL, 'metrics.notification_rate_limit', 'Maximum notifications per hour across all types (0 = unlimited)', 'numeric', '', 0, false);
INSERT INTO settings VALUES (35, '2026-12-26 00:31:59.879736+00', '2026-12-26 00:31:59.879736+00', NULL, 'metrics.notification_quiet_start', 'Time to stop sending notifications in HH:MM 24h format (empty = disabled)', 'string', '', 0, false);
INSERT INTO settings VALUES (36, '2026-12-26 00:31:59.879736+00', '2026-12-26 00:31:59.879736+00', NULL, 'metrics.notification_quiet_end', 'Time to resume sending notifications in HH:MM 24h format (empty = disabled)', 'string', '', 0, false);
INSERT INTO settings VALUES (37, '2026-12-26 00:31:59.881294+00', '2026-12-26 00:31:59.881294+00', NULL, 'metrics.notify_on_collector_error', 'Enable notifications when the collector encounters smartctl errors (true | false)', 'bool', '', 0, true);
INSERT INTO settings VALUES (38, '2026-12-26 00:31:59.881424+00', '2026-12-26 00:31:59.881424+00', NULL, 'metrics.uptime_kuma_enabled', 'Enable Uptime Kuma push monitor (true | false)', 'bool', '', 0, false);
INSERT INTO settings VALUES (39, '2026-12-26 00:31:59.881424+00', '2026-12-26 00:31:59.881424+00', NULL, 'metrics.uptime_kuma_push_url', 'Uptime Kuma push monitor URL', 'string', '', 0, false);
INSERT INTO settings VALUES (40, '2026-12-26 00:31:59.881424+00', '2026-12-26 00:31:59.881424+00', NULL, 'metrics.uptime_kuma_interval_seconds', 'Seconds between Uptime Kuma pushes (default: 60)', 'numeric', '', 60, false);
INSERT INTO settings VALUES (41, '2026-12-26 00:31:59.883897+00', '2026-12-26 00:31:59.883897+00', NULL, 'metrics.consumer_drive_profiles_enabled', 'Enable consumer ATA model-family SMART profile overrides for status and replacement-risk scoring (true | false)', 'bool', '', 0, true);
INSERT INTO settings VALUES (42, '2026-12-26 00:31:59.884218+00', '2026-12-26 00:31:59.884218+00', NULL, 'navigation.show_zfs_pools', 'Whether to show the ZFS Pools navigation link (true | false)', 'bool', '', 0, true);
INSERT INTO settings VALUES (43, '2026-12-26 00:31:59.884218+00', '2026-12-26 00:31:59.884218+00', NULL, 'navigation.show_mdadm', 'Whether to show the MDADM RAID navigation link (true | false)', 'bool', '', 0, true);
INSERT INTO settings VALUES (44, '2026-12-26 00:31:59.884218+00', '2026-12-26 00:31:59.884218+00', NULL, 'navigation.show_btrfs', 'Whether to show the Btrfs navigation link (true | false)', 'bool', '', 0, true);
INSERT INTO settings VALUES (45, '2026-12-26 00:31:59.884218+00', '2026-12-26 00:31:59.884218+00', NULL, 'navigation.show_workload', 'Whether to show the Workload navigation link (true | false)', 'bool', '', 0, true);
INSERT INTO settings VALUES (46, '2026-12-26 00:31:59.884589+00', '2026-12-26 00:31:59.884589+00', NULL, 'dashboard_columns', 'Maximum dashboard card columns on wide screens (2 | 3 | 4 | 5)', 'numeric', '', 2, false);
INSERT INTO settings VALUES (47, '2026-12-26 00:31:59.884589+00', '2026-12-26 00:31:59.884589+00', NULL, 'dashboard_density', 'Dashboard card spacing density (''comfortable'' | ''compact'')', 'string', 'comfortable', 0, false);
INSERT INTO settings VALUES (48, '2026-12-26 00:31:59.884653+00', '2026-12-26 00:31:59.884653+00', NULL, 'metrics.consumer_drive_profiles_denylist', 'Comma-separated consumer drive profile families excluded from profile matching (empty = none)', 'string', '', 0, false);
INSERT INTO settings VALUES (50, '2026-12-26 00:31:59.884718+00', '2026-12-26 00:31:59.886212+00', NULL, 'collector.store_temperature_history', 'Store new temperature history points', 'bool', '', 0, true);
INSERT INTO settings VALUES (51, '2026-12-26 00:31:59.884777+00', '2026-12-26 00:31:59.884777+00', NULL, 'dashboard_host_page_size', 'Number of SMART dashboard hosts per page (5 | 10 | 25 | 50)', 'numeric', '', 10, false);
INSERT INTO settings VALUES (52, '2026-12-26 00:31:59.886273+00', '2026-12-26 00:31:59.886273+00', NULL, 'metrics.notify_on_temperature', 'Notify when drive temperature stays at or above the threshold', 'bool', '', 0, false);
INSERT INTO settings VALUES (53, '2026-12-26 00:31:59.886315+00', '2026-12-26 00:31:59.886315+00', NULL, 'metrics.temperature_threshold_celsius', 'Temperature notification threshold in Celsius', 'numeric', '', 55, false);
INSERT INTO settings VALUES (54, '2026-12-26 00:31:59.886355+00', '2026-12-26 00:31:59.886355+00', NULL, 'metrics.temperature_duration_minutes', 'Sustained hot duration in minutes (0 = immediate)', 'numeric', '', 30, false);
INSERT INTO settings VALUES (49, '2026-12-26 00:31:59.884685+00', '2026-12-26 00:31:59.884685+00', NULL, 'dashboard_page_size', 'Number of SMART dashboard devices per page (25 | 50 | 100 | 250)', 'numeric', '', 50, false);

SELECT pg_catalog.setval('api_tokens_id_seq', 1, true);

SELECT pg_catalog.setval('attribute_overrides_id_seq', 1, false);

SELECT pg_catalog.setval('btrfs_devices_id_seq', 1, false);

SELECT pg_catalog.setval('device_self_tests_id_seq', 1, false);

SELECT pg_catalog.setval('notification_outbox_id_seq', 1, false);

SELECT pg_catalog.setval('notify_urls_id_seq', 1, false);

SELECT pg_catalog.setval('settings_id_seq', 54, true);

SELECT pg_catalog.setval('zfs_vdevs_id_seq', 1, false);

ALTER TABLE ONLY api_tokens
    ADD CONSTRAINT api_tokens_pkey PRIMARY KEY (id);

ALTER TABLE ONLY attribute_overrides
    ADD CONSTRAINT attribute_overrides_pkey PRIMARY KEY (id);

ALTER TABLE ONLY btrfs_devices
    ADD CONSTRAINT btrfs_devices_pkey PRIMARY KEY (id);

ALTER TABLE ONLY btrfs_filesystems
    ADD CONSTRAINT btrfs_filesystems_pkey PRIMARY KEY (uuid);

ALTER TABLE ONLY device_endurance_overrides
    ADD CONSTRAINT device_endurance_overrides_pkey PRIMARY KEY (wwn);

ALTER TABLE ONLY device_self_tests
    ADD CONSTRAINT device_self_tests_pkey PRIMARY KEY (id);

ALTER TABLE ONLY devices
    ADD CONSTRAINT devices_pkey PRIMARY KEY (device_id);

ALTER TABLE ONLY filesystem_capacities
    ADD CONSTRAINT filesystem_capacities_pkey PRIMARY KEY (host_id, mount_point);

ALTER TABLE ONLY filesystem_host_statuses
    ADD CONSTRAINT filesystem_host_statuses_pkey PRIMARY KEY (host_id);

ALTER TABLE ONLY mdadm_arrays
    ADD CONSTRAINT mdadm_arrays_pkey PRIMARY KEY (uuid);

ALTER TABLE ONLY migrations
    ADD CONSTRAINT migrations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY notification_outbox
    ADD CONSTRAINT notification_outbox_pkey PRIMARY KEY (id);

ALTER TABLE ONLY notify_urls
    ADD CONSTRAINT notify_urls_pkey PRIMARY KEY (id);

ALTER TABLE ONLY scheduler_leases
    ADD CONSTRAINT scheduler_leases_pkey PRIMARY KEY (name);

ALTER TABLE ONLY settings
    ADD CONSTRAINT settings_pkey PRIMARY KEY (id);

ALTER TABLE ONLY zfs_pools
    ADD CONSTRAINT zfs_pools_pkey PRIMARY KEY (guid);

ALTER TABLE ONLY zfs_vdevs
    ADD CONSTRAINT zfs_vdevs_pkey PRIMARY KEY (id);

CREATE INDEX idx_api_tokens_deleted_at ON api_tokens USING btree (deleted_at);

CREATE UNIQUE INDEX idx_api_tokens_token_hash ON api_tokens USING btree (token_hash);

CREATE INDEX idx_btrfs_devices_filesystem_uuid ON btrfs_devices USING btree (filesystem_uuid);

CREATE INDEX idx_device_self_tests_device_id ON device_self_tests USING btree (device_id);

CREATE INDEX idx_device_self_tests_device_wwn ON device_self_tests USING btree (device_wwn);

CREATE INDEX idx_device_self_tests_history ON device_self_tests USING btree (device_identity, observed_at, log_index);

CREATE INDEX idx_devices_deleted_at ON devices USING btree (deleted_at);

CREATE INDEX idx_devices_wwn ON devices USING btree (wwn);

CREATE INDEX idx_mdadm_arrays_deleted_at ON mdadm_arrays USING btree (deleted_at);

CREATE INDEX idx_notification_outbox_created_at_unix_ms ON notification_outbox USING btree (created_at_unix_ms);

CREATE INDEX idx_notification_outbox_state ON notification_outbox USING btree (state);

CREATE UNIQUE INDEX idx_override_lookup ON attribute_overrides USING btree (protocol, attribute_id, device_id, wwn);

CREATE INDEX idx_settings_deleted_at ON settings USING btree (deleted_at);

CREATE UNIQUE INDEX idx_settings_setting_key_name ON settings USING btree (setting_key_name);

CREATE INDEX idx_zfs_vdevs_parent_id ON zfs_vdevs USING btree (parent_id);

CREATE INDEX idx_zfs_vdevs_pool_guid ON zfs_vdevs USING btree (pool_guid);
