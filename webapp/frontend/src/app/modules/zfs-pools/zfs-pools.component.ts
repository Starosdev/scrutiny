import { InterfaceService } from 'app/core/interface.service';
import { ChangeDetectionStrategy, Component, ChangeDetectorRef, OnDestroy, OnInit, ViewEncapsulation, inject } from '@angular/core';
import { Subject } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import { ZFSPoolsService } from 'app/modules/zfs-pools/zfs-pools.service';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { Router } from '@angular/router';
import { ZFSPoolModel } from 'app/core/models/zfs-pool-model';
import { MatButton, MatIconButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatMenuTrigger, MatMenu, MatMenuItem } from '@angular/material/menu';
import { MenuTriggerRestoreFocusDirective } from 'app/shared/menu-trigger-restore-focus.directive';
import { ZFSPoolCardComponent } from '../../layout/common/zfs-pool-card/zfs-pool-card.component';
import { KeyValuePipe } from '@angular/common';

@Component({
    selector: 'zfs-pools',
    templateUrl: './zfs-pools.component.html',
    styleUrls: ['./zfs-pools.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.OnPush,
    imports: [MatButton, MatIcon, MatIconButton, MatMenuTrigger, MenuTriggerRestoreFocusDirective, MatMenu, MatMenuItem, ZFSPoolCardComponent, KeyValuePipe],
})
export class ZFSPoolsComponent implements OnInit, OnDestroy {
    readonly ui = inject(InterfaceService);
    private readonly changes = inject(ChangeDetectorRef);
    private readonly _zfsPoolsService = inject(ZFSPoolsService);
    private readonly _configService = inject(ScrutinyConfigService);
    private readonly router = inject(Router);

    get matchingCount(): number {
        return Object.values(this.summaryData || {}).filter((unit) => !!unit.archived === !!this.showArchived).length;
    }

    summaryData: Record<string, ZFSPoolModel>;
    hostGroups: { [hostId: string]: string[] } = {};
    config: AppConfig;
    showArchived: boolean;

    private readonly _unsubscribeAll: Subject<void>;

    constructor() {
        this._unsubscribeAll = new Subject();
    }

    ngOnInit(): void {
        // Subscribe to config changes
        this._configService.config$.pipe(takeUntil(this._unsubscribeAll)).subscribe((config: AppConfig) => {
            const oldConfig = JSON.stringify(this.config);
            const newConfig = JSON.stringify(config);

            if (oldConfig !== newConfig) {
                this.config = config;
                this.changes.markForCheck();
                if (oldConfig && this.ui.classic) {
                    this.refreshComponent();
                }
            }
        });

        // Get the data
        this._zfsPoolsService.data$.pipe(takeUntil(this._unsubscribeAll)).subscribe((data) => {
            this.summaryData = data;

            // Generate group data by host
            this.hostGroups = {};
            for (const guid in this.summaryData) {
                const hostId = this.summaryData[guid].host_id;
                const hostPoolList = this.hostGroups[hostId] || [];
                hostPoolList.push(guid);
                this.hostGroups[hostId] = hostPoolList;
            }
        });
    }

    ngOnDestroy(): void {
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    private refreshComponent(): void {
        const currentUrl = this.router.url;
        this.router.routeReuseStrategy.shouldReuseRoute = () => false;
        this.router.onSameUrlNavigation = 'reload';
        this.router.navigateByUrl(currentUrl);
    }

    poolSummariesForHostGroup(hostGroupGUIDs: string[]): ZFSPoolModel[] {
        const poolSummaries: ZFSPoolModel[] = [];
        for (const guid of hostGroupGUIDs) {
            if (this.summaryData[guid]) {
                poolSummaries.push(this.summaryData[guid]);
            }
        }
        return poolSummaries;
    }

    onPoolDeleted(guid: string): void {
        delete this.summaryData[guid];
    }

    onPoolArchived(guid: string): void {
        this.summaryData[guid].archived = true;
    }

    onPoolUnarchived(guid: string): void {
        this.summaryData[guid].archived = false;
    }

    trackByFn(index: number, item: any): any {
        return item.id || index;
    }
}
