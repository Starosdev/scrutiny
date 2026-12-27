import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnDestroy, OnInit, ViewEncapsulation, inject } from '@angular/core';
import { Subject, Subscription } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import { ApexOptions, ChartComponent } from 'ng-apexcharts';
import { ZFSPoolDetailService } from 'app/modules/zfs-pool-detail/zfs-pool-detail.service';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { Router } from '@angular/router';
import { ZFSPoolModel, ZFSPoolStatus, ZFSVdevModel, zfsUsableSize } from 'app/core/models/zfs-pool-model';
import { ZFSPoolMetricsHistoryModel } from 'app/core/models/zfs-pool-summary-model';
import { apexShortDateTime } from 'app/shared/time-format.utils';
import { MatIconButton, MatButton } from '@angular/material/button';
import { MatButtonToggleGroup, MatButtonToggle } from '@angular/material/button-toggle';
import { MatIcon } from '@angular/material/icon';
import { MatTooltip } from '@angular/material/tooltip';
import { TreoCardComponent } from '../../../@treo/components/card/card.component';
import { NgClass, NgTemplateOutlet, DatePipe } from '@angular/common';
import { MatDivider } from '@angular/material/divider';
import { FileSizePipe } from '../../shared/file-size.pipe';

@Component({
    selector: 'zfs-pool-detail',
    templateUrl: './zfs-pool-detail.component.html',
    styleUrls: ['./zfs-pool-detail.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.OnPush,
    imports: [
        MatIconButton,
        MatIcon,
        MatButton,
        MatButtonToggleGroup,
        MatButtonToggle,
        MatTooltip,
        TreoCardComponent,
        NgClass,
        MatDivider,
        NgTemplateOutlet,
        ChartComponent,
        DatePipe,
        FileSizePipe,
    ],
})
export class ZFSPoolDetailComponent implements OnInit, OnDestroy {
    private readonly _zfsPoolDetailService = inject(ZFSPoolDetailService);
    private readonly _configService = inject(ScrutinyConfigService);
    private readonly _changeDetectorRef = inject(ChangeDetectorRef);
    private readonly router = inject(Router);

    pool: ZFSPoolModel;
    metricsHistory: ZFSPoolMetricsHistoryModel[];
    capacityOptions: ApexOptions;
    config: AppConfig;
    durationKey = 'week';
    historyFailed = false;
    saveFailed = false;
    private _historyRequest: Subscription;

    private readonly _unsubscribeAll: Subject<void>;

    constructor() {
        this._unsubscribeAll = new Subject();
    }

    ngOnInit(): void {
        // Subscribe to config changes
        this._configService.config$.pipe(takeUntil(this._unsubscribeAll)).subscribe((config: AppConfig) => {
            this.config = config;
            this._changeDetectorRef.markForCheck();
        });

        // Get the data
        this._zfsPoolDetailService.data$.pipe(takeUntil(this._unsubscribeAll)).subscribe((data) => {
            if (data) {
                this.pool = data.data.pool;
                this.metricsHistory = data.data.metrics_history;
                this._prepareChartData();
                this._changeDetectorRef.markForCheck();
            }
        });
    }

    ngOnDestroy(): void {
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Private methods
    // -----------------------------------------------------------------------------------------------------

    private _prepareChartData(): void {
        if (!this.metricsHistory || this.metricsHistory.length === 0) {
            this.capacityOptions = null;
            return;
        }

        const capacityData = this.metricsHistory.map((m) => ({
            x: new Date(m.date),
            y: m.capacity_percent,
        }));

        this.capacityOptions = {
            chart: {
                animations: {
                    speed: 400,
                    animateGradually: {
                        enabled: false,
                    },
                },
                fontFamily: 'inherit',
                foreColor: 'inherit',
                width: '100%',
                height: '100%',
                type: 'area',
                sparkline: {
                    enabled: true,
                },
            },
            colors: ['#667eea'],
            fill: {
                colors: ['#b2bef4'],
                opacity: 0.5,
                type: 'gradient',
            },
            series: [
                {
                    name: 'Capacity',
                    data: capacityData,
                },
            ],
            stroke: {
                curve: 'smooth',
                width: 2,
            },
            tooltip: {
                theme: 'dark',
                x: {
                    format: apexShortDateTime(this.config.time_format, true),
                },
                y: {
                    formatter: (value) => `${value}%`,
                },
            },
            xaxis: {
                type: 'datetime',
                labels: {
                    datetimeUTC: false,
                },
            },
            yaxis: {
                min: 0,
                max: 100,
            },
        };
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Public methods
    // -----------------------------------------------------------------------------------------------------

    getPoolTitle(): string {
        if (this.pool?.label) {
            return this.pool.label;
        }
        return this.pool?.name || 'Unknown Pool';
    }

    usableSize = zfsUsableSize;

    getStatusColorClass(status: ZFSPoolStatus): string {
        switch (status) {
            case 'ONLINE':
                return 'text-green-600 dark:text-green-400';
            case 'DEGRADED':
                return 'text-yellow-600 dark:text-yellow-400';
            case 'FAULTED':
            case 'UNAVAIL':
            case 'OFFLINE':
            case 'REMOVED':
                return 'text-red-600 dark:text-red-400';
            default:
                return '';
        }
    }

    getPresenceLabel(): string {
        switch (this.pool?.presence) {
            case 'missing':
                return 'Missing from last inventory';
            case 'stale':
                return 'Collector stale';
            case 'unknown':
                return 'Inventory unavailable';
            default:
                return '';
        }
    }

    getPresenceColorClass(): string {
        return this.pool?.presence === 'unknown' ? 'text-yellow-600 dark:text-yellow-400' : 'text-red-600 dark:text-red-400';
    }

    getStatusDisplay(): string {
        switch (this.pool?.presence) {
            case 'missing':
                return 'MISSING';
            case 'stale':
                return 'STALE';
            case 'unknown':
                return 'UNKNOWN';
            default:
                return this.pool?.status || 'UNKNOWN';
        }
    }

    getStatusDisplayColorClass(): string {
        if (this.pool?.presence === 'missing' || this.pool?.presence === 'stale') {
            return 'text-red-600 dark:text-red-400';
        }
        if (this.pool?.presence === 'unknown') {
            return 'text-yellow-600 dark:text-yellow-400';
        }
        return this.pool ? this.getStatusColorClass(this.pool.status) : '';
    }

    getVdevIcon(type: string): string {
        switch (type) {
            case 'disk':
            case 'file':
                return 'heroicons_outline:desktop-computer';
            case 'mirror':
                return 'heroicons_outline:document-duplicate';
            case 'raidz1':
            case 'raidz2':
            case 'raidz3':
                return 'heroicons_outline:collection';
            case 'spare':
                return 'heroicons_outline:shield-check';
            case 'log':
                return 'heroicons_outline:document';
            case 'cache':
                return 'heroicons_outline:lightning-bolt';
            default:
                return 'heroicons_outline:desktop-computer';
        }
    }

    getVdevStatusClass(status: string): string {
        switch (status) {
            case 'ONLINE':
                return 'text-green-600 dark:text-green-400';
            case 'DEGRADED':
                return 'text-yellow-600 dark:text-yellow-400';
            case 'FAULTED':
            case 'UNAVAIL':
            case 'OFFLINE':
            case 'REMOVED':
                return 'text-red-600 dark:text-red-400';
            default:
                return '';
        }
    }

    hasErrors(vdev: ZFSVdevModel): boolean {
        return vdev.read_errors > 0 || vdev.write_errors > 0 || vdev.checksum_errors > 0;
    }

    changeDuration(durationKey: string): void {
        this.durationKey = durationKey;
        this.historyFailed = false;
        // a slow answer for the previous range must not replace this one
        this._historyRequest?.unsubscribe();
        this._historyRequest = this._zfsPoolDetailService
            .getData(this.pool.guid, durationKey)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                error: () => {
                    this.historyFailed = true;
                    this._changeDetectorRef.markForCheck();
                },
            });
    }

    toggleMuted(): void {
        const newMutedState = !this.pool.muted;
        this.saveFailed = false;
        this._zfsPoolDetailService.setMuted(this.pool.guid, newMutedState).subscribe({
            next: () => {
                this.pool.muted = newMutedState;
                this._changeDetectorRef.markForCheck();
            },
            error: () => {
                this.saveFailed = true;
                this._changeDetectorRef.markForCheck();
            },
        });
    }

    setAcknowledged(acknowledged: boolean): void {
        this.saveFailed = false;
        // reload through changeDuration, so that a period chosen meanwhile wins
        this._zfsPoolDetailService.setAcknowledged(this.pool.guid, acknowledged).subscribe({
            next: () => this.changeDuration(this.durationKey),
            error: () => {
                this.saveFailed = true;
                this._changeDetectorRef.markForCheck();
            },
        });
    }

    goBack(): void {
        this.router.navigate(['/zfs-pools']);
    }

    trackByFn(index: number, item: any): any {
        return item.id || index;
    }
}
