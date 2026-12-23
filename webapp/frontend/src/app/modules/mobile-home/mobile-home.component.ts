import { hasReading } from '../dashboard/register/drive-health';
import { Component, OnDestroy, OnInit, ViewEncapsulation, inject, ChangeDetectionStrategy } from '@angular/core';
import { Router } from '@angular/router';
import { combineLatest, Subject } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import { DashboardService } from 'app/modules/dashboard/dashboard.service';
import { ZFSPoolsService } from 'app/modules/zfs-pools/zfs-pools.service';
import { DeviceSummaryModel } from 'app/core/models/device-summary-model';
import { ZFSPoolModel } from 'app/core/models/zfs-pool-model';
import { MatIcon } from '@angular/material/icon';
import { AppConfig, MetricsStatusThreshold } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';

interface HealthCounts {
    healthy: number;
    warning: number;
    critical: number;
}

interface AttentionItem {
    type: 'drive' | 'zfs';
    id: string;
    name: string;
    host: string;
    status: string;
    temperature?: number;
    route: string;
}

@Component({
    selector: 'mobile-home',
    templateUrl: './mobile-home.component.html',
    styleUrls: ['./mobile-home.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [MatIcon],
})
export class MobileHomeComponent implements OnInit, OnDestroy {
    private readonly _dashboardService = inject(DashboardService);
    private readonly _zfsPoolsService = inject(ZFSPoolsService);
    private readonly _router = inject(Router);
    private readonly _configService = inject(ScrutinyConfigService);

    missingReports = 0;
    driveCounts: HealthCounts = { healthy: 0, warning: 0, critical: 0 };
    zfsCounts: HealthCounts = { healthy: 0, warning: 0, critical: 0 };
    attentionItems: AttentionItem[] = [];
    loaded: boolean = false;

    private readonly _unsubscribeAll: Subject<void>;

    constructor() {
        this._unsubscribeAll = new Subject();
    }

    ngOnInit(): void {
        // The status threshold decides which failures count, so reclassify when either changes.
        combineLatest([this._dashboardService.data$, this._configService.config$])
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe(([data, config]: [{ [key: string]: DeviceSummaryModel }, AppConfig]) => {
                if (data) {
                    this._processDriveData(data, config?.metrics?.status_threshold || MetricsStatusThreshold.Both);
                    this.loaded = true;
                }
            });

        this._zfsPoolsService.data$.pipe(takeUntil(this._unsubscribeAll)).subscribe((data) => {
            if (data) {
                this._processZFSData(data);
            }
        });
    }

    ngOnDestroy(): void {
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    navigateTo(item: AttentionItem): void {
        this._router.navigate([item.route]);
    }

    private _processDriveData(data: { [key: string]: DeviceSummaryModel }, threshold: MetricsStatusThreshold): void {
        this.missingReports = 0;
        this.driveCounts = { healthy: 0, warning: 0, critical: 0 };
        const driveAttention: AttentionItem[] = [];

        for (const wwn in data) {
            const device = data[wwn];
            if (device.device.archived) {
                continue;
            }

            // Like the status badge, apply the threshold to device_status and treat a forced
            // failure as failed. A failure on both SMART and Scrutiny checks, or a forced
            // failure, is critical; a failure on one of them is a warning. Like the backend
            // attention count, a drive with a failed stored status still needs attention when
            // it has no SMART results, even though its badge reads "unknown".
            // tslint:disable-next-line:no-bitwise
            const status = (device.device.device_status ?? 0) & threshold;
            const missing = !device.device.has_forced_failure && status === 0 && !hasReading(device.smart);
            if (!missing && !device.device.has_forced_failure && status === 0) {
                this.driveCounts.healthy++;
            } else {
                const severity = missing ? 'no data' : device.device.has_forced_failure || status === MetricsStatusThreshold.Both ? 'critical' : 'warning';
                if (missing) {
                    this.missingReports++;
                } else if (severity === 'critical') {
                    this.driveCounts.critical++;
                } else {
                    this.driveCounts.warning++;
                }
                driveAttention.push({
                    type: 'drive',
                    id: wwn,
                    name: device.device.device_name || device.device.model_name || wwn,
                    host: device.device.host_id || '',
                    status: severity,
                    temperature: device.smart?.temp,
                    route: `/device/${wwn}`,
                });
            }
        }

        // Merge drive attention items (critical first)
        this.attentionItems = [
            ...driveAttention.filter((i) => i.status === 'critical'),
            ...driveAttention.filter((i) => i.status === 'warning'),
            ...driveAttention.filter((i) => i.status === 'no data'),
            ...this.attentionItems.filter((i) => i.type === 'zfs'),
        ];
    }

    private _processZFSData(data: Record<string, ZFSPoolModel>): void {
        this.zfsCounts = { healthy: 0, warning: 0, critical: 0 };
        const zfsAttention: AttentionItem[] = [];

        for (const guid in data) {
            const pool = data[guid];
            if (pool.archived) {
                continue;
            }

            // status: 'ONLINE' = healthy, 'DEGRADED' = warning, others = critical
            if (pool.status === 'ONLINE' && (!pool.presence || pool.presence === 'present')) {
                this.zfsCounts.healthy++;
            } else if (pool.status === 'DEGRADED' || pool.status === 'ONLINE') {
                this.zfsCounts.warning++;
                zfsAttention.push({
                    type: 'zfs',
                    id: guid,
                    name: pool.name || guid,
                    host: pool.host_id || '',
                    status: 'warning',
                    route: `/zfs-pool/${guid}`,
                });
            } else {
                this.zfsCounts.critical++;
                zfsAttention.push({
                    type: 'zfs',
                    id: guid,
                    name: pool.name || guid,
                    host: pool.host_id || '',
                    status: 'critical',
                    route: `/zfs-pool/${guid}`,
                });
            }
        }

        // Merge ZFS attention items
        this.attentionItems = [
            ...this.attentionItems.filter((i) => i.type === 'drive'),
            ...zfsAttention.filter((i) => i.status === 'critical'),
            ...zfsAttention.filter((i) => i.status === 'warning'),
        ];
    }
}
