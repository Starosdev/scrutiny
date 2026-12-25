import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { BehaviorSubject, defer, of, throwError } from 'rxjs';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { ZFSPoolsService } from '../zfs-pools/zfs-pools.service';
import { MDADMService } from '../mdadm/mdadm.service';
import { BtrfsFilesystemsService } from '../btrfs-filesystems/btrfs-filesystems.service';
import { StorageOverviewComponent } from './storage-overview.component';

describe('Storage overview', () => {
    function render(outage = false) {
        const config$ = new BehaviorSubject({ navigation: {} });
        const pool = { guid: 'pool', name: 'tank', status: 'ONLINE', allocated: 10, size: 50 };
        const zfs = jasmine
            .createSpy('pools')
            .and.returnValues(outage ? throwError(() => new Error('offline')) : of({ pool }), of({ pool: { ...pool, presence: 'missing', label: 'Backup' } }));
        const arrays = jasmine.createSpy('arrays').and.returnValue(
            of([
                { uuid: 'md', name: 'md0', state: 'clean', used_bytes: 10, array_size: 80 },
                { uuid: 'old', name: 'retired', state: 'failed', archived: true },
            ])
        );
        TestBed.configureTestingModule({
            providers: [
                provideRouter([]),
                { provide: ScrutinyConfigService, useValue: { config$ } },
                { provide: ZFSPoolsService, useValue: { getSummaryData: () => defer(zfs) } },
                { provide: MDADMService, useValue: { getSummaryData: () => defer(arrays) } },
                { provide: BtrfsFilesystemsService, useValue: { getSummaryData: () => of({ fs: { uuid: 'disk', mount_point: '/pool', device_missing: 1, status: 'active' } }) } },
            ],
        });
        const fixture = TestBed.createComponent(StorageOverviewComponent);
        fixture.detectChanges();
        const host: HTMLElement = fixture.nativeElement;
        return { fixture, host, config$, zfs, arrays };
    }

    it('respects per-source links and keeps warnings visible even with navigation disabled', () => {
        const { fixture, host, config$ } = render();
        expect(host.querySelectorAll('.source a')).toHaveSize(3);
        expect(host.querySelectorAll('.unit')).toHaveSize(3);
        expect(host.textContent).not.toContain('retired');
        expect(host.querySelector('[href="/zfs-pool/pool"]')).toBeTruthy();
        fixture.componentRef.setInput('mode', 'summary');
        config$.next({ navigation: { show_zfs_pools: false, show_mdadm: false, show_btrfs: false } });
        fixture.detectChanges();
        expect(host.querySelectorAll('a[href]')).toHaveSize(0);
        expect(host.textContent).toContain('1 missing');
        expect(host.textContent).not.toContain('Details');
        config$.next({ navigation: { show_btrfs: false } });
        fixture.detectChanges();
        expect(host.querySelectorAll('.source a')).toHaveSize(2);
    });

    it('retries only the failed request and distinguishes absent pools from healthy pools', () => {
        const { fixture, host, zfs, arrays } = render(true);
        fixture.componentRef.setInput('mode', 'warnings');
        fixture.detectChanges();
        host.querySelector<HTMLButtonElement>('[role=alert] button').click();
        fixture.detectChanges();
        expect(zfs).toHaveBeenCalledTimes(2);
        expect(arrays).toHaveBeenCalledTimes(1);
        expect(host.querySelector('[role=alert]')).toBeNull();
        expect(host.textContent).toContain('missing · Last status ONLINE');
        expect(host.textContent).not.toContain('md0');
    });
});
