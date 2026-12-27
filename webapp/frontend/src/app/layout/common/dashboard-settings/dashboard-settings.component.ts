import { Component, OnInit, OnDestroy, inject, ChangeDetectionStrategy, ChangeDetectorRef } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import {
    AppConfig,
    DEFAULT_TEMPERATURE_THRESHOLD_CELSIUS,
    DEFAULT_TEMPERATURE_DURATION_MINUTES,
    MIN_TEMPERATURE_THRESHOLD_CELSIUS,
    MAX_TEMPERATURE_THRESHOLD_CELSIUS,
    MAX_TEMPERATURE_DURATION_MINUTES,
    DashboardColumns,
    DashboardDensity,
    DashboardHostPageSize,
    AttributeOverride,
    DashboardDisplay,
    DashboardSort,
    normalizeDashboardSort,
    MetricsNotifyLevel,
    MetricsStatusFilterAttributes,
    MetricsStatusThreshold,
    NotifyUrlEntry,
    OverrideAction,
    OverrideProtocol,
    OverrideStatus,
    TemperatureUnit,
    TimeFormat,
    LineStroke,
    Theme,
    DevicePoweredOnUnit,
} from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { AttributeOverrideService } from 'app/core/config/attribute-override.service';
import { DashboardService } from 'app/modules/dashboard/dashboard.service';
import { DeviceModel } from 'app/core/models/device-model';
import { NotifyUrlService } from 'app/core/config/notify-url.service';
import { getBasePath } from 'app/app.routing';
import { Subject } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import { MAT_DIALOG_DATA, MatDialogTitle, MatDialogContent, MatDialogActions, MatDialogClose } from '@angular/material/dialog';
import { CdkScrollable } from '@angular/cdk/scrolling';
import { MatFormField, MatLabel, MatHint } from '@angular/material/form-field';
import { MatSelect } from '@angular/material/select';
import { ReactiveFormsModule, FormsModule } from '@angular/forms';
import { MatOption } from '@angular/material/autocomplete';
import { MatInput } from '@angular/material/input';
import { MatButton, MatIconButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatExpansionPanel, MatExpansionPanelHeader, MatExpansionPanelTitle, MatExpansionPanelDescription } from '@angular/material/expansion';
import { MatTable, MatColumnDef, MatHeaderCellDef, MatHeaderCell, MatCellDef, MatCell, MatHeaderRowDef, MatHeaderRow, MatRowDef, MatRow } from '@angular/material/table';
import { MatTooltip } from '@angular/material/tooltip';
import { MatSlideToggle } from '@angular/material/slide-toggle';
import { HelpLinkIconComponent } from 'app/layout/common/help-link-icon/help-link-icon.component';
import { TemperaturePipe } from 'app/shared/temperature.pipe';

@Component({
    selector: 'app-dashboard-settings',
    templateUrl: './dashboard-settings.component.html',
    styleUrls: ['./dashboard-settings.component.scss'],
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [
        MatDialogTitle,
        CdkScrollable,
        MatDialogContent,
        MatFormField,
        MatLabel,
        MatSelect,
        ReactiveFormsModule,
        FormsModule,
        MatOption,
        MatHint,
        MatInput,
        MatButton,
        MatIcon,
        MatExpansionPanel,
        MatExpansionPanelHeader,
        MatExpansionPanelTitle,
        MatExpansionPanelDescription,
        MatTable,
        MatColumnDef,
        MatHeaderCellDef,
        MatHeaderCell,
        MatCellDef,
        MatCell,
        MatIconButton,
        MatTooltip,
        MatHeaderRowDef,
        MatHeaderRow,
        MatRowDef,
        MatRow,
        MatDialogActions,
        MatDialogClose,
        MatSlideToggle,
        HelpLinkIconComponent,
    ],
})
export class DashboardSettingsComponent implements OnInit, OnDestroy {
    readonly section = inject<{ section?: string }>(MAT_DIALOG_DATA, { optional: true })?.section ?? '';
    get immediate(): boolean {
        return this.section === 'SMART overrides' || this.section === 'Notification channels';
    }
    private readonly _configService = inject(ScrutinyConfigService);
    private readonly _overrideService = inject(AttributeOverrideService);
    private readonly _dashboardService = inject(DashboardService);
    private readonly _changeDetectorRef = inject(ChangeDetectorRef);
    private readonly _notifyUrlService = inject(NotifyUrlService);
    private readonly _httpClient = inject(HttpClient);

    dashboardDisplay: DashboardDisplay;
    dashboardSort: DashboardSort;
    dashboardColumns: DashboardColumns;
    dashboardDensity: DashboardDensity;
    dashboardHostPageSize: DashboardHostPageSize;
    hasMultipleActiveHosts = false;
    temperatureUnit: string;
    fileSizeSIUnits: boolean;
    poweredOnHoursUnit: string;
    timeFormat: string;
    lineStroke: string;
    theme: string;
    retrieveSCTTemperatureHistory: boolean;
    storeTemperatureHistory: boolean;
    notifyLevel: number;
    statusThreshold: number;
    statusFilterAttributes: number;
    repeatNotifications: boolean;

    // Collector error settings
    notifyOnCollectorError: boolean;

    notifyOnTemperature = false;
    temperatureThresholdDisplay: number | null = DEFAULT_TEMPERATURE_THRESHOLD_CELSIUS;
    temperatureDurationMinutes: number | null = DEFAULT_TEMPERATURE_DURATION_MINUTES;
    readonly maxTemperatureDurationMinutes = MAX_TEMPERATURE_DURATION_MINUTES;

    get temperatureThresholdCelsius(): number | null {
        const value = this.temperatureThresholdDisplay;
        if (value == null || !Number.isFinite(value)) {
            return null;
        }
        return Math.round(this.temperatureUnit === 'fahrenheit' ? TemperaturePipe.fahrenheitToCelsius(value) : value);
    }

    set temperatureThresholdCelsius(value: number | null) {
        this.temperatureThresholdDisplay = value == null ? null : this.temperatureUnit === 'fahrenheit' ? TemperaturePipe.celsiusToFahrenheit(value) : value;
    }

    setTemperatureUnit(unit: string): void {
        const value = this.temperatureThresholdDisplay;
        let celsius = value == null ? null : this.temperatureUnit === 'fahrenheit' ? TemperaturePipe.fahrenheitToCelsius(value) : value;
        if (celsius != null && !this.temperatureThresholdInvalid) {
            // Keep valid boundary values in range despite floating-point conversion error.
            celsius = Math.min(MAX_TEMPERATURE_THRESHOLD_CELSIUS, Math.max(MIN_TEMPERATURE_THRESHOLD_CELSIUS, celsius));
        }
        this.temperatureUnit = unit;
        this.temperatureThresholdCelsius = celsius;
    }

    normalizeTemperatureThreshold(): void {
        if (!this.temperatureThresholdInvalid) {
            const celsius = this.temperatureThresholdCelsius;
            this.temperatureThresholdCelsius = celsius;
        }
    }

    get temperatureThresholdMin(): number {
        return this.temperatureUnit === 'fahrenheit' ? TemperaturePipe.celsiusToFahrenheit(MIN_TEMPERATURE_THRESHOLD_CELSIUS) : MIN_TEMPERATURE_THRESHOLD_CELSIUS;
    }

    get temperatureThresholdMax(): number {
        return this.temperatureUnit === 'fahrenheit' ? TemperaturePipe.celsiusToFahrenheit(MAX_TEMPERATURE_THRESHOLD_CELSIUS) : MAX_TEMPERATURE_THRESHOLD_CELSIUS;
    }

    get temperatureThresholdInvalid(): boolean {
        const value = this.temperatureThresholdDisplay;
        return value == null || !Number.isFinite(value) || value < this.temperatureThresholdMin || value > this.temperatureThresholdMax;
    }

    get temperatureDurationInvalid(): boolean {
        return (
            this.temperatureDurationMinutes == null ||
            !Number.isInteger(this.temperatureDurationMinutes) ||
            this.temperatureDurationMinutes < 0 ||
            this.temperatureDurationMinutes > MAX_TEMPERATURE_DURATION_MINUTES
        );
    }

    get temperatureSettingsInvalid(): boolean {
        return this.notifyOnTemperature && (this.temperatureThresholdInvalid || this.temperatureDurationInvalid);
    }

    // Btrfs and ZFS usage alert, percent; 0 disables it
    filesystemUsageThresholdPercent: number | null = 0;

    get filesystemUsageThresholdInvalid(): boolean {
        const value = this.filesystemUsageThresholdPercent;
        return value == null || !Number.isInteger(value) || value < 0 || value > 100;
    }

    // Archive drives that stop reporting, days; 0 disables it
    autoArchiveStaleDays: number | null = 0;
    autoArchiveStaleDaysConfig = 0;

    get autoArchiveStaleDaysInvalid(): boolean {
        const value = this.autoArchiveStaleDays;
        return value == null || !Number.isInteger(value) || value < 0 || value > 3650;
    }

    // Overdue self-test warning, days of power-on time; 0 disables it
    selfTestMaxAgeDays: number | null = 0;

    get selfTestMaxAgeDaysInvalid(): boolean {
        const value = this.selfTestMaxAgeDays;
        return value == null || !Number.isInteger(value) || value < 0 || value > 3650;
    }

    get notificationSettingsInvalid(): boolean {
        if (this.section && this.section !== 'Health and alerts') return false;
        return this.temperatureSettingsInvalid || this.filesystemUsageThresholdInvalid || this.autoArchiveStaleDaysInvalid || this.selfTestMaxAgeDaysInvalid;
    }

    // Missed ping settings
    notifyOnMissedPing: boolean;
    missedPingTimeoutMinutes: number;
    missedPingCheckIntervalMins: number;

    // Notification cooldown / rate limiting
    missedPingCooldownMinutes: number;
    notificationRateLimit: number;

    // Quiet hours
    notificationQuietStart: string;
    notificationQuietEnd: string;

    // Heartbeat settings
    heartbeatEnabled: boolean;
    heartbeatIntervalHours: number;

    // Uptime Kuma settings
    uptimeKumaConfig: AppConfig['uptime_kuma_config'];
    uptimeKumaEnabled: boolean;
    uptimeKumaPushURL: string;
    uptimeKumaIntervalSeconds: number;
    uptimeKumaTestLoading = false;
    uptimeKumaTestResult: string | null = null;

    // Navigation visibility settings
    showZFSPools: boolean;
    showMDADM: boolean;
    showBtrfs: boolean;
    showWorkload: boolean;

    // Report settings
    reportEnabled: boolean;
    reportDailyEnabled: boolean;
    consumerDriveProfilesEnabled: boolean;
    consumerDriveProfilesDenylist: string;
    reportDailyTime: string;
    reportWeeklyEnabled: boolean;
    reportWeeklyDay: number;
    reportWeeklyTime: string;
    reportMonthlyEnabled: boolean;
    reportMonthlyDay: number;
    reportMonthlyTime: string;
    reportPDFEnabled: boolean;

    // Attribute overrides
    overrides: AttributeOverride[] = [];
    overrideDevices: DeviceModel[] = [];
    overrideError: string | null = null;
    displayedColumns: string[] = ['protocol', 'attribute_id', 'device', 'action', 'source', 'actions'];
    protocols: OverrideProtocol[] = ['ATA', 'NVMe', 'SCSI', 'eMMC'];
    actions: { value: OverrideAction; label: string }[] = [
        { value: 'ignore', label: 'Ignore' },
        { value: 'force_status', label: 'Force Status' },
        { value: 'acknowledge', label: 'Acknowledge Current Value' },
        { value: '', label: 'Custom Threshold' },
    ];
    statuses: OverrideStatus[] = ['passed', 'warn', 'failed'];

    // New override form
    newOverride: Partial<AttributeOverride> = {
        protocol: 'ATA',
        attribute_id: '',
        action: 'ignore',
    };

    // Notification URL management
    notifyUrls: NotifyUrlEntry[] = [];
    notifyUrlError = '';
    addUrlError = '';
    notifyUrlColumns: string[] = ['label', 'url', 'source', 'heartbeat', 'actions'];
    showAddUrlForm = false;
    selectedEngine: 'shoutrrr' | 'apprise' = 'shoutrrr';
    selectedShoutrrrService: 'custom' | 'smtp' | 'discord' | 'slack' | 'telegram' = 'custom';
    selectedAppriseService: 'custom' | 'email' | 'discord' | 'slack' | 'telegram' = 'custom';
    newUrlRaw = '';
    newAppriseUrlRaw = '';
    newUrlLabel = '';
    newUrlHeartbeatEnabled = false;
    // SMTP fields
    smtpHost = '';
    smtpPort = '587';
    smtpUsername = '';
    smtpPassword = '';
    smtpFrom = '';
    smtpTo = '';
    // Discord
    discordWebhookUrl = '';
    // Slack
    slackWebhookUrl = '';
    // Telegram
    telegramToken = '';
    telegramChatId = '';
    // Test notification state
    testingUrlId: number | null = null;

    // Private
    private readonly _unsubscribeAll: Subject<void>;

    constructor() {
        // Set the private defaults
        this._unsubscribeAll = new Subject();
    }

    ngOnDestroy(): void {
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    ngOnInit(): void {
        // Subscribe to config changes
        this._configService.config$.pipe(takeUntil(this._unsubscribeAll)).subscribe((config: AppConfig) => {
            // Store the config
            this.dashboardDisplay = config.dashboard_display;
            this.dashboardSort = normalizeDashboardSort(config.dashboard_sort);
            this.dashboardColumns = config.dashboard_columns;
            this.dashboardDensity = config.dashboard_density;
            this.dashboardHostPageSize = config.dashboard_host_page_size ?? 10;
            this.temperatureUnit = config.temperature_unit;
            this.fileSizeSIUnits = config.file_size_si_units;
            this.poweredOnHoursUnit = config.powered_on_hours_unit;
            this.timeFormat = config.time_format;
            this.lineStroke = config.line_stroke;
            this.theme = config.theme;

            this.retrieveSCTTemperatureHistory = config.collector.retrieve_sct_temperature_history;
            this.storeTemperatureHistory = config.collector.store_temperature_history ?? true;

            this.notifyLevel = config.metrics.notify_level;
            this.statusFilterAttributes = config.metrics.status_filter_attributes;
            this.statusThreshold = config.metrics.status_threshold;
            this.repeatNotifications = config.metrics.repeat_notifications;

            // Collector error settings
            this.notifyOnCollectorError = config.metrics.notify_on_collector_error ?? true;

            this.notifyOnTemperature = config.metrics.notify_on_temperature ?? false;
            this.temperatureThresholdCelsius = config.metrics.temperature_threshold_celsius ?? DEFAULT_TEMPERATURE_THRESHOLD_CELSIUS;
            this.temperatureDurationMinutes = config.metrics.temperature_duration_minutes ?? DEFAULT_TEMPERATURE_DURATION_MINUTES;
            this.filesystemUsageThresholdPercent = config.metrics.filesystem_usage_threshold_percent ?? 0;

            // Missed ping settings
            this.notifyOnMissedPing = config.metrics.notify_on_missed_ping ?? false;
            this.missedPingTimeoutMinutes = config.metrics.missed_ping_timeout_minutes ?? 60;
            this.missedPingCheckIntervalMins = config.metrics.missed_ping_check_interval_mins ?? 5;

            // Notification cooldown / rate limiting
            this.missedPingCooldownMinutes = config.metrics.missed_ping_cooldown_minutes ?? 0;
            this.notificationRateLimit = config.metrics.notification_rate_limit ?? 0;

            // Quiet hours
            this.notificationQuietStart = config.metrics.notification_quiet_start ?? '';
            this.notificationQuietEnd = config.metrics.notification_quiet_end ?? '';

            // Heartbeat settings
            this.heartbeatEnabled = config.metrics.heartbeat_enabled ?? false;
            this.heartbeatIntervalHours = config.metrics.heartbeat_interval_hours ?? 24;

            // Uptime Kuma settings
            this.uptimeKumaConfig = config.uptime_kuma_config;
            this.autoArchiveStaleDays = config.metrics.auto_archive_stale_days ?? 0;
            this.selfTestMaxAgeDays = config.metrics.self_test_max_age_days ?? 0;
            this.autoArchiveStaleDaysConfig = config.auto_archive_stale_days_config ?? 0;
            this.uptimeKumaEnabled = config.metrics.uptime_kuma_enabled ?? false;
            this.uptimeKumaPushURL = config.metrics.uptime_kuma_push_url ?? '';
            this.uptimeKumaIntervalSeconds = config.metrics.uptime_kuma_interval_seconds ?? 60;

            // Navigation visibility settings
            this.showZFSPools = config.navigation?.show_zfs_pools ?? true;
            this.showMDADM = config.navigation?.show_mdadm ?? true;
            this.showBtrfs = config.navigation?.show_btrfs ?? true;
            this.showWorkload = config.navigation?.show_workload ?? true;

            // Report settings
            this.reportEnabled = config.metrics.report_enabled ?? false;
            this.reportDailyEnabled = config.metrics.report_daily_enabled ?? false;
            this.consumerDriveProfilesEnabled = config.metrics.consumer_drive_profiles_enabled ?? true;
            this.consumerDriveProfilesDenylist = config.metrics.consumer_drive_profiles_denylist ?? '';
            this.reportDailyTime = config.metrics.report_daily_time ?? '08:00';
            this.reportWeeklyEnabled = config.metrics.report_weekly_enabled ?? false;
            this.reportWeeklyDay = config.metrics.report_weekly_day ?? 1;
            this.reportWeeklyTime = config.metrics.report_weekly_time ?? '08:00';
            this.reportMonthlyEnabled = config.metrics.report_monthly_enabled ?? false;
            this.reportMonthlyDay = config.metrics.report_monthly_day ?? 1;
            this.reportMonthlyTime = config.metrics.report_monthly_time ?? '08:00';
            this.reportPDFEnabled = config.metrics.report_pdf_enabled ?? false;
        });

        // Load attribute overrides
        if (!this.section || this.section === 'SMART overrides') {
            this.loadOverrides();
            this.loadOverrideDevices();
        }
        if (!this.section || this.section === 'Notification channels') this.loadNotifyUrls();
        if (this.section === 'Display') {
            this._dashboardService
                .getSummaryPage({ page: 1, groupBy: 'host' })
                .pipe(takeUntil(this._unsubscribeAll))
                .subscribe((page) => {
                    this.hasMultipleActiveHosts = page.pagination?.unfiltered_host_count > 1;
                    this._changeDetectorRef.markForCheck();
                });
        }
    }

    loadOverrides(): void {
        this._overrideService
            .getOverrides()
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe((overrides) => {
                this.overrides = overrides;
            });
    }

    loadOverrideDevices(): void {
        this._dashboardService
            .getSummaryData()
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe((summary) => {
                this.overrideDevices = Object.values(summary).map((entry) => entry.device);
                this.hasMultipleActiveHosts = new Set(this.overrideDevices.filter((device) => !device.archived).map((device) => device.host_id)).size > 1;
                this._changeDetectorRef.markForCheck();
            });
    }

    addOverride(): void {
        this.overrideError = null;
        if (!this.newOverride.protocol || !this.newOverride.attribute_id) {
            this.overrideError = 'Choose a protocol and attribute ID.';
            return;
        }
        if (this.newOverride.action === '' && this.newOverride.warn_above == null && this.newOverride.fail_above == null) {
            return;
        }
        if (this.newOverride.action === 'force_status' && !this.newOverride.status) {
            return;
        }
        if (
            this.newOverride.action === '' &&
            this.newOverride.warn_above != null &&
            this.newOverride.fail_above != null &&
            this.newOverride.warn_above >= this.newOverride.fail_above
        ) {
            this.overrideError = 'Fail Above must be greater than Warn Above. Use only Fail Above for a fail-only threshold.';
            return;
        }

        const override: AttributeOverride = {
            protocol: this.newOverride.protocol as OverrideProtocol,
            attribute_id: this.newOverride.attribute_id,
            action: this.newOverride.action as OverrideAction,
            device_id: this.newOverride.device_id || '',
            status: this.newOverride.status as OverrideStatus,
            warn_above: this.newOverride.warn_above,
            fail_above: this.newOverride.fail_above,
        };

        this._overrideService
            .saveOverride(override)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                next: (saved) => {
                    this.overrides = [...this.overrides, saved];
                    this.newOverride = { protocol: 'ATA', attribute_id: '', action: 'ignore' };
                },
                error: (error) => {
                    this.overrideError = error?.error?.error || 'Could not save override.';
                },
            });
    }

    overrideDeviceLabel(override: AttributeOverride): string {
        const device = this.overrideDevices.find((entry) => entry.device_id === override.device_id);
        if (device) {
            return `${device.model_name} (${device.serial_number || device.device_name || device.device_id})`;
        }
        return override.wwn ? `Legacy WWN: ${override.wwn}` : 'All devices';
    }

    removeOverride(override: AttributeOverride): void {
        if (!override.id || override.source === 'config') {
            return;
        }

        this._overrideService
            .deleteOverride(override.id)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe(() => {
                this.overrides = this.overrides.filter((o) => o.id !== override.id);
            });
    }

    getActionLabel(action: string): string {
        const found = this.actions.find((a) => a.value === action);
        return found ? found.label : 'Custom Threshold';
    }

    // Notification URL methods

    get hasSkippedTargets(): boolean {
        return this.notifyUrls.some((entry) => !!entry.skipReason);
    }

    loadNotifyUrls(): void {
        this._notifyUrlService
            .getNotifyUrls()
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe((urls) => {
                this.notifyUrls = urls;
                this._changeDetectorRef.markForCheck();
            });
    }

    deleteNotifyUrl(entry: NotifyUrlEntry): void {
        if (!entry.id || entry.source !== 'ui') {
            return;
        }
        this._notifyUrlService
            .deleteNotifyUrl(entry.id)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe(() => {
                this.notifyUrls = this.notifyUrls.filter((u) => u.id !== entry.id);
                this._changeDetectorRef.markForCheck();
                this.notifyUrlError = '';
            });
    }

    testNotifyUrl(entry: NotifyUrlEntry): void {
        if (!entry.id) {
            return;
        }
        this.testingUrlId = entry.id;
        this.notifyUrlError = '';
        this._notifyUrlService
            .testNotifyUrl(entry.id)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                next: () => {
                    this.testingUrlId = null;
                },
                error: (err) => {
                    this.testingUrlId = null;
                    this.notifyUrlError = this.notifyUrlErrorMessage(err, 'Test notification failed.');
                },
            });
    }

    toggleHeartbeat(entry: NotifyUrlEntry, toggle: { checked: boolean }): void {
        if (!entry.id) {
            return;
        }
        this.notifyUrlError = '';
        const newValue = !entry.heartbeatEnabled;
        this._notifyUrlService
            .setHeartbeatEnabled(entry.id, newValue)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                next: () => {
                    entry.heartbeatEnabled = newValue;
                },
                error: (err) => {
                    // The switch already moved, and a reload can fail too, so move it back here.
                    toggle.checked = entry.heartbeatEnabled;
                    this.notifyUrlError = this.notifyUrlErrorMessage(err, 'Could not change the heartbeat setting. Try again.');
                    this._changeDetectorRef.markForCheck();
                    this.loadNotifyUrls();
                },
            });
    }

    buildShoutrrrUrl(): string {
        switch (this.selectedShoutrrrService) {
            case 'custom':
                return this.newUrlRaw.trim();
            case 'smtp': {
                if (!this.smtpHost || !this.smtpFrom || !this.smtpTo) {
                    return '';
                }
                const user = encodeURIComponent(this.smtpUsername);
                const pass = encodeURIComponent(this.smtpPassword);
                const auth = this.smtpUsername ? `${user}:${pass}@` : '';
                return `smtp://${auth}${this.smtpHost}:${this.smtpPort}/?fromaddress=${encodeURIComponent(this.smtpFrom)}&toaddresses=${encodeURIComponent(this.smtpTo)}`;
            }
            case 'discord': {
                const match = this.discordWebhookUrl.match(/webhooks\/(\d+)\/([^/?]+)/);
                return match ? `discord://${match[2]}@${match[1]}` : '';
            }
            case 'slack': {
                const match = this.slackWebhookUrl.match(/services\/([^/]+)\/([^/]+)\/([^/?]+)/);
                return match ? `slack://hook:${match[1]}/${match[2]}/${match[3]}` : '';
            }
            case 'telegram':
                return this.telegramToken && this.telegramChatId ? `telegram://${this.telegramToken}@telegram?chats=${this.telegramChatId}` : '';
            default:
                return '';
        }
    }

    buildAppriseUrl(): string {
        switch (this.selectedAppriseService) {
            case 'custom':
                return this.buildCustomAppriseUrl();
            case 'email':
                return this.buildEmailAppriseUrl();
            case 'discord':
                return this.discordWebhookUrl.trim() ? `apprise+${this.discordWebhookUrl.trim()}` : '';
            case 'slack':
                return this.slackWebhookUrl.trim() ? `apprise+${this.slackWebhookUrl.trim()}` : '';
            case 'telegram':
                return this.telegramToken && this.telegramChatId ? `apprise+tgram://${this.telegramToken}/${this.telegramChatId}/` : '';
            default:
                return '';
        }
    }

    private buildCustomAppriseUrl(): string {
        const rawUrl = this.newAppriseUrlRaw.trim();
        if (!rawUrl) {
            return '';
        }
        return rawUrl.startsWith('apprise+') ? rawUrl : `apprise+${rawUrl}`;
    }

    private buildEmailAppriseUrl(): string {
        if (!this.smtpHost || !this.smtpFrom || !this.smtpTo) {
            return '';
        }
        const fromDomain = this.smtpFrom.includes('@') ? this.smtpFrom.split('@').pop() : '';
        const domain = fromDomain || this.smtpHost;
        const scheme = this.smtpPort === '25' ? 'mailto' : 'mailtos';
        const params = new URLSearchParams();
        params.set('smtp', this.smtpHost);
        params.set('from', this.smtpFrom);
        params.set('to', this.smtpTo);
        if (this.smtpUsername) {
            params.set('user', this.smtpUsername);
        }
        if (this.smtpPassword) {
            params.set('pass', this.smtpPassword);
        }
        const port = this.smtpPort ? `:${this.smtpPort}` : '';
        return `apprise+${scheme}://${domain}${port}?${params.toString()}`;
    }

    buildNotifyUrl(): string {
        return this.selectedEngine === 'apprise' ? this.buildAppriseUrl() : this.buildShoutrrrUrl();
    }

    addNotifyUrl(): void {
        const url = this.buildNotifyUrl();
        if (!url) {
            return;
        }
        const label = this.newUrlLabel.trim();
        this.addUrlError = '';

        this._notifyUrlService
            .addNotifyUrl(url, label, this.newUrlHeartbeatEnabled)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                next: (saved) => {
                    this.notifyUrls = [...this.notifyUrls, saved];
                    this.showAddUrlForm = false;
                    this.resetAddForm();
                },
                error: (err) => {
                    this.addUrlError = this.notifyUrlErrorMessage(err, 'Could not save the notification URL.');
                },
            });
    }

    // Prefer the server's message (for example the 400 for script:// or unsafe apprise+ URLs).
    notifyUrlErrorMessage(err: any, fallback: string): string {
        return err?.error?.error || err?.error?.errors?.[0] || fallback;
    }

    resetAddForm(): void {
        this.addUrlError = '';
        this.selectedEngine = 'shoutrrr';
        this.selectedShoutrrrService = 'custom';
        this.selectedAppriseService = 'custom';
        this.newUrlRaw = '';
        this.newAppriseUrlRaw = '';
        this.newUrlLabel = '';
        this.newUrlHeartbeatEnabled = false;
        this.smtpHost = '';
        this.smtpPort = '587';
        this.smtpUsername = '';
        this.smtpPassword = '';
        this.smtpFrom = '';
        this.smtpTo = '';
        this.discordWebhookUrl = '';
        this.slackWebhookUrl = '';
        this.telegramToken = '';
        this.telegramChatId = '';
    }

    saveSettings(): void {
        if (this.notificationSettingsInvalid) {
            return;
        }
        this.normalizeTemperatureThreshold();
        const newSettings: AppConfig = {
            navigation: {
                show_zfs_pools: this.showZFSPools,
                show_mdadm: this.showMDADM,
                show_btrfs: this.showBtrfs,
                show_workload: this.showWorkload,
            },
            dashboard_display: this.dashboardDisplay as DashboardDisplay,
            dashboard_sort: this.dashboardSort as DashboardSort,
            dashboard_columns: this.dashboardColumns as DashboardColumns,
            dashboard_density: this.dashboardDensity as DashboardDensity,
            dashboard_host_page_size: this.dashboardHostPageSize as DashboardHostPageSize,
            temperature_unit: this.temperatureUnit as TemperatureUnit,
            time_format: this.timeFormat as TimeFormat,
            file_size_si_units: this.fileSizeSIUnits,
            powered_on_hours_unit: this.poweredOnHoursUnit as DevicePoweredOnUnit,
            line_stroke: this.lineStroke as LineStroke,
            theme: this.theme as Theme,
            collector: {
                retrieve_sct_temperature_history: this.retrieveSCTTemperatureHistory,
                store_temperature_history: this.storeTemperatureHistory,
            },
            metrics: {
                notify_level: this.notifyLevel as MetricsNotifyLevel,
                status_filter_attributes: this.statusFilterAttributes as MetricsStatusFilterAttributes,
                status_threshold: this.statusThreshold as MetricsStatusThreshold,
                repeat_notifications: this.repeatNotifications,
                notify_on_collector_error: this.notifyOnCollectorError,
                notify_on_temperature: this.notifyOnTemperature,
                temperature_threshold_celsius: this.temperatureThresholdInvalid ? DEFAULT_TEMPERATURE_THRESHOLD_CELSIUS : this.temperatureThresholdCelsius,
                temperature_duration_minutes: this.temperatureDurationInvalid ? DEFAULT_TEMPERATURE_DURATION_MINUTES : this.temperatureDurationMinutes,
                filesystem_usage_threshold_percent: this.filesystemUsageThresholdInvalid ? 0 : this.filesystemUsageThresholdPercent,
                notify_on_missed_ping: this.notifyOnMissedPing,
                missed_ping_timeout_minutes: this.missedPingTimeoutMinutes,
                auto_archive_stale_days: this.autoArchiveStaleDaysInvalid ? 0 : this.autoArchiveStaleDays,
                self_test_max_age_days: this.selfTestMaxAgeDaysInvalid ? 0 : this.selfTestMaxAgeDays,
                missed_ping_check_interval_mins: this.missedPingCheckIntervalMins,
                missed_ping_cooldown_minutes: this.missedPingCooldownMinutes,
                notification_rate_limit: this.notificationRateLimit,
                notification_quiet_start: this.notificationQuietStart,
                notification_quiet_end: this.notificationQuietEnd,
                heartbeat_enabled: this.heartbeatEnabled,
                heartbeat_interval_hours: this.heartbeatIntervalHours,
                uptime_kuma_enabled: this.uptimeKumaEnabled,
                uptime_kuma_push_url: this.uptimeKumaPushURL,
                uptime_kuma_interval_seconds: this.uptimeKumaIntervalSeconds,
                report_enabled: this.reportEnabled,
                report_daily_enabled: this.reportDailyEnabled,
                consumer_drive_profiles_enabled: this.consumerDriveProfilesEnabled,
                consumer_drive_profiles_denylist: this.consumerDriveProfilesDenylist?.trim() ?? '',
                report_daily_time: this.reportDailyTime,
                report_weekly_enabled: this.reportWeeklyEnabled,
                report_weekly_day: this.reportWeeklyDay,
                report_weekly_time: this.reportWeeklyTime,
                report_monthly_enabled: this.reportMonthlyEnabled,
                report_monthly_day: this.reportMonthlyDay,
                report_monthly_time: this.reportMonthlyTime,
                report_pdf_enabled: this.reportPDFEnabled,
            },
        };
        // Send only fields shown in this panel. The service merges them with the latest server settings.
        const { navigation, metrics, collector, ...display } = newSettings;
        const report = this.section === 'Scheduled reports';
        if (this.section === 'Display') this._configService.config = display;
        else if (this.section === 'Navigation') this._configService.config = { navigation };
        else if (report || this.section === 'Health and alerts') {
            const selected = Object.fromEntries(Object.entries(metrics).filter(([key]) => key.startsWith('report_') === report));
            this._configService.config = report ? { metrics: selected } : { metrics: selected, collector };
        } else if (!this.section) this._configService.config = newSettings;
    }

    testUptimeKuma(): void {
        this.uptimeKumaTestLoading = true;
        this.uptimeKumaTestResult = null;
        this._httpClient
            .post<{ success: boolean; errors?: string[] }>(getBasePath() + '/api/health/uptime-kuma-test', {})
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                next: (resp) => {
                    this.uptimeKumaTestLoading = false;
                    this.uptimeKumaTestResult = resp.success ? 'success' : 'error';
                },
                error: () => {
                    this.uptimeKumaTestLoading = false;
                    this.uptimeKumaTestResult = 'error';
                },
            });
    }

    formatLabel(value: number): number {
        return value;
    }
}
