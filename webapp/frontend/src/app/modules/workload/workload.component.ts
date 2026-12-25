import { InterfaceService } from 'app/core/interface.service';
import { AfterViewInit, ChangeDetectionStrategy, ChangeDetectorRef, Component, OnDestroy, OnInit, QueryList, ViewChildren, ViewEncapsulation, inject } from '@angular/core';
import { Subject } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import { WorkloadService } from 'app/modules/workload/workload.service';
import { WorkloadInsightModel } from 'app/core/models/workload-insight-model';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { Router } from '@angular/router';
import { TreoMediaWatcherService } from '@treo/services/media-watcher';
import { MatSort, MatSortHeader } from '@angular/material/sort';
import {
    MatTableDataSource,
    MatTable,
    MatColumnDef,
    MatHeaderCellDef,
    MatHeaderCell,
    MatCellDef,
    MatCell,
    MatHeaderRowDef,
    MatHeaderRow,
    MatRowDef,
    MatRow,
} from '@angular/material/table';
import { MatButtonToggleGroup, MatButtonToggle } from '@angular/material/button-toggle';
import { MatIcon } from '@angular/material/icon';
import { NgClass, DecimalPipe, KeyValuePipe } from '@angular/common';
import { MatProgressBar } from '@angular/material/progress-bar';
import { MatTooltip } from '@angular/material/tooltip';
import { FileSizePipe } from '../../shared/file-size.pipe';

@Component({
    selector: 'workload',
    templateUrl: './workload.component.html',
    styleUrls: ['./workload.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.OnPush,
    imports: [
        MatButtonToggleGroup,
        MatButtonToggle,
        MatIcon,
        NgClass,
        MatProgressBar,
        MatTable,
        MatSort,
        MatColumnDef,
        MatHeaderCellDef,
        MatHeaderCell,
        MatSortHeader,
        MatCellDef,
        MatCell,
        MatTooltip,
        MatHeaderRowDef,
        MatHeaderRow,
        MatRowDef,
        MatRow,
        DecimalPipe,
        FileSizePipe,
        KeyValuePipe,
    ],
})
export class WorkloadComponent implements OnInit, AfterViewInit, OnDestroy {
    private readonly _workloadService = inject(WorkloadService);
    private readonly _configService = inject(ScrutinyConfigService);
    private readonly _changeDetectorRef = inject(ChangeDetectorRef);
    private readonly _mediaWatcherService = inject(TreoMediaWatcherService);
    private readonly router = inject(Router);

    hasWorkload = false;
    workloadData: Record<string, WorkloadInsightModel>;
    config: AppConfig;
    readonly ui = inject(InterfaceService);
    loadFailed = false;
    durationKey = 'week';
    hostGroups: { [hostId: string]: WorkloadInsightModel[] } = {};
    hostDataSources: { [hostId: string]: MatTableDataSource<WorkloadInsightModel> } = {};
    displayedColumns: string[] = ['device_wwn', 'device_protocol', 'daily_writes', 'daily_reads', 'rw_ratio', 'intensity', 'endurance', 'est_remaining'];
    spikeDevices: WorkloadInsightModel[] = [];
    isMobile: boolean = false;

    @ViewChildren(MatSort) sorts: QueryList<MatSort>;
    private readonly _unsubscribeAll: Subject<void>;

    constructor() {
        this._unsubscribeAll = new Subject();
    }

    ngOnInit(): void {
        this._mediaWatcherService.onMediaChange$.pipe(takeUntil(this._unsubscribeAll)).subscribe(({ matchingAliases }) => {
            this.isMobile = matchingAliases.includes('lt-md');
            this._changeDetectorRef.markForCheck();
        });

        this._configService.config$.pipe(takeUntil(this._unsubscribeAll)).subscribe((config: AppConfig) => {
            const oldConfig = JSON.stringify(this.config);
            const newConfig = JSON.stringify(config);

            if (oldConfig !== newConfig) {
                this.config = config;
                if (oldConfig && this.ui.classic) {
                    this.refreshComponent();
                }
            }
        });

        this._workloadService.data$.pipe(takeUntil(this._unsubscribeAll)).subscribe((data) => {
            this.workloadData = data;
            if (data) {
                const insights = Object.values(data);
                this.hasWorkload = insights.length > 0;
                this.spikeDevices = insights.filter((d) => d.spike?.detected);

                this.hostGroups = {};
                for (const insight of insights) {
                    const hostId = insight.host_id || '';
                    const group = this.hostGroups[hostId] || [];
                    group.push(insight);
                    this.hostGroups[hostId] = group;
                }

                this.hostDataSources = {};
                for (const hostId of Object.keys(this.hostGroups)) {
                    this.hostDataSources[hostId] = new MatTableDataSource(this.hostGroups[hostId]);
                }

                this._changeDetectorRef.markForCheck();
            }
        });
    }

    ngAfterViewInit(): void {
        this.sorts.changes.pipe(takeUntil(this._unsubscribeAll)).subscribe(() => this.wireSorts());
        this.wireSorts();
    }

    private wireSorts(): void {
        const hostIds = Object.keys(this.hostDataSources);
        this.sorts.toArray().forEach((sort, i) => {
            const ds = this.hostDataSources[hostIds[i]];
            if (!ds) return;
            ds.sort = sort;
            ds.sortingDataAccessor = (item: WorkloadInsightModel, property: string) => {
                switch (property) {
                    case 'daily_writes':
                        return item.daily_write_bytes;
                    case 'daily_reads':
                        return item.daily_read_bytes;
                    case 'rw_ratio':
                        return item.read_write_ratio;
                    case 'endurance':
                        return item.endurance?.percentage_used ?? -1;
                    case 'est_remaining':
                        return item.endurance?.estimated_lifespan_days ?? -1;
                    default:
                        return item[property];
                }
            };
        });
    }

    ngOnDestroy(): void {
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    changeDuration(durationKey: string): void {
        this.durationKey = durationKey;
        this.loadFailed = false;
        this._workloadService
            .getWorkloadData(durationKey)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                error: () => {
                    this.loadFailed = true;
                    this._changeDetectorRef.markForCheck();
                },
            });
    }

    navigateToDevice(deviceId: string): void {
        this.router.navigate(['/device', deviceId]);
    }

    intensityColor(intensity: string): string {
        switch (intensity) {
            case 'idle':
                return 'text-blue-400';
            case 'light':
                return 'text-green-500';
            case 'medium':
                return 'text-yellow-500';
            case 'heavy':
                return 'text-red-500';
            default:
                return 'text-gray-400';
        }
    }

    enduranceColor(percentageUsed: number): string {
        if (percentageUsed >= 90) return 'warn';
        if (percentageUsed >= 70) return 'accent';
        return 'primary';
    }

    formatRatio(row: WorkloadInsightModel): string {
        if (row.daily_write_bytes <= 0 && row.daily_read_bytes <= 0) {
            return '-';
        }
        if (row.daily_write_bytes <= 0 && row.daily_read_bytes > 0) {
            return 'Read-only';
        }
        if (row.daily_read_bytes <= 0 && row.daily_write_bytes > 0) {
            return 'Write-only';
        }
        const ratio = row.read_write_ratio;
        if (ratio > 1000) {
            return '> 1000:1';
        }
        if (ratio < 0.001) {
            return '< 0.001:1';
        }
        return `${ratio.toFixed(1)}:1`;
    }

    formatDays(days: number): string {
        if (!days || days <= 0) return '-';
        if (days >= 365) {
            const years = (days / 365).toFixed(1);
            return `${years} yr`;
        }
        return `${days} d`;
    }

    getDeviceDisplayTitle(insight: WorkloadInsightModel): string {
        const titleType = this.config?.dashboard_display || 'name';
        const parts: string[] = [];

        if (insight.host_id) {
            parts.push(insight.host_id);
        }

        let identifier = '';
        switch (titleType) {
            case 'name':
                identifier = this.buildNameTitle(insight);
                break;
            case 'serial_id':
                identifier = insight.device_serial_id ? `/by-id/${insight.device_serial_id}` : '';
                break;
            case 'uuid':
                identifier = insight.device_uuid ? `/by-uuid/${insight.device_uuid}` : '';
                break;
            case 'label':
                if (insight.label) {
                    identifier = insight.label;
                } else if (insight.device_label) {
                    identifier = `/by-label/${insight.device_label}`;
                }
                break;
        }

        // Fallback to name mode if the chosen mode yields nothing
        if (!identifier) {
            identifier = this.buildNameTitle(insight);
        }

        if (!this.ui.classic && insight.label && insight.label !== identifier) parts.push(insight.label);
        parts.push(identifier);
        return parts.join(' - ');
    }

    private buildNameTitle(insight: WorkloadInsightModel): string {
        const parts: string[] = [];
        if (insight.device_name) {
            parts.push(insight.device_name.startsWith('/dev/') ? insight.device_name : `/dev/${insight.device_name}`);
        }
        if (insight.device_type && insight.device_type !== 'scsi' && insight.device_type !== 'ata') {
            parts.push(insight.device_type);
        }
        if (insight.model_name) {
            parts.push(insight.model_name);
        }
        return parts.join(' - ') || insight.device_wwn;
    }

    private refreshComponent(): void {
        const currentUrl = this.router.url;
        this.router.routeReuseStrategy.shouldReuseRoute = () => false;
        this.router.onSameUrlNavigation = 'reload';
        this.router.navigateByUrl(currentUrl);
    }
}
