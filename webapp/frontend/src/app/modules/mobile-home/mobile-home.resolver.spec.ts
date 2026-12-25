import { TestBed } from '@angular/core/testing';
import { firstValueFrom, of, throwError } from 'rxjs';
import { DashboardService } from 'app/modules/dashboard/dashboard.service';
import { ZFSPoolsService } from 'app/modules/zfs-pools/zfs-pools.service';
import { MobileHomeResolver } from './mobile-home.resolver';

describe('MobileHomeResolver', () => {
    it('still loads drives when the ZFS summary fails', async () => {
        const smart = { drive: {} };
        TestBed.configureTestingModule({
            providers: [
                { provide: DashboardService, useValue: { getSummaryData: () => of(smart) } },
                { provide: ZFSPoolsService, useValue: { getSummaryData: () => throwError(() => new Error('unavailable')) } },
            ],
        });

        expect(await firstValueFrom(TestBed.inject(MobileHomeResolver).resolve())).toEqual({ smart, zfs: {} });
    });
});
