import { InterfaceService } from 'app/core/interface.service';
import { ChangeDetectionStrategy, Component, OnDestroy, OnInit, ViewEncapsulation, inject } from '@angular/core';
import { Subject } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { Router } from '@angular/router';
import { BtrfsFilesystemModel } from 'app/core/models/btrfs-filesystem-model';
import { BtrfsFilesystemsService } from 'app/modules/btrfs-filesystems/btrfs-filesystems.service';
import { MatButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { BtrfsFilesystemCardComponent } from '../../layout/common/btrfs-filesystem-card/btrfs-filesystem-card.component';
import { KeyValuePipe } from '@angular/common';

@Component({
    selector: 'btrfs-filesystems',
    templateUrl: './btrfs-filesystems.component.html',
    styleUrls: ['./btrfs-filesystems.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.OnPush,
    imports: [MatButton, MatIcon, BtrfsFilesystemCardComponent, KeyValuePipe],
})
export class BtrfsFilesystemsComponent implements OnInit, OnDestroy {
    readonly ui = inject(InterfaceService);
    private readonly _btrfsFilesystemsService = inject(BtrfsFilesystemsService);
    private readonly _configService = inject(ScrutinyConfigService);
    private readonly router = inject(Router);

    get matchingCount(): number {
        return Object.values(this.summaryData || {}).filter((unit) => !!unit.archived === !!this.showArchived).length;
    }

    summaryData: Record<string, BtrfsFilesystemModel>;
    hostGroups: { [hostId: string]: string[] } = {};
    config: AppConfig;
    showArchived: boolean;

    private readonly _unsubscribeAll: Subject<void> = new Subject();

    ngOnInit(): void {
        this._configService.config$.pipe(takeUntil(this._unsubscribeAll)).subscribe((config: AppConfig) => {
            this.config = config;
        });

        this._btrfsFilesystemsService.data$.pipe(takeUntil(this._unsubscribeAll)).subscribe((data) => {
            this.summaryData = data;
            this.hostGroups = {};
            for (const uuid in this.summaryData) {
                const hostId = this.summaryData[uuid].host_id || 'unknown';
                const hostFilesystemList = this.hostGroups[hostId] || [];
                hostFilesystemList.push(uuid);
                this.hostGroups[hostId] = hostFilesystemList;
            }
        });
    }

    ngOnDestroy(): void {
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    filesystemsForHostGroup(hostGroupUUIDs: string[]): BtrfsFilesystemModel[] {
        return hostGroupUUIDs.map((uuid) => this.summaryData[uuid]).filter(Boolean);
    }

    onFilesystemDeleted(uuid: string): void {
        delete this.summaryData[uuid];
    }

    onFilesystemArchived(uuid: string): void {
        this.summaryData[uuid].archived = true;
    }

    onFilesystemUnarchived(uuid: string): void {
        this.summaryData[uuid].archived = false;
    }
}
