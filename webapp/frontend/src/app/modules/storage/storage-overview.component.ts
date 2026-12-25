import { ChangeDetectionStrategy, Component, inject, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { toSignal } from '@angular/core/rxjs-interop';
import { Subject, Observable, of, startWith, switchMap, catchError, map } from 'rxjs';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { zfsUsableSize } from 'app/core/models/zfs-pool-model';
import { btrfsCapacity } from 'app/core/models/btrfs-filesystem-model';
import { FileSizePipe } from 'app/shared/file-size.pipe';
import { ZFSPoolsService } from '../zfs-pools/zfs-pools.service';
import { MDADMService } from '../mdadm/mdadm.service';
import { BtrfsFilesystemsService } from '../btrfs-filesystems/btrfs-filesystems.service';

interface StorageRow {
    id: string;
    name: string;
    host: string;
    status: string;
    total: number;
    used: number;
}

function source(flag: string, title: string, route: string, detail: string, request: Observable<StorageRow[]>) {
    const retry = new Subject<void>();
    const result = toSignal(
        retry.pipe(
            startWith(undefined),
            switchMap(() =>
                request.pipe(
                    map((rows) => ({ rows, error: false })),
                    catchError(() => of({ rows: [], error: true })),
                    startWith(null)
                )
            )
        )
    );
    return { flag, title, route, detail, retry, result };
}

@Component({
    selector: 'storage-overview',
    imports: [RouterLink, FileSizePipe],
    templateUrl: './storage-overview.component.html',
    styleUrl: './storage-overview.component.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class StorageOverviewComponent {
    readonly mode = input<'warnings' | 'summary' | 'full'>('full');
    readonly config = toSignal(inject(ScrutinyConfigService).config$);
    readonly sources = [
        source(
            'show_zfs_pools',
            'ZFS pools',
            '/zfs-pools',
            '/zfs-pool',
            inject(ZFSPoolsService)
                .getSummaryData()
                .pipe(
                    map((data) =>
                        Object.values(data ?? {})
                            .filter((p) => !p.archived)
                            .map((p) => ({
                                id: p.guid,
                                name: p.label || p.name,
                                host: p.host_id,
                                total: zfsUsableSize(p) || p.size,
                                used: zfsUsableSize(p) ? p.usable_used : p.allocated,
                                status: p.presence && p.presence !== 'present' ? p.presence + ' · Last status ' + p.status : p.status,
                            }))
                    )
                )
        ),
        source(
            'show_btrfs',
            'Btrfs filesystems',
            '/btrfs-filesystems',
            '/btrfs-filesystem',
            inject(BtrfsFilesystemsService)
                .getSummaryData()
                .pipe(
                    map((data) =>
                        Object.values(data ?? {})
                            .filter((f) => !f.archived)
                            .map((f) => ({
                                id: f.uuid,
                                name: f.label || f.mount_point || f.uuid,
                                host: f.host_id,
                                ...btrfsCapacity(f),
                                status: f.device_missing ? f.device_missing + ' missing' : f.status,
                            }))
                    )
                )
        ),
        source(
            'show_mdadm',
            'MDADM arrays',
            '/mdadm',
            '/mdadm',
            inject(MDADMService)
                .getSummaryData()
                .pipe(
                    map((data) =>
                        data
                            .filter((a) => !a.archived)
                            .map((a) => ({
                                id: a.uuid,
                                name: a.label || a.name,
                                host: a.host_id,
                                total: a.array_size,
                                used: a.used_bytes,
                                status: a.state,
                            }))
                    )
                )
        ),
    ];

    healthy(status: string): boolean {
        return /^(online|active|clean)$/i.test(status);
    }
}
