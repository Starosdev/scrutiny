import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';
import { BehaviorSubject, of } from 'rxjs';
import { TreoMediaWatcherService } from '@treo/services/media-watcher';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { InterfaceService } from 'app/core/interface.service';
import { ZFSPoolsComponent } from '../zfs-pools/zfs-pools.component';
import { ZFSPoolsService } from '../zfs-pools/zfs-pools.service';
import { WorkloadService } from './workload.service';
import { WorkloadComponent } from './workload.component';

describe('Classic settings refresh', () => {
    const url = '/workload?x=2#top';
    let config$: BehaviorSubject<{ theme: string }>;
    beforeEach(() => {
        config$ = new BehaviorSubject({ theme: 'light' });
        TestBed.configureTestingModule({
            providers: [
                { provide: Router, useValue: { url, routeReuseStrategy: {}, navigateByUrl: jasmine.createSpy('refresh') } },
                { provide: InterfaceService, useValue: { classic: true } },
                { provide: ScrutinyConfigService, useValue: { config$ } },
                { provide: TreoMediaWatcherService, useValue: { onMediaChange$: of({ matchingAliases: [] }) } },
                { provide: WorkloadService, useValue: { data$: of({}) } },
                { provide: ZFSPoolsService, useValue: { data$: of({}) } },
            ],
        });
    });
    it('preserves query and fragment while explaining an empty workload', () => {
        const fixture = TestBed.createComponent(WorkloadComponent);
        fixture.detectChanges();
        expect(fixture.nativeElement.textContent).toContain('No workload data for this period');
        config$.next({ theme: 'dark' });
        expect(TestBed.inject(Router).navigateByUrl).toHaveBeenCalledOnceWith(url);
    });
    it('preserves the ZFS page URL', () => {
        const router = TestBed.inject(Router);
        Object.assign(router, { url: '/zfs-pools?x=2#top' });
        const fixture = TestBed.createComponent(ZFSPoolsComponent);
        fixture.componentInstance.ngOnInit();
        config$.next({ theme: 'dark' });
        expect(router.navigateByUrl).toHaveBeenCalledOnceWith('/zfs-pools?x=2#top');
    });
});
