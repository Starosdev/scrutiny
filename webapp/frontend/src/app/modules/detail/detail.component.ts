import { DashboardDeviceArchiveDialogComponent } from 'app/layout/common/dashboard-device-archive-dialog/dashboard-device-archive-dialog.component';
import { DashboardDeviceArchiveDialogService } from 'app/layout/common/dashboard-device-archive-dialog/dashboard-device-archive-dialog.service';
import { DashboardDeviceDeleteDialogComponent } from 'app/layout/common/dashboard-device-delete-dialog/dashboard-device-delete-dialog.component';
import { DriveExportData, DriveExportDialogComponent } from 'app/layout/common/drive-export-dialog/drive-export-dialog.component';
import { staleReading } from '../dashboard/register/drive-health';
import { selfTestAgeHours } from './self-test-age';
import { InterfaceService } from 'app/core/interface.service';
import { RegisterState } from '../dashboard/register/register-state.service';
import { Router, RouterLink } from '@angular/router';
import { emmcReading } from './emmc-reading';
import { readingChange } from './reading-change';
import { ReadingTraceComponent } from './reading-trace.component';
import humanizeDuration from 'humanize-duration';
import { AfterViewInit, ChangeDetectorRef, Component, HostListener, LOCALE_ID, OnDestroy, OnInit, ViewChild, inject, ChangeDetectionStrategy } from '@angular/core';
import { DatePipe, Location, formatDate, NgClass, NgTemplateOutlet, UpperCasePipe, DecimalPipe, PercentPipe } from '@angular/common';
import { ApexOptions, ChartComponent } from 'ng-apexcharts';
import { AppConfig } from 'app/core/config/app.config';
import { DeviceErrorLogModel } from 'app/core/models/device-error-log-model';
import { DeviceSelfTestModel } from 'app/core/models/device-selftest-model';
import { DetailService } from './detail.service';
import { DetailSettingsComponent } from 'app/layout/common/detail-settings/detail-settings.component';
import { AttributeHistoryDialogComponent, AttributeHistoryData } from 'app/layout/common/attribute-history-dialog/attribute-history-dialog.component';
import { MatDialog as MatDialog } from '@angular/material/dialog';
import { MatSort, MatSortHeader } from '@angular/material/sort';
import {
    MatTableDataSource as MatTableDataSource,
    MatTable,
    MatColumnDef,
    MatHeaderCellDef,
    MatHeaderCell,
    MatCellDef,
    MatCell,
    MatFooterCellDef,
    MatFooterCell,
    MatHeaderRowDef,
    MatHeaderRow,
    MatRowDef,
    MatRow,
    MatFooterRowDef,
    MatFooterRow,
} from '@angular/material/table';
import { Subject, Observable, Subscription } from 'rxjs';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { animate, state, style, transition, trigger } from '@angular/animations';
import { TreoMediaWatcherService } from '@treo/services/media-watcher';
import { takeUntil } from 'rxjs/operators';
import { DeviceModel } from 'app/core/models/device-model';
import { SmartModel } from 'app/core/models/measurements/smart-model';
import { SmartAttributeModel } from 'app/core/models/measurements/smart-attribute-model';
import { AttributeMetadataModel } from 'app/core/models/thresholds/attribute-metadata-model';
import { DeviceStatusPipe } from 'app/shared/device-status.pipe';
import { PerformanceModel, PerformanceBaselineModel, PerformanceResponseWrapper } from 'app/core/models/measurements/performance-model';
import { ReplacementRiskModel, RiskCategory } from 'app/core/models/replacement-risk-model';
import { LatencyPipe } from 'app/shared/latency.pipe';
import { FileSizePipe } from 'app/shared/file-size.pipe';
import { AttributeOverrideService } from 'app/core/config/attribute-override.service';
import { AttributeOverride, OverrideProtocol } from 'app/core/config/app.config';
import { angularLongDateTime, apexShortDateTime } from 'app/shared/time-format.utils';
import { MatIconButton, MatButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatTooltip } from '@angular/material/tooltip';
import { FilesystemCapacityModel, FilesystemHostStatusModel } from 'app/core/models/filesystem-summary-model';
import { filesystemUsageClass } from 'app/shared/filesystem-usage.utils';
import { getReleaseUrl } from 'app/shared/release-url.utils';
import { MatMenuTrigger, MatMenu, MatMenuItem } from '@angular/material/menu';
import { MenuTriggerRestoreFocusDirective } from 'app/shared/menu-trigger-restore-focus.directive';
import { TreoCardComponent } from '../../../@treo/components/card/card.component';
import { MatButtonToggleGroup, MatButtonToggle } from '@angular/material/button-toggle';
import { MatProgressBar } from '@angular/material/progress-bar';
import { FileSizePipe as FileSizePipe_1 } from '../../shared/file-size.pipe';
import { DeviceTitlePipe } from '../../shared/device-title.pipe';
import { DeviceStatusPipe as DeviceStatusPipe_1 } from '../../shared/device-status.pipe';
import { TemperaturePipe } from '../../shared/temperature.pipe';
import { DeviceHoursPipe } from '../../shared/device-hours.pipe';
import { LatencyPipe as LatencyPipe_1 } from '../../shared/latency.pipe';

// from Constants.go - these must match
const AttributeStatusPassed = 0;
const AttributeStatusFailedSmart = 1;
const AttributeStatusWarningScrutiny = 2;
const AttributeStatusFailedScrutiny = 4;

// Match equivalent smartctl and Scrutiny labels, never just the ID.
const ataNameAliases = new Map([
    ['raw read error rate', 'read error rate'],
    ['reallocated sector ct', 'reallocated sectors count'],
    ['retired block count', 'reallocated sectors count'],
    ['reallocated block count', 'reallocated sectors count'],
    ['reallocate nand blk cnt', 'reallocated sectors count'],
    ['calibration retry count', 'recalibration retries or calibration retry count'],
    ['runtime bad block', 'sata downshift error count or runtime bad block'],
    ['end to end error count', 'end to end error'],
    ['reported uncorrect', 'reported uncorrectable errors'],
    ['uncorrectable error cnt', 'reported uncorrectable errors'],
    ['reported uncorr errors', 'reported uncorrectable errors'],
    ['reported ue counts', 'reported uncorrectable errors'],
    ['command timeouts', 'command timeout'],
    ['temperature celsius', 'temperature'],
    ['temperature internal', 'temperature'],
    ['drive temperature', 'temperature'],
    ['device temperature', 'temperature'],
    // Scrutiny converts these to hours.
    ['power on minutes', 'power on hours'],
    ['power on half minutes', 'power on hours'],
    ['power on seconds', 'power on hours'],
    ['power on hours and msec', 'power on hours'],
    ['reallocated event count', 'reallocation event count'],
    ['current pending sector', 'current pending sector count'],
    ['pending sector count', 'current pending sector count'],
    ['current pending ecc cnt', 'current pending sector count'],
    ['offline uncorrectable', '(offline) uncorrectable sector count'],
    ['uncorrectable sector ct', '(offline) uncorrectable sector count'],
    ['udma crc error count', 'ultradma crc error count'],
    ['free fall sensor', 'free fall protection'],
]);

function canonicalAtaName(label: string): string {
    const name = label
        .toLowerCase()
        .replace(/[ _/-]+/g, ' ')
        .trim();
    return ataNameAliases.get(name) ?? name;
}

@Component({
    selector: 'detail',
    templateUrl: './detail.component.html',
    styleUrls: ['./detail.component.scss'],
    animations: [
        trigger('detailExpand', [
            state('collapsed', style({ height: '0px', minHeight: '0' })),
            state('expanded', style({ height: '*' })),
            transition('expanded <=> collapsed', animate('225ms cubic-bezier(0.4, 0.0, 0.2, 1)')),
        ]),
    ],
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [
        RouterLink,
        DatePipe,
        ReadingTraceComponent,
        MatIconButton,
        MatIcon,
        MatTooltip,
        MatButton,
        MatMenuTrigger,
        MenuTriggerRestoreFocusDirective,
        MatMenu,
        MatMenuItem,
        TreoCardComponent,
        NgClass,
        NgTemplateOutlet,
        MatButtonToggleGroup,
        MatButtonToggle,
        ChartComponent,
        MatTable,
        MatSort,
        MatColumnDef,
        MatHeaderCellDef,
        MatHeaderCell,
        MatSortHeader,
        MatCellDef,
        MatCell,
        MatFooterCellDef,
        MatFooterCell,
        MatHeaderRowDef,
        MatHeaderRow,
        MatRowDef,
        MatRow,
        MatFooterRowDef,
        MatFooterRow,
        MatProgressBar,
        UpperCasePipe,
        DecimalPipe,
        PercentPipe,
        FileSizePipe_1,
        DeviceTitlePipe,
        DeviceStatusPipe_1,
        TemperaturePipe,
        DeviceHoursPipe,
        LatencyPipe_1,
    ],
})
export class DetailComponent implements OnInit, AfterViewInit, OnDestroy {
    readonly classic = inject(InterfaceService).classic;
    private readonly changes = inject(ChangeDetectorRef);
    riskError = false;
    testsError = false;
    errorLogError = false;
    benchmarkError = false;

    retryReports(): void {
        if (this.riskError) this._loadReplacementRisk(this.device.device_id);
        if (this.testsError) this._loadSelfTests(this.device.device_id);
        if (this.errorLogError) this._loadErrorLog(this.device.device_id);
        if (this.benchmarkError) this._loadPerformanceData(this.device.device_id, this.perfDurationKey);
    }
    readonly register = inject(RegisterState);
    section = 'Evidence';
    evidence: ReturnType<typeof readingChange>[] = [];
    longReadings = false;
    reasons: { reason: string; attributes: string[] }[] = [];
    samples: { date: string; value: number }[] = [];
    temperatures: { date: string; value: number }[] = [];
    private readonly deviceChanged = new Subject<void>();
    // Also fires when the same drive reloads, so it must not cancel dialogs or actions.
    private readonly detailsLoaded = new Subject<void>();
    private detailsReload = Subscription.EMPTY;
    private readonly _detailService = inject(DetailService);
    dialog = inject(MatDialog);
    private readonly _configService = inject(ScrutinyConfigService);
    private readonly _overrideService = inject(AttributeOverrideService);
    private readonly _location = inject(Location);
    private readonly _mediaWatcherService = inject(TreoMediaWatcherService);
    locale = inject(LOCALE_ID);

    /**
     * Constructor
     *
     * @param {DetailService} _detailService
     * @param {MatDialog} dialog
     * @param {ScrutinyConfigService} _configService
     * @param {string} locale
     */
    isMobile: boolean = false;

    constructor() {
        // Set the private defaults
        this._unsubscribeAll = new Subject();

        // Set the defaults
        this.smartAttributeDataSource = new MatTableDataSource();
        // this.recentTransactionsTableColumns = ['status', 'id', 'name', 'value', 'worst', 'thresh'];
        this.smartAttributeTableColumns = ['status', 'id', 'name', 'value', 'worst', 'thresh', 'ideal', 'failure', 'history'];

        this.systemPrefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
    }

    config: AppConfig;

    activeOverrides: AttributeOverride[] = [];
    private readonly _overrideMap: Map<string, AttributeOverride> = new Map();
    onlyCritical = true;
    // data: any;
    expandedAttribute: SmartAttributeModel | null;

    // User preference for attribute value display: "scrutiny" (default), "raw", or "normalized"
    displayMode: 'scrutiny' | 'raw' | 'normalized' = 'scrutiny';

    metadata: { [p: string]: AttributeMetadataModel } | { [p: number]: AttributeMetadataModel };
    device: DeviceModel;
    // tslint:disable-next-line:variable-name
    smart_results: SmartModel[];

    commonSparklineOptions: Partial<ApexOptions>;
    smartAttributeDataSource: MatTableDataSource<SmartAttributeModel>;
    smartAttributeTableColumns: string[];

    @ViewChild('smartAttributeTable', { read: MatSort })
    set smartAttributeTableMatSort(value: MatSort) {
        this.smartAttributeDataSource.sort = value;
    }

    // Replacement risk
    replacementRisk: ReplacementRiskModel | null = null;

    // Filesystems backed by this drive, with the collector status for its host.
    // The status is what separates "the filesystem collector never ran" from
    // "this drive holds no mounted filesystem", which look identical otherwise.
    filesystems: FilesystemCapacityModel[] = [];
    filesystemStatus: FilesystemHostStatusModel | null = null;
    filesystemCollectorReporting = false;
    notReporting = false;

    selfTests: DeviceSelfTestModel[] = [];
    selfTestsLoading = false;
    selfTestsLoaded = false;

    errorLog: DeviceErrorLogModel | null = null;
    errorLogLoading = false;

    // Performance benchmarks
    performanceHistory: PerformanceModel[] = [];
    performanceBaseline: PerformanceBaselineModel | null = null;
    hasPerformanceData = false;
    performanceEverLoaded = false;
    perfDurationKey = 'week';
    performanceLoading = false;
    hasThroughputData = false;
    hasIopsData = false;
    hasLatencyData = false;
    hasEnoughSamplesForCharts = false;
    throughputChartOptions: Partial<ApexOptions>;
    iopsChartOptions: Partial<ApexOptions>;
    latencyChartOptions: Partial<ApexOptions>;

    // Private
    private readonly _unsubscribeAll: Subject<void>;
    private readonly systemPrefersDark: boolean;

    readonly humanizeDuration = humanizeDuration;

    /**
     * Status shown in the header badge: 'passed', 'failed' or 'unknown'. It applies the status
     * threshold and forced failure overrides, so the badge colors match the dashboard.
     */
    get displayedStatus(): string {
        return DeviceStatusPipe.deviceStatusForModelWithThreshold(this.device, !!this.smart_results?.length, this.config?.metrics?.status_threshold);
    }
    // -----------------------------------------------------------------------------------------------------
    // @ Lifecycle hooks
    // -----------------------------------------------------------------------------------------------------

    /**
     * On init
     */
    ngOnInit(): void {
        // Detect mobile breakpoint
        this._mediaWatcherService.onMediaChange$.pipe(takeUntil(this._unsubscribeAll)).subscribe(({ matchingAliases }) => {
            this.isMobile = matchingAliases.includes('lt-md');
            this.changes.markForCheck();
        });

        // Subscribe to config changes
        this._configService.config$.pipe(takeUntil(this._unsubscribeAll)).subscribe((config: AppConfig) => {
            this.config = config;
            if (!this.classic && this.smart_results?.length) this.prepareEvidence();
            this.changes.markForCheck();
        });

        // Load attribute overrides
        this._overrideService
            .getOverrides()
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe((overrides) => {
                this.activeOverrides = overrides;
                this._buildOverrideMap();
            });

        // Get the data
        this._detailService.data$.pipe(takeUntil(this._unsubscribeAll)).subscribe((respWrapper) => {
            if (!respWrapper?.data?.device) return;
            this.detailsLoaded.next();
            this.changes.markForCheck();
            this.testsError = false;
            this.errorLogError = false;
            this.reloadFailed = false;
            if (this.device?.device_id !== respWrapper.data.device.device_id) {
                this.deviceChanged.next();
                this.actionFailed = false;
                this.section = 'Evidence';
                this.expandedAttribute = null;
                this.selfTests = [];
                this.errorLog = null;
                this.replacementRisk = null;
                this.performanceHistory = [];
                this.performanceEverLoaded = false;
                this.hasPerformanceData = false;
                this.hasEnoughSamplesForCharts = false;
            }
            this.device = respWrapper.data.device;
            if (!this.classic && this.position >= 0) this.register.focusId = this.device.device_id;
            // Which overrides apply depends on the device, so rebuild once it is known.
            this._buildOverrideMap();
            this.smart_results = respWrapper.data.smart_results ?? [];
            this.filesystems = respWrapper.data.filesystems ?? [];
            this.filesystemStatus = respWrapper.data.filesystem_status ?? null;
            this.filesystemCollectorReporting = respWrapper.data.filesystem_collector_reporting ?? false;
            this.notReporting = respWrapper.data.stale ?? false;
            this.metadata = respWrapper.metadata ?? {};

            // Initialize display mode from device preference (default to 'scrutiny')
            this.displayMode = (this.device.smart_display_mode as 'scrutiny' | 'raw' | 'normalized') || 'scrutiny';

            // Store the table data
            this.smartAttributeDataSource.data = this._generateSmartAttributeTableDataSource(this.smart_results);

            if (!this.classic) this.prepareEvidence();

            // Prepare the chart data
            this._prepareChartData();

            // Load performance data (lazy, non-blocking)
            this._loadPerformanceData(this.device.device_id, this.perfDurationKey);

            // Load replacement risk (lazy, non-blocking)
            this._loadReplacementRisk(this.device.device_id);

            if (this.hasSelfTestSupport()) {
                this._loadSelfTests(this.device.device_id);
            } else {
                this.selfTests = [];
                this.selfTestsLoaded = true;
                this.selfTestsLoading = false;
            }

            if (this.hasErrorLogSupport()) this._loadErrorLog(this.device.device_id);
        });
    }

    /**
     * After view init
     */
    ngAfterViewInit(): void {
        this.smartAttributeDataSource.sortingDataAccessor = (data, sortHeaderId) => {
            switch (sortHeaderId) {
                case 'id':
                    return data.attribute_id;
                case 'name':
                    return this.getAttributeName(data);
                case 'failure':
                    return data.failure_rate ?? 0;
                case 'worst':
                    return this.getAttributeWorst(data) || 0;
                case 'thresh':
                    return this.getAttributeThreshold(data) || 0;
                case 'ideal':
                    return this.getAttributeIdeal(data);
                default:
                    return data[sortHeaderId];
            }
        };
    }

    /**
     * On destroy
     */
    ngOnDestroy(): void {
        this.deviceChanged.complete();
        this.detailsLoaded.complete();
        // Unsubscribe from all subscriptions
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Private methods
    // -----------------------------------------------------------------------------------------------------

    get position(): number {
        return this.register.order.indexOf(this.device?.device_id);
    }

    /** Left and right open the previous and next drive, except where the arrows already do something. The key filter skips every modifier. */
    @HostListener('document:keydown.arrowleft', ['$event', '-1'])
    @HostListener('document:keydown.arrowright', ['$event', '1'])
    onArrow(event: KeyboardEvent, step: number): void {
        if (this.classic || this.position < 0 || event.repeat || event.defaultPrevented || this.dialog.openDialogs.length) return;
        if ((event.target as Element).closest?.('input, textarea, select, [contenteditable], mat-button-toggle-group, [tabindex="0"], .cdk-overlay-container')) return;
        const id = this.register.order[this.position + step];
        if (id) this.router.navigate(['/device', id]);
    }

    get statusSource(): string {
        if (this.device?.has_forced_failure) return 'Forced failure override';
        const mask = this.device.device_status & (this.config?.metrics?.status_threshold || 3);
        return ['', 'SMART failed', 'Scrutiny failed', 'SMART and Scrutiny both failed'][mask];
    }

    get secondarySections(): string[] {
        const sections = ['Benchmarks', 'Filesystems', 'Identity', 'Risk'];
        if (!this.isEmmc()) sections.unshift('Temperature');
        if (this.hasErrorLogSupport()) sections.unshift('Error log');
        return sections;
    }
    get hasFailureReason(): boolean {
        return this.evidence.some((row) => !!row.attr.status_reason && this.getAttributeStatusName(row.attr.status) === 'failed');
    }

    get headline(): string {
        const first = this.evidence[0];
        if (!this.smart_results.length) return this.displayedStatus === 'failed' ? 'Last known failure' : 'No SMART readings';
        if (first && this.getAttributeStatusName(first.attr.status) === 'failed') {
            if (this.isAta() && String(first.attr.attribute_id) === '5' && /reallocated sectors/i.test(this.getAttributeName(first.attr)) && first.change > 0) {
                return first.change + ' more sectors reallocated';
            }
            return this.getAttributeName(first.attr);
        }
        if (this.displayedStatus === 'failed') return 'Drive check failed';
        if (first && this.getAttributeStatusName(first.attr.status) === 'warn') return 'Attribute warning';
        return 'Enabled checks passed';
    }

    private prepareEvidence(): void {
        const latest = this.smart_results[0];
        const attrs = latest?.attrs ?? {};
        const rank = (key: string) => {
            const status = this.getAttributeStatusName(attrs[key].status);
            if (status === 'failed') return 0;
            if (status === 'warn') return 1;
            return this.getAttributeCritical(attrs[key]) ? 2 : 3;
        };
        const keys = Object.keys(attrs).sort((a, b) => rank(a) - rank(b));
        this.evidence = keys.filter((key, index) => index < 3 || rank(key) < 2).map((key) => readingChange(this.smart_results, key, this.isAta()));
        this.longReadings =
            this.isEmmc() || this.evidence.some(({ before, latest, change }) => [before, latest, change].some((value) => value != null && String(value).length > 7));
        const groups = new Map<string, string[]>();
        for (const { attr } of this.evidence) {
            const reason = attr.status_reason?.trim();
            if (!attr.status || !reason) continue;
            const names = groups.get(reason) ?? [];
            names.push(this.getAttributeName(attr));
            groups.set(reason, names);
        }
        this.reasons = Array.from(groups, ([reason, attributes]) => ({ reason, attributes }));
        this.temperatures = this.smart_results.map((s) => ({
            date: s.date,
            value: this.config?.temperature_unit === 'fahrenheit' && Number.isFinite(s.temp) ? TemperaturePipe.celsiusToFahrenheit(s.temp) : s.temp,
        }));
        this.samples = this.smart_results.map((s) => {
            const attr = s.attrs?.[keys[0]];
            return { date: s.date, value: this.isAta() ? attr?.raw_value : attr?.value };
        });
    }

    showAll(): void {
        if (this.onlyCritical) this.toggleOnlyCritical();
        this.section = 'SMART';
    }

    getAttributeStatusName(attributeStatus: number): string {
        // tslint:disable:no-bitwise

        if (attributeStatus === AttributeStatusPassed) {
            return 'passed';
        } else if ((attributeStatus & AttributeStatusFailedScrutiny) !== 0 || (attributeStatus & AttributeStatusFailedSmart) !== 0) {
            return 'failed';
        } else if ((attributeStatus & AttributeStatusWarningScrutiny) !== 0) {
            return 'warn';
        }
        return '';
        // tslint:enable:no-bitwise
    }

    getAttributeScrutinyStatusName(attributeStatus: number): string {
        // tslint:disable:no-bitwise
        if ((attributeStatus & AttributeStatusFailedScrutiny) !== 0) {
            return 'failed';
        } else if ((attributeStatus & AttributeStatusWarningScrutiny) !== 0) {
            return 'warn';
        } else {
            return 'passed';
        }
        // tslint:enable:no-bitwise
    }

    getAttributeSmartStatusName(attributeStatus: number): string {
        // tslint:disable:no-bitwise
        if ((attributeStatus & AttributeStatusFailedSmart) !== 0) {
            return 'failed';
        } else {
            return 'passed';
        }
        // tslint:enable:no-bitwise
    }

    // Override the ID-based label and its annotations only for a different reported ATA name.
    private ataNameOverride(attribute: SmartAttributeModel): string {
        if (!this.isAta() || !/^\d+$/.test(String(attribute.attribute_id))) {
            return '';
        }
        const name = attribute.name?.trim();
        if (!name || /^unknown(?:[ _-]+attr(?:ibute)?)?$/i.test(name) || /^unknown_(ssd|hdd)_attribute$/i.test(name)) {
            return '';
        }
        const label = this.metadata[attribute.attribute_id]?.display_name;
        return label && canonicalAtaName(name) === canonicalAtaName(label) ? '' : name.replace(/_/g, ' ');
    }

    getAttributeName(attribute: SmartAttributeModel): string {
        return (
            this.ataNameOverride(attribute) ||
            this.metadata[attribute.attribute_id]?.display_name ||
            attribute.name ||
            (this.classic ? 'Unknown Attribute Name' : 'Attribute ' + attribute.attribute_id)
        );
    }

    getAttributeDescription(attributeData: SmartAttributeModel): string {
        if (this.ataNameOverride(attributeData)) {
            return '';
        }
        const attributeMetadata = this.metadata[attributeData.attribute_id];
        if (!attributeMetadata) {
            return 'Unknown';
        } else {
            return attributeMetadata.description;
        }
    }

    getAttributeFailureRate(attribute: SmartAttributeModel): number | undefined {
        return this.ataNameOverride(attribute) ? undefined : attribute.failure_rate;
    }

    getRawDisplayValue(attribute: SmartAttributeModel): string | number {
        if (this.isAta() && attribute.raw_string?.trim()) {
            return attribute.raw_string;
        }
        return attribute.raw_value ?? attribute.value;
    }

    readingText(attribute: SmartAttributeModel, value: number | null): string | number | null {
        return this.isEmmc() ? emmcReading(attribute.attribute_id, value) : value;
    }

    changeText({ change }: ReturnType<typeof readingChange>): string {
        if (change == null) return '–';
        if (this.isEmmc()) return change ? 'Changed' : 'None';
        return (change > 0 ? '+' : '') + change;
    }

    // Keep smartctl's formatted text out of the numeric history and transformation paths.
    getDisplayValue(attribute: SmartAttributeModel): string | number {
        if (this.isEmmc()) return this.readingText(attribute, attribute.value);
        return this.isAta() && this.displayMode === 'raw' ? this.getRawDisplayValue(attribute) : this.getAttributeValue(attribute);
    }

    getAttributeValue(attributeData: SmartAttributeModel): number {
        // For non-ATA devices, always return value (no raw/normalized distinction)
        if (!this.isAta()) {
            return attributeData.value;
        }

        const attributeMetadata = this.metadata[attributeData.attribute_id];

        // EXCEPTION: Transformed attributes (like temperature) always use transformed value
        // because raw value is packed bytes that aren't human-readable.
        // The conversion is chosen by ID, so it does not apply when the drive reports a different counter there.
        const isTransformed = attributeMetadata?.display_type === 'transformed';
        const isOtherCounter = isTransformed && !!this.ataNameOverride(attributeData);
        // Samples stored before the conversion existed carry 0 with a nonzero raw value.
        const isConverted = attributeData.transformed_value || (attributeData.transformed_value === 0 && attributeData.raw_value === 0);
        if (isTransformed && !isOtherCounter && isConverted) {
            return attributeData.transformed_value;
        }

        // Apply display mode preference
        switch (this.displayMode) {
            case 'raw':
                // Device statistics (devstat_*) don't have raw_value, use value instead
                return attributeData.raw_value ?? attributeData.value;
            case 'normalized':
                return attributeData.value;
            case 'scrutiny':
            default:
                // Current behavior - use metadata display_type
                if (attributeMetadata?.display_type === 'raw' || isOtherCounter) {
                    return attributeData.raw_value ?? attributeData.value;
                }
                return attributeData.value;
        }
    }

    getAttributeValueType(attributeData: SmartAttributeModel): string {
        if (this.ataNameOverride(attributeData)) {
            return '';
        }
        if (this.isAta()) {
            const attributeMetadata = this.metadata[attributeData.attribute_id];
            if (!attributeMetadata) {
                return '';
            }
            const isTemperature = String(attributeData.attribute_id) === '194';
            if (isTemperature && this.displayMode === 'raw' && (attributeData.raw_string?.trim() || attributeData.raw_value != null)) {
                return 'raw';
            }
            return attributeMetadata.display_type;
        } else {
            return '';
        }
    }

    getAttributeIdeal(attributeData: SmartAttributeModel): string {
        if (this.ataNameOverride(attributeData)) {
            return '';
        }
        if (this.isAta()) {
            return this.metadata[attributeData.attribute_id]?.display_type === 'raw' ? this.metadata[attributeData.attribute_id]?.ideal : '';
        } else {
            return this.metadata[attributeData.attribute_id]?.ideal;
        }
    }

    getAttributeWorst(attributeData: SmartAttributeModel): number | string {
        const attributeMetadata = this.metadata[attributeData.attribute_id];
        if (!attributeMetadata) {
            return attributeData.worst;
        } else {
            return attributeMetadata?.display_type === 'normalized' ? attributeData.worst : '';
        }
    }

    getAttributeThreshold(attributeData: SmartAttributeModel): number | string {
        if (this.isAta()) {
            const attributeMetadata = this.metadata[attributeData.attribute_id];
            if (!attributeMetadata || attributeMetadata.display_type === 'normalized') {
                return attributeData.thresh;
            } else {
                return '';
            }
        } else {
            return attributeData.thresh === -1 ? '' : this.readingText(attributeData, attributeData.thresh);
        }
    }

    getAttributeCritical(attributeData: SmartAttributeModel): boolean {
        if (this.ataNameOverride(attributeData)) {
            return false;
        }
        return this.metadata[attributeData.attribute_id]?.critical;
    }

    getHiddenAttributes(): number {
        if (!this.smart_results || this.smart_results.length === 0) {
            return 0;
        }

        let attributesLength = 0;
        const attributes = this.smart_results[0]?.attrs;
        if (attributes) {
            attributesLength = Object.keys(attributes).length;
        }

        return attributesLength - this.smartAttributeDataSource.data.length;
    }

    getSSDWearoutValue(): number | null {
        if (!this.smart_results || this.smart_results.length === 0) {
            return null;
        }

        const attrs = this.smart_results[0]?.attrs;
        if (!attrs) {
            return null;
        }

        // Check in order of preference: 177 (Samsung/Crucial), 233 (Intel), 231 (Life Left), 232 (Endurance)
        const wearoutAttr = attrs['177'] || attrs['233'] || attrs['231'] || attrs['232'];
        if (wearoutAttr) {
            return wearoutAttr.value; // Normalized value (0-100)
        }

        return null;
    }

    getSSDPercentageUsed(): number | null {
        if (!this.smart_results || this.smart_results.length === 0) {
            return null;
        }

        const attrs = this.smart_results[0]?.attrs;
        if (!attrs) {
            return null;
        }

        // Check for percentage_used (NVMe, and SAS SSD endurance_used) or devstat_7_8 (ATA)
        const percentageUsedAttr = attrs['percentage_used'] || attrs['devstat_7_8'];
        if (percentageUsedAttr) {
            // For percentage_used, use value; for devstat_7_8, use raw_value if available, otherwise value
            return percentageUsedAttr.raw_value !== undefined ? percentageUsedAttr.raw_value : percentageUsedAttr.value;
        }

        return null;
    }

    updateMaxTBW(): void {
        const currentValue = this.device?.max_tbw != null ? String(this.device.max_tbw) : '';
        const input = window.prompt('Enter rated TBW for this drive', currentValue);
        if (input == null) {
            return;
        }

        const parsed = Number(input.trim());
        if (!Number.isFinite(parsed) || parsed <= 0) {
            return;
        }

        this._detailService
            .setMaxTBW(this.device.device_id, parsed)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe(() => {
                this.device.max_tbw = parsed;
            });
    }

    isAta(): boolean {
        return this.device?.device_protocol === 'ATA';
    }

    // True only when the matched consumer drive profile carries observed-threshold
    // buckets, which is what replaces the Backblaze-derived failure rates. Most profiles
    // override counter severities alone and leave the failure rates untouched, so matching
    // a profile is not on its own a reason to credit that profile's source.
    //
    // The source check is a guard, not a live case: addConsumerDriveProfile rejects a blank
    // source when the catalog loads, so a profile reaching here always has one. It stays
    // because dropping the sentence is the safe failure if that ever changes.
    get profileSuppliedFailureRateThresholds(): boolean {
        const risk = this.replacementRisk;
        return risk?.consumer_drive_profile_applied === true && risk?.consumer_drive_profile_observed_thresholds === true && !!risk?.consumer_drive_profile_source;
    }

    isScsi(): boolean {
        return this.device?.device_protocol === 'SCSI';
    }

    /**
     * SMART self-test history is recorded for both ATA and SCSI/SAS devices
     * (smartctl's numbered scsi_self_test_N log entries are normalized into
     * the same self-test rows as the ATA self-test log).
     */
    hasSelfTestSupport(): boolean {
        return this.isAta() || this.isScsi();
    }

    /** Power-on hours since the last completed short or long self-test, or null when unknown. */
    get selfTestAge(): number | null {
        return selfTestAgeHours(this.selfTests, this.smart_results?.[0]?.power_on_hours, this.isScsi());
    }

    get selfTestOverdue(): boolean {
        const limitDays = this.config?.metrics?.self_test_max_age_days ?? 0;
        return limitDays > 0 && this.selfTestAge !== null && this.selfTestAge > limitDays * 24;
    }

    /** SCSI drives keep error counters, which are in the attribute table, but no error log. */
    hasErrorLogSupport(): boolean {
        return this.isAta() || this.isNvme();
    }

    /** True for a week after the count rose, so a rise outlives the next upload. */
    get errorLogRoseRecently(): boolean {
        const rise = this.errorLog?.last_increase_at;
        return !!rise && Date.now() / 1000 - rise < 7 * 24 * 60 * 60;
    }

    filesystemUsageClass = filesystemUsageClass;
    getReleaseUrl = getReleaseUrl;

    /**
     * Explains an empty filesystem list.
     *
     * Several different facts produce no rows and a user has to be able to tell
     * them apart: the collector may be reporting under a host id this drive's
     * host does not share, it may not be able to read the host's sysfs, it may
     * be older than the backing-device field, or the drive may genuinely hold
     * no mounted filesystem. Showing "0 bytes free" for any of them would be a
     * claim the collector never made.
     *
     * The panel is not rendered at all when the collector has reported nowhere,
     * so a deployment that never enabled it gains no empty card. That is the one
     * case with no message, because there is nothing drive-specific to say.
     */
    filesystemEmptyMessage(): string {
        if (this.filesystemStatus?.status === 'unavailable') {
            return this.filesystemStatus.reason || "The collector could not inspect this host's mounts.";
        }
        if (!this.filesystemStatus) {
            // The collector reports somewhere, just not under this host id.
            // Naming the mismatch is the whole point of this branch: without
            // it the page would say nothing in the one case it can diagnose.
            return (
                "The filesystem collector is reporting for other hosts but not for this drive's host id" +
                (this.device?.host_id ? ` ("${this.device.host_id}")` : '') +
                '. Give the filesystem collector and the SMART collector the same COLLECTOR_HOST_ID.'
            );
        }
        return (
            'No mounted filesystem is attributed to this drive. Attribution needs a filesystem collector new enough to report backing devices, ' +
            'running on a Linux host where it can read sysfs, and configured with the same host id as the SMART collector. ' +
            'Otherwise this drive may hold no mounted filesystem.'
        );
    }

    /**
     * The other drives a filesystem also sits on. A filesystem spanning several
     * drives has free space that belongs to the set, not to this drive, so the
     * panel names the others rather than implying the space is local.
     */
    filesystemSharedWith(filesystem: FilesystemCapacityModel): string[] {
        return (filesystem.backing_devices ?? []).filter((deviceName) => deviceName !== this.device?.device_name);
    }

    // An eMMC chip reports wear only: no temperature, power-on hours or power cycles.
    isEmmc(): boolean {
        return this.device?.device_protocol === 'eMMC';
    }

    isNvme(): boolean {
        return this.device?.device_protocol === 'NVMe';
    }

    /**
     * Check if collector version is older than server version
     */
    isCollectorOutdated(): boolean {
        const collectorVersion = this.device?.collector_version;
        const serverVersion = this.config?.server_version;

        if (!collectorVersion || !serverVersion) {
            return false;
        }

        // Simple semver comparison - works when format is consistent (x.y.z)
        return collectorVersion < serverVersion;
    }

    /**
     * Set the SMART attribute display mode and persist to backend
     * @param mode Display mode: "scrutiny", "raw", or "normalized"
     */
    setDisplayMode(mode: 'scrutiny' | 'raw' | 'normalized'): void {
        this.displayMode = mode;

        // Clear cached chart data to force regeneration with new display mode values
        if (this.smart_results?.length > 0) {
            const attrs = this.smart_results[0]?.attrs;
            if (attrs) {
                for (const attrId in attrs) {
                    delete attrs[attrId].chartData;
                }
            }
        }

        // Regenerate table data with new display mode
        this.smartAttributeDataSource.data = this._generateSmartAttributeTableDataSource(this.smart_results);

        // Persist preference to backend
        this._detailService.setSmartDisplayMode(this.device.device_id, mode).subscribe();
    }

    private _generateSmartAttributeTableDataSource(smartResults: SmartModel[]): SmartAttributeModel[] {
        const smartAttributeDataSource: SmartAttributeModel[] = [];

        if (smartResults.length === 0) {
            return smartAttributeDataSource;
        }
        const latestSmartResult = smartResults[0];
        const attributes: { [p: string]: SmartAttributeModel } = latestSmartResult.attrs;
        this._setSmartAttributeTableColumns();

        for (const attrId in attributes) {
            const attr = attributes[attrId];

            // chart history data
            if (!attr.chartData) {
                attributes[attrId].chartData = [
                    {
                        name: 'chart-line-sparkline',
                        // attrHistory needs to be reversed, so the newest data is on the right
                        // fixes #339
                        data: this._buildAttributeChartHistory(attrId, smartResults).reverse(),
                    },
                ];
            }
            // determine when to include the attributes in table.

            if (!this.onlyCritical || (this.onlyCritical && this.metadata[attr.attribute_id]?.critical) || attr.value < attr.thresh) {
                smartAttributeDataSource.push(attr);
            }
        }
        return smartAttributeDataSource;
    }

    // Selects which SMART attribute table columns to show based on device protocol and display mode.
    private _setSmartAttributeTableColumns(): void {
        if (this.isScsi() || this.isEmmc()) {
            this.smartAttributeTableColumns = ['status', 'name', 'value', 'thresh', 'history', 'actions'];
        } else if (this.isNvme()) {
            this.smartAttributeTableColumns = ['status', 'name', 'value', 'thresh', 'ideal', 'history', 'actions'];
        } else if (this.displayMode === 'raw') {
            // ATA: 'worst' column is omitted in raw mode (worst is meaningless for raw values)
            this.smartAttributeTableColumns = ['status', 'id', 'name', 'value', 'thresh', 'ideal', 'failure', 'history', 'actions'];
        } else {
            this.smartAttributeTableColumns = ['status', 'id', 'name', 'value', 'worst', 'thresh', 'ideal', 'failure', 'history', 'actions'];
        }
    }

    // Builds the sparkline datapoints for a single attribute across all results.
    // History is sparse: a sample only carries the attributes the drive reported that time, so samples without this attribute are skipped.
    private _buildAttributeChartHistory(attrId: string, smartResults: SmartModel[]): any[] {
        const attrHistory = [];
        for (const smartResult of smartResults) {
            const attr = smartResult.attrs?.[attrId];
            if (!attr) {
                continue;
            }
            const chartDatapoint = {
                x: formatDate(smartResult.date, angularLongDateTime(this.config.time_format), this.locale),
                y: this.getAttributeValue(attr),
            };
            const attributeStatusName = this.getAttributeStatusName(attr.status);
            if (attributeStatusName === 'failed') {
                chartDatapoint['strokeColor'] = '#F05252';
                chartDatapoint['fillColor'] = '#F05252';
            } else if (attributeStatusName === 'warn') {
                chartDatapoint['strokeColor'] = '#C27803';
                chartDatapoint['fillColor'] = '#C27803';
            }
            attrHistory.push(chartDatapoint);
        }
        return attrHistory;
    }

    /**
     * Prepare the chart data from the data
     *
     * @private
     */
    private _prepareChartData(): void {
        // Account balance
        this.commonSparklineOptions = {
            chart: {
                type: 'bar',
                width: 100,
                height: 25,
                sparkline: {
                    enabled: true,
                },
                animations: {
                    enabled: false,
                },
            },
            tooltip: {
                enabled: false,
            },
            stroke: {
                width: 2,
                colors: ['#667EEA'],
            },
        };
    }

    private determineTheme(config: AppConfig): string {
        if (config.theme === 'system') {
            return this.systemPrefersDark ? 'dark' : 'light';
        } else {
            return config.theme;
        }
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Public methods
    // -----------------------------------------------------------------------------------------------------

    toHex(decimalNumb: number | string): string {
        // Device statistics use string-based IDs like "devstat_7_8"
        // Only convert numeric values to hex
        const num = Number(decimalNumb);
        if (isNaN(num)) {
            return '';
        }
        return '0x' + num.toString(16).padStart(2, '0').toUpperCase();
    }

    formatAttributeId(attributeId: number | string): string {
        // For string-based IDs (device statistics), just return the ID
        if (typeof attributeId === 'string' && isNaN(Number(attributeId))) {
            return attributeId;
        }
        // For numeric IDs, show both decimal and hex
        const hex = this.toHex(attributeId);
        return hex ? `${attributeId} (${hex})` : `${attributeId}`;
    }

    toggleOnlyCritical(): void {
        this.onlyCritical = !this.onlyCritical;
        this.smartAttributeDataSource.data = this._generateSmartAttributeTableDataSource(this.smart_results);
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Attribute override methods
    // -----------------------------------------------------------------------------------------------------

    getOverrideForAttribute(attrId: string | number): AttributeOverride | null {
        const protocol = this.device?.device_protocol;
        const attrIdStr = String(attrId);
        return this._overrideMap.get(`${protocol}:${attrIdStr}`) || null;
    }

    // Mirrors the backend's overrides.FindOverride: an override scoped by device_id applies
    // only to that device and beats a legacy WWN-scoped one, which beats a global one.
    private _buildOverrideMap(): void {
        this._overrideMap.clear();
        const priorities = new Map<string, number>();
        for (const o of this.activeOverrides) {
            let priority = 0;
            if (o.device_id) {
                if (o.device_id !== this.device?.device_id) {
                    continue;
                }
                priority = 2;
            } else if (o.wwn) {
                if (o.wwn !== this.device?.wwn) {
                    continue;
                }
                priority = 1;
            }
            const key = `${o.protocol}:${o.attribute_id}`;
            if (priority > (priorities.get(key) ?? -1)) {
                priorities.set(key, priority);
                this._overrideMap.set(key, o);
            }
        }
    }

    ignoreAttribute(attr: SmartAttributeModel): void {
        const override: AttributeOverride = {
            protocol: this.device.device_protocol as OverrideProtocol,
            attribute_id: String(attr.attribute_id),
            device_id: this.device.device_id,
            action: 'ignore',
        };
        this._overrideService
            .saveOverride(override)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                next: () => this._refreshAfterOverrideChange(),
                error: (err) => console.error('Failed to save override:', err),
            });
    }

    forcePassedAttribute(attr: SmartAttributeModel): void {
        const override: AttributeOverride = {
            protocol: this.device.device_protocol as OverrideProtocol,
            attribute_id: String(attr.attribute_id),
            device_id: this.device.device_id,
            action: 'force_status',
            status: 'passed',
        };
        this._overrideService
            .saveOverride(override)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                next: () => this._refreshAfterOverrideChange(),
                error: (err) => console.error('Failed to save override:', err),
            });
    }

    acknowledgeAttribute(attr: SmartAttributeModel): void {
        // No pinned_value is sent: the server reads the device's latest SMART submission and
        // pins the same field its own evaluation compares, which differs by protocol.
        const override: AttributeOverride = {
            protocol: this.device.device_protocol as OverrideProtocol,
            attribute_id: String(attr.attribute_id),
            device_id: this.device.device_id,
            action: 'acknowledge',
        };
        this._overrideService
            .saveOverride(override)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                next: () => this._refreshAfterOverrideChange(),
                error: (err) => console.error('Failed to save override:', err),
            });
    }

    overrideDescription(override: AttributeOverride): string {
        switch (override.action) {
            case 'ignore':
                return 'Ignored';
            case 'acknowledge':
                return `Acknowledged at ${override.pinned_value}`;
            case 'force_status':
                return `Forced ${override.status}`;
            default:
                return 'Custom threshold';
        }
    }

    removeOverride(attr: SmartAttributeModel): void {
        const override = this.getOverrideForAttribute(attr.attribute_id);
        if (override?.id) {
            this._overrideService
                .deleteOverride(override.id)
                .pipe(takeUntil(this._unsubscribeAll))
                .subscribe({
                    next: () => this._refreshAfterOverrideChange(),
                    error: (err) => console.error('Failed to remove override:', err),
                });
        }
    }

    private _refreshAfterOverrideChange(): void {
        this._overrideService
            .getOverrides()
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe((overrides) => {
                this.activeOverrides = overrides;
                this._buildOverrideMap();
            });
        this._detailService.getData(this.device.device_id).pipe(takeUntil(this._unsubscribeAll)).subscribe();
    }

    readonly staleReading = staleReading;
    private readonly router = inject(Router);
    private readonly archive = inject(DashboardDeviceArchiveDialogService);
    actionFailed = false;
    reloadFailed = false;

    manage(action: 'archive' | 'delete'): void {
        const d = this.device;
        const data = { deviceId: d.device_id, title: [d.label || d.model_name, d.host_id, d.device_name].filter(Boolean).join(' / ') };
        this.actionFailed = false;
        let response: Observable<{ success: boolean }>;
        if (action === 'delete') response = this.dialog.open(DashboardDeviceDeleteDialogComponent, { data }).afterClosed();
        else if (d.archived) response = this.archive.unarchiveDevice(d.device_id);
        else response = this.dialog.open(DashboardDeviceArchiveDialogComponent, { data }).afterClosed();
        response.pipe(takeUntil(this.deviceChanged), takeUntil(this._unsubscribeAll)).subscribe({
            next: (result) => {
                if (result?.success) {
                    this.register.clearComparison();
                    this.router.navigateByUrl(this.register.returnTo);
                } else if (result) this.reportActionFailure();
            },
            error: () => this.reportActionFailure(),
        });
    }

    private reportActionFailure(): void {
        this.actionFailed = true;
        this.changes.markForCheck();
    }

    reloadDetails(): void {
        this.detailsReload.unsubscribe();
        this.detailsReload = this._detailService
            .getData(this.device.device_id)
            .pipe(takeUntil(this.deviceChanged), takeUntil(this._unsubscribeAll))
            .subscribe({
                error: () => {
                    this.reloadFailed = true;
                    this.changes.markForCheck();
                },
            });
    }

    confirmReset(): void {
        if (window.confirm('Reset the stored failure for ' + (this.device.label || this.device.device_name) + '? This does not repair the drive.')) this.resetDeviceStatus();
    }

    resetDeviceStatus(): void {
        if (!this.device) return;

        this.actionFailed = false;
        this._detailService
            .resetStatus(this.device.device_id)
            .pipe(takeUntil(this.deviceChanged), takeUntil(this._unsubscribeAll))
            .subscribe({
                next: () => this.reloadDetails(),
                error: () => this.reportActionFailure(),
            });
    }

    riskCategoryLabel(category: RiskCategory): string {
        const labels: Record<RiskCategory, string> = {
            healthy: this.classic ? 'Healthy' : 'Low',
            monitor: 'Monitor',
            plan_replacement: 'Plan Replacement',
            replace_soon: 'Replace Soon',
        };
        return labels[category] ?? category;
    }

    riskCategoryClass(category: RiskCategory): Record<string, boolean> {
        return {
            'green-200': category === 'healthy',
            'yellow-200': category === 'monitor',
            'orange-200': category === 'plan_replacement',
            'red-200': category === 'replace_soon',
        };
    }

    riskDotClass(category: RiskCategory): Record<string, boolean> {
        return {
            'bg-green': category === 'healthy',
            'bg-yellow': category === 'monitor',
            'bg-orange': category === 'plan_replacement',
            'bg-red': category === 'replace_soon',
        };
    }

    selfTestAgeTooltip(selfTest: Pick<DeviceSelfTestModel, 'lifetime_hours' | 'effective_lifetime_hours'>): string {
        const raw = `Controller lifetime: ${selfTest.lifetime_hours} hours.`;
        if (selfTest.effective_lifetime_hours == null) {
            return `${raw} Absolute power-on age is unknown because the lifetime counter may have wrapped or power-on context is unavailable.`;
        }
        return `${raw} Resolved power-on age: ${selfTest.effective_lifetime_hours} hours.`;
    }

    selfTestStatusLabel(selfTest: DeviceSelfTestModel): string {
        return selfTest.status_passed ? 'Passed' : 'Attention';
    }

    selfTestStatusClass(selfTest: DeviceSelfTestModel): Record<string, boolean> {
        return {
            'green-200': selfTest.status_passed,
            'yellow-200': !selfTest.status_passed,
        };
    }

    selfTestDotClass(selfTest: DeviceSelfTestModel): Record<string, boolean> {
        return {
            'bg-green': selfTest.status_passed,
            'bg-yellow': !selfTest.status_passed,
        };
    }

    private _loadReplacementRisk(deviceId: string): void {
        this.riskError = false;
        this._detailService
            .getReplacementRisk(deviceId)
            .pipe(takeUntil(this.detailsLoaded), takeUntil(this._unsubscribeAll))
            .subscribe({
                next: (resp) => {
                    this.changes.markForCheck();
                    this.replacementRisk = resp?.data ?? null;
                },
                error: () => {
                    this.riskError = true;
                    this.changes.markForCheck();
                    this.replacementRisk = null;
                },
            });
    }

    private _loadSelfTests(deviceId: string): void {
        this.testsError = false;
        this.selfTestsLoading = true;
        this.selfTestsLoaded = false;

        this._detailService
            .getSelfTestData(deviceId)
            .pipe(takeUntil(this.detailsLoaded), takeUntil(this._unsubscribeAll))
            .subscribe({
                next: (resp) => {
                    this.changes.markForCheck();
                    this.selfTests = resp?.data?.self_tests ?? [];
                    this.selfTestsLoading = false;
                    this.selfTestsLoaded = true;
                },
                error: () => {
                    this.testsError = true;
                    this.changes.markForCheck();
                    this.selfTests = [];
                    this.selfTestsLoading = false;
                    this.selfTestsLoaded = true;
                },
            });
    }

    private _loadErrorLog(deviceId: string): void {
        this.errorLogError = false;
        this.errorLogLoading = true;
        this._detailService
            .getErrorLog(deviceId)
            .pipe(takeUntil(this.detailsLoaded), takeUntil(this._unsubscribeAll))
            .subscribe({
                next: (resp) => {
                    this.changes.markForCheck();
                    this.errorLog = resp?.data?.error_log ?? null;
                    this.errorLogLoading = false;
                },
                error: () => {
                    this.changes.markForCheck();
                    this.errorLogError = true;
                    this.errorLog = null;
                    this.errorLogLoading = false;
                },
            });
    }

    goBack(): void {
        this._location.back();
    }

    openExportDialog(): void {
        const d = this.device;
        this.dialog.open<DriveExportDialogComponent, DriveExportData>(DriveExportDialogComponent, {
            width: '520px',
            maxWidth: '95vw',
            data: { drives: [{ id: d.device_id, title: [d.label || d.model_name, d.host_id, d.device_name].filter(Boolean).join(' / ') }] },
        });
    }

    openSettingsDialog(): void {
        if (!this.device) return;

        const globalMissedPingTimeout = this.config?.metrics?.missed_ping_timeout_minutes || 15;

        const deviceId = this.device.device_id;
        const dialogRef = this.dialog.open(DetailSettingsComponent, {
            width: '600px',
            data: {
                deviceId,
                curMuted: this.device.muted,
                curLabel: this.device.label,
                curMissedPingTimeoutOverride: this.device.missed_ping_timeout_override || 0,
                globalMissedPingTimeout: globalMissedPingTimeout,
            },
        });

        const settings = dialogRef.componentInstance;
        dialogRef
            .afterClosed()
            .pipe(takeUntil(this.deviceChanged), takeUntil(this._unsubscribeAll))
            .subscribe(() => {
                if (settings.changed) this.reloadDetails();
            });
    }

    /**
     * Track by function for ngFor loops
     *
     * @param index
     * @param _item
     */
    trackByFn(index: number, _item: any): any {
        return index;
        // return item.id || index;
    }

    /**
     * Convert raw attribute value to TB based on the attribute name from smartctl.
     * Different vendors use different units for attributes 241/242/246/249:
     * - Intel/Crucial/Micron SSDs: 32MiB units (name contains "32MiB")
     * - Some SSDs: GiB units (name contains "GiB" or "1GiB")
     * - Crucial/Micron: Host Sector Writes (attribute 246)
     * - Budget SSDs (e.g., Patriot): Use 32 MiB units despite "Total_LBAs" name
     * - Default: LBA units (multiply by logical block size)
     */
    private convertToTB(rawValue: number, attrName: string | undefined): number {
        const TB = 1024 * 1024 * 1024 * 1024;
        const ONE_GB = 1024 * 1024 * 1024;
        const blockSize = this.smart_results[0]?.logical_block_size || 512;

        if (!attrName) {
            // No name available, assume LBA units
            return (rawValue * blockSize) / TB;
        }

        if (attrName.includes('32MiB')) {
            // Intel, Crucial/Micron, InnoDisk SSDs use 32 MiB per unit
            return (rawValue * 32 * 1024 * 1024) / TB;
        } else if (attrName.includes('GiB') || attrName.includes('1GiB')) {
            // Some SSDs report in GiB units (including attribute 249)
            return rawValue / 1024;
        } else if (attrName.includes('Sector') || attrName.includes('Host_Writes') || attrName.includes('Host_Reads')) {
            // Host Sector Writes/Reads (attribute 246) - sectors = LBAs
            return (rawValue * blockSize) / TB;
        }

        // HEURISTIC: Detect budget SSDs (e.g., Patriot Burst Elite with Silicon Motion controller)
        // that use 32 MiB units despite generic "Total_LBAs" attribute name.
        // If raw value * blockSize < 1 GB, the value is too small to be actual LBAs.
        // Verified by cross-referencing with ATA Device Statistics (devstat_1_24).
        const bytesIfLBA = rawValue * blockSize;
        if (bytesIfLBA < ONE_GB && rawValue > 0) {
            return (rawValue * 32 * 1024 * 1024) / TB;
        }

        // Default: assume LBA units, multiply by logical block size
        return (rawValue * blockSize) / TB;
    }

    /**
     * Calculate TBs written from LBAs (ATA) or data units (NVMe)
     * Uses attribute name from smartctl to determine correct unit conversion
     * Checks multiple ATA attributes in order of preference:
     * - 241: Total LBAs Written (standard)
     * - 246: Total Host Sector Writes (Crucial/Micron)
     * - 249: NAND Writes in 1GiB (some vendors)
     */
    getTBsWritten(): number | null {
        if (!this.smart_results || this.smart_results.length === 0) {
            return null;
        }

        const attrs = this.smart_results[0]?.attrs;
        if (!attrs) {
            return null;
        }

        const TB = 1024 * 1024 * 1024 * 1024;
        const blockSize = this.smart_results[0]?.logical_block_size || 512;

        // PRIORITY 1: ATA Device Statistics - devstat_1_24 (Logical Sectors Written)
        // Standardized logical sector units per ACS spec, no unit guessing needed
        const devstatWritten = attrs['devstat_1_24'];
        if (devstatWritten?.value != null && devstatWritten.value > 0) {
            return (devstatWritten.value * blockSize) / TB;
        }

        // PRIORITY 2: ATA SMART attributes with name-based unit detection
        // 241 = Total LBAs Written (standard)
        const ataAttr = attrs['241'];
        if (ataAttr?.raw_value != null) {
            return this.convertToTB(ataAttr.raw_value, ataAttr.name);
        }

        // 246 = Total Host Sector Writes (Crucial/Micron)
        const hostSectorAttr = attrs['246'];
        if (hostSectorAttr?.raw_value != null) {
            return this.convertToTB(hostSectorAttr.raw_value, hostSectorAttr.name);
        }

        // 249 = NAND Writes in 1GiB (some vendors)
        const nandWriteAttr = attrs['249'];
        if (nandWriteAttr?.raw_value != null) {
            return this.convertToTB(nandWriteAttr.raw_value, nandWriteAttr.name);
        }

        // NVMe: data_units_written is in 512KB (512 * 1000 bytes) units per NVMe spec
        const nvmeAttr = attrs['data_units_written'];
        if (nvmeAttr?.value != null) {
            return (nvmeAttr.value * 512 * 1000) / (1024 * 1024 * 1024 * 1024);
        }

        // SCSI/SAS: write_gigabytes_processed is already stored in bytes
        const scsiAttr = attrs['write_gigabytes_processed'];
        if (scsiAttr?.value != null) {
            return scsiAttr.value / TB;
        }

        return null;
    }

    /**
     * Calculate TBs read from LBAs (ATA) or data units (NVMe)
     * Uses attribute name from smartctl to determine correct unit conversion
     * Checks multiple ATA attributes in order of preference:
     * - 242: Total LBAs Read (standard)
     * - 244: Total LBAs Read Expanded (upper bytes for large values)
     */
    getTBsRead(): number | null {
        if (!this.smart_results || this.smart_results.length === 0) {
            return null;
        }

        const attrs = this.smart_results[0]?.attrs;
        if (!attrs) {
            return null;
        }

        const TB = 1024 * 1024 * 1024 * 1024;
        const blockSize = this.smart_results[0]?.logical_block_size || 512;

        // PRIORITY 1: ATA Device Statistics - devstat_1_40 (Logical Sectors Read)
        // Standardized logical sector units per ACS spec, no unit guessing needed
        const devstatRead = attrs['devstat_1_40'];
        if (devstatRead?.value != null && devstatRead.value > 0) {
            return (devstatRead.value * blockSize) / TB;
        }

        // PRIORITY 2: ATA SMART attributes with name-based unit detection
        // 242 = Total LBAs Read (standard)
        const ataAttr = attrs['242'];
        if (ataAttr?.raw_value != null) {
            return this.convertToTB(ataAttr.raw_value, ataAttr.name);
        }

        // 244 = Total LBAs Read Expanded (for drives with large read counts)
        const expandedAttr = attrs['244'];
        if (expandedAttr?.raw_value != null) {
            return this.convertToTB(expandedAttr.raw_value, expandedAttr.name);
        }

        // NVMe: data_units_read is in 512KB (512 * 1000 bytes) units per NVMe spec
        const nvmeAttr = attrs['data_units_read'];
        if (nvmeAttr?.value != null) {
            return (nvmeAttr.value * 512 * 1000) / (1024 * 1024 * 1024 * 1024);
        }

        // SCSI/SAS: read_gigabytes_processed is already stored in bytes
        const scsiAttr = attrs['read_gigabytes_processed'];
        if (scsiAttr?.value != null) {
            return scsiAttr.value / TB;
        }

        return null;
    }

    openHistoryDialog(attribute: SmartAttributeModel, event: Event): void {
        event.stopPropagation(); // Prevent row expansion when clicking sparkline
        const dialogData: AttributeHistoryData = {
            attributeName: this.getAttributeName(attribute),
            chartData: attribute.chartData,
            isDark: this.determineTheme(this.config) === 'dark',
        };
        this.dialog.open(AttributeHistoryDialogComponent, {
            width: '600px',
            data: dialogData,
        });
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Performance benchmarks
    // -----------------------------------------------------------------------------------------------------

    private _loadPerformanceData(wwn: string, duration: string): void {
        this.benchmarkError = false;
        this.performanceLoading = true;
        this._detailService
            .getPerformanceData(wwn, duration)
            .pipe(takeUntil(this.detailsLoaded), takeUntil(this._unsubscribeAll))
            .subscribe({
                next: (resp: PerformanceResponseWrapper) => {
                    this.changes.markForCheck();
                    this.performanceLoading = false;
                    if (resp.success && resp.data?.history && resp.data.history.length > 0) {
                        this.performanceHistory = resp.data.history;
                        this.performanceBaseline = resp.data.baseline;
                        this.hasPerformanceData = true;
                        this.performanceEverLoaded = true;
                        this.hasThroughputData = resp.data.history.some((p) => p.seq_read_bw_bytes > 0 || p.seq_write_bw_bytes > 0);
                        this.hasIopsData = resp.data.history.some((p) => p.rand_read_iops > 0 || p.rand_write_iops > 0);
                        this.hasLatencyData = resp.data.history.some((p) => p.rand_read_lat_ns_avg > 0);
                        this.hasEnoughSamplesForCharts = resp.data.history.length >= 2;
                        this._preparePerformanceCharts();
                    } else {
                        this.hasPerformanceData = false;
                        this.performanceHistory = [];
                        this.performanceBaseline = null;
                        this.hasThroughputData = false;
                        this.hasIopsData = false;
                        this.hasLatencyData = false;
                        this.hasEnoughSamplesForCharts = false;
                    }
                },
                error: () => {
                    this.benchmarkError = true;
                    this.changes.markForCheck();
                    this.performanceLoading = false;
                    this.hasPerformanceData = false;
                },
            });
    }

    changePerformanceDuration(durationKey: string): void {
        this.perfDurationKey = durationKey;
        this._loadPerformanceData(this.device.device_id, durationKey);
    }

    getLatestPerformance(): PerformanceModel | null {
        return this.performanceHistory?.length > 0 ? this.performanceHistory[this.performanceHistory.length - 1] : null;
    }

    getBaselineDelta(
        currentValue: number,
        baselineValue: number,
        higherIsBetter: boolean
    ): {
        percent: number;
        status: 'good' | 'warn' | 'bad' | 'neutral';
    } | null {
        if (!baselineValue || baselineValue === 0 || currentValue == null) {
            return null;
        }
        const pct = ((currentValue - baselineValue) / baselineValue) * 100;
        const delta = higherIsBetter ? pct : -pct;
        let status: 'good' | 'warn' | 'bad' | 'neutral';
        if (Math.abs(delta) < 5) {
            status = 'neutral';
        } else if (delta > 0) {
            status = 'good';
        } else if (delta > -15) {
            status = 'warn';
        } else {
            status = 'bad';
        }
        return { percent: Math.round(pct * 10) / 10, status };
    }

    private _preparePerformanceCharts(): void {
        const isDark = this.determineTheme(this.config) === 'dark';
        const labelColor = isDark ? '#9ca3af' : '#6b7280';
        const gridColor = isDark ? '#374151' : '#e0e0e0';
        const siUnits = this.config?.file_size_si_units;
        const fileSizePipe = new FileSizePipe();

        const baseChart = {
            animations: { speed: 400, animateGradually: { enabled: false } },
            fontFamily: 'inherit',
            foreColor: 'inherit',
            width: '100%',
            height: '100%',
            type: 'area' as const,
            sparkline: { enabled: false },
            toolbar: { show: false },
        };

        const baseGrid = {
            borderColor: gridColor,
            strokeDashArray: 4,
            yaxis: { lines: { show: true } },
            xaxis: { lines: { show: false } },
            padding: { left: 10, right: 10 },
        };

        const baseXAxis = {
            type: 'datetime' as const,
            labels: {
                datetimeUTC: false,
                style: { fontSize: '11px', colors: labelColor },
            },
        };

        // Throughput chart (sequential read/write)
        const readBwData = this.performanceHistory.map((p) => ({
            x: new Date(p.date).getTime(),
            y: p.seq_read_bw_bytes,
        }));
        const writeBwData = this.performanceHistory.map((p) => ({
            x: new Date(p.date).getTime(),
            y: p.seq_write_bw_bytes,
        }));

        this.throughputChartOptions = {
            chart: baseChart,
            dataLabels: { enabled: false },
            colors: ['#667eea', '#e66a7a'],
            fill: { colors: ['#b2bef4', '#f4b2ba'], opacity: 0.5, type: 'gradient' },
            series: [
                { name: 'Sequential Read', data: readBwData },
                { name: 'Sequential Write', data: writeBwData },
            ],
            stroke: { curve: 'smooth', width: 2 },
            tooltip: {
                theme: 'dark',
                shared: true,
                intersect: false,
                x: { format: apexShortDateTime(this.config.time_format) },
                y: { formatter: (val) => fileSizePipe.transform(val, siUnits) + '/s' },
            },
            xaxis: baseXAxis,
            yaxis: {
                labels: {
                    formatter: (val) => fileSizePipe.transform(val, siUnits) + '/s',
                    style: { fontSize: '11px', colors: labelColor },
                },
            },
            grid: baseGrid,
            legend: { show: true, position: 'top', horizontalAlign: 'right' },
        };

        // IOPS chart (random read/write + mixed)
        const readIopsData = this.performanceHistory.map((p) => ({
            x: new Date(p.date).getTime(),
            y: p.rand_read_iops,
        }));
        const writeIopsData = this.performanceHistory.map((p) => ({
            x: new Date(p.date).getTime(),
            y: p.rand_write_iops,
        }));
        const mixedSeries = this.performanceHistory.some((p) => p.mixed_rw_iops > 0);
        const iopsSeries: any[] = [
            { name: 'Random Read', data: readIopsData },
            { name: 'Random Write', data: writeIopsData },
        ];
        const iopsColors = ['#667eea', '#e66a7a'];
        const iopsFillColors = ['#b2bef4', '#f4b2ba'];
        if (mixedSeries) {
            iopsSeries.push({
                name: 'Mixed R/W',
                data: this.performanceHistory.map((p) => ({
                    x: new Date(p.date).getTime(),
                    y: p.mixed_rw_iops,
                })),
            });
            iopsColors.push('#66c0ea');
            iopsFillColors.push('#b2dff4');
        }

        this.iopsChartOptions = {
            chart: baseChart,
            dataLabels: { enabled: false },
            colors: iopsColors,
            fill: { colors: iopsFillColors, opacity: 0.5, type: 'gradient' },
            series: iopsSeries,
            stroke: { curve: 'smooth', width: 2 },
            tooltip: {
                theme: 'dark',
                shared: true,
                intersect: false,
                x: { format: apexShortDateTime(this.config.time_format) },
                y: { formatter: (val) => (val != null ? val.toLocaleString() + ' IOPS' : '--') },
            },
            xaxis: baseXAxis,
            yaxis: {
                labels: {
                    formatter: (val) => (val >= 1000 ? (val / 1000).toFixed(1) + 'K' : String(Math.round(val))),
                    style: { fontSize: '11px', colors: labelColor },
                },
            },
            grid: baseGrid,
            legend: { show: true, position: 'top', horizontalAlign: 'right' },
        };

        // Latency chart (read avg / p95 / p99)
        const readLatAvgData = this.performanceHistory.map((p) => ({
            x: new Date(p.date).getTime(),
            y: p.rand_read_lat_ns_avg,
        }));
        const readLatP95Data = this.performanceHistory.map((p) => ({
            x: new Date(p.date).getTime(),
            y: p.rand_read_lat_ns_p95,
        }));
        const readLatP99Data = this.performanceHistory.map((p) => ({
            x: new Date(p.date).getTime(),
            y: p.rand_read_lat_ns_p99,
        }));

        this.latencyChartOptions = {
            chart: baseChart,
            dataLabels: { enabled: false },
            colors: ['#667eea', '#e6a23c', '#e66a7a'],
            fill: { colors: ['#b2bef4', '#f4dbb2', '#f4b2ba'], opacity: 0.5, type: 'gradient' },
            series: [
                { name: 'Avg Latency', data: readLatAvgData },
                { name: 'P95 Latency', data: readLatP95Data },
                { name: 'P99 Latency', data: readLatP99Data },
            ],
            stroke: { curve: 'smooth', width: 2 },
            tooltip: {
                theme: 'dark',
                shared: true,
                intersect: false,
                x: { format: apexShortDateTime(this.config.time_format) },
                y: { formatter: (val) => LatencyPipe.formatLatency(val) },
            },
            xaxis: baseXAxis,
            yaxis: {
                labels: {
                    formatter: (val) => LatencyPipe.formatLatency(val, 0),
                    style: { fontSize: '11px', colors: labelColor },
                },
            },
            grid: baseGrid,
            legend: { show: true, position: 'top', horizontalAlign: 'right' },
        };
    }
}
