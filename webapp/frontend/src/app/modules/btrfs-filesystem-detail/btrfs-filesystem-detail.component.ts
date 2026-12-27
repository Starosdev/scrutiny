import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnDestroy, OnInit, ViewEncapsulation, inject } from '@angular/core';
import { Subject, Subscription } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import { ApexOptions, ChartComponent } from 'ng-apexcharts';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { Router } from '@angular/router';
import { apexShortDateTime } from 'app/shared/time-format.utils';
import { BtrfsFilesystemModel, BtrfsDeviceModel, btrfsCapacity, btrfsUsagePercent } from 'app/core/models/btrfs-filesystem-model';
import { BtrfsMetricsHistoryModel } from 'app/core/models/btrfs-filesystem-summary-model';
import { BtrfsFilesystemDetailService } from 'app/modules/btrfs-filesystem-detail/btrfs-filesystem-detail.service';
import { MatIconButton, MatButton } from '@angular/material/button';
import { MatButtonToggleGroup, MatButtonToggle } from '@angular/material/button-toggle';
import { MatIcon } from '@angular/material/icon';
import { MatTooltip } from '@angular/material/tooltip';
import { TreoCardComponent } from '../../../@treo/components/card/card.component';
import { NgClass, DatePipe } from '@angular/common';
import { FileSizePipe } from '../../shared/file-size.pipe';

@Component({
    selector: 'btrfs-filesystem-detail',
    templateUrl: './btrfs-filesystem-detail.component.html',
    styleUrls: ['./btrfs-filesystem-detail.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.OnPush,
    imports: [MatIconButton, MatIcon, MatButton, MatButtonToggleGroup, MatButtonToggle, MatTooltip, TreoCardComponent, NgClass, ChartComponent, DatePipe, FileSizePipe],
})
export class BtrfsFilesystemDetailComponent implements OnInit, OnDestroy {
    private readonly _btrfsFilesystemDetailService = inject(BtrfsFilesystemDetailService);
    private readonly _configService = inject(ScrutinyConfigService);
    private readonly _changeDetectorRef = inject(ChangeDetectorRef);
    private readonly router = inject(Router);

    filesystem: BtrfsFilesystemModel;
    metricsHistory: BtrfsMetricsHistoryModel[];
    usageOptions: ApexOptions;
    config: AppConfig;
    durationKey = 'week';
    historyFailed = false;
    saveFailed = false;
    private _historyRequest: Subscription;
    private readonly _unsubscribeAll: Subject<void> = new Subject();

    ngOnInit(): void {
        this._configService.config$.pipe(takeUntil(this._unsubscribeAll)).subscribe((config: AppConfig) => {
            this.config = config;
            this._changeDetectorRef.markForCheck();
        });

        this._btrfsFilesystemDetailService.data$.pipe(takeUntil(this._unsubscribeAll)).subscribe((data) => {
            if (data) {
                this.filesystem = data.data.filesystem;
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

    private _prepareChartData(): void {
        if (!this.metricsHistory || this.metricsHistory.length === 0) {
            this.usageOptions = null;
            return;
        }
        const usageData = this.metricsHistory.map((m) => ({
            x: new Date(m.date),
            y: btrfsUsagePercent(m),
        }));
        this.usageOptions = {
            chart: {
                animations: { speed: 400, animateGradually: { enabled: false } },
                fontFamily: 'inherit',
                foreColor: 'inherit',
                width: '100%',
                height: '100%',
                type: 'area',
                sparkline: { enabled: true },
            },
            colors: ['#22c55e'],
            fill: { colors: ['#bbf7d0'], opacity: 0.5, type: 'gradient' },
            series: [{ name: 'Usage', data: usageData }],
            stroke: { curve: 'smooth', width: 2 },
            tooltip: { theme: 'dark', x: { format: apexShortDateTime(this.config.time_format, true) }, y: { formatter: (value) => `${value}%` } },
            xaxis: { type: 'datetime', labels: { datetimeUTC: false } },
            yaxis: { min: 0, max: 100 },
        };
    }

    // Same figures the usage percentage is computed from.
    getUsedBytes(): number {
        return btrfsCapacity(this.filesystem).used;
    }

    getTotalBytes(): number {
        return btrfsCapacity(this.filesystem).total;
    }

    getFilesystemTitle(): string {
        return this.filesystem?.label || this.filesystem?.mount_point || this.filesystem?.uuid || 'Unknown Filesystem';
    }

    getErrorCount(device: BtrfsDeviceModel): number {
        return device.read_io_errors + device.write_io_errors + device.flush_io_errors + device.corruption_errors + device.generation_errors;
    }

    changeDuration(durationKey: string): void {
        this.durationKey = durationKey;
        this.historyFailed = false;
        // a slow answer for the previous range must not replace this one
        this._historyRequest?.unsubscribe();
        this._historyRequest = this._btrfsFilesystemDetailService
            .getData(this.filesystem.uuid, durationKey)
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe({
                error: () => {
                    this.historyFailed = true;
                    this._changeDetectorRef.markForCheck();
                },
            });
    }

    toggleMuted(): void {
        const newMutedState = !this.filesystem.muted;
        this.saveFailed = false;
        this._btrfsFilesystemDetailService.setMuted(this.filesystem.uuid, newMutedState).subscribe({
            next: () => {
                this.filesystem.muted = newMutedState;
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
        this._btrfsFilesystemDetailService.setAcknowledged(this.filesystem.uuid, acknowledged).subscribe({
            next: () => this.changeDuration(this.durationKey),
            error: () => {
                this.saveFailed = true;
                this._changeDetectorRef.markForCheck();
            },
        });
    }

    goBack(): void {
        this.router.navigate(['/btrfs-filesystems']);
    }
}
