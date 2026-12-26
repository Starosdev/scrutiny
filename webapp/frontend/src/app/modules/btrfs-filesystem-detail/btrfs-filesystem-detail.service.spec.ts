import { HttpClient } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { BtrfsFilesystemDetailService } from './btrfs-filesystem-detail.service';

describe('BtrfsFilesystemDetailService', () => {
    let service: BtrfsFilesystemDetailService;
    let httpClientSpy: jasmine.SpyObj<HttpClient>;

    beforeEach(() => {
        httpClientSpy = jasmine.createSpyObj('HttpClient', ['get', 'post']);
        TestBed.configureTestingModule({
            providers: [BtrfsFilesystemDetailService, { provide: HttpClient, useValue: httpClientSpy }],
        });
        service = TestBed.inject(BtrfsFilesystemDetailService);
    });

    it('should return getData()', (done: DoneFn) => {
        const response = { success: true, data: { filesystem: { uuid: 'abc' }, metrics_history: [] } } as any;
        httpClientSpy.get.and.returnValue(of(response));
        service.getData('abc').subscribe((value) => {
            expect(value).toEqual(response);
            done();
        });
    });

    it('requests the chosen history period', () => {
        const period = () => (httpClientSpy.get.calls.mostRecent().args[1].params as Record<string, string>).duration_key;
        httpClientSpy.get.and.returnValue(of({}));
        httpClientSpy.post.and.returnValue(of({ success: true }));

        service.getData('abc').subscribe();
        expect(period()).toBe('week');
        service.getData('abc', 'year').subscribe();
        expect(period()).toBe('year');
        service.setAcknowledged('abc', true, 'month').subscribe();
        expect(period()).toBe('month');
    });

    it('reloads the details after acknowledging', () => {
        const response = { success: true, data: { filesystem: { uuid: 'abc' }, metrics_history: [] } } as any;
        httpClientSpy.post.and.returnValue(of({ success: true }));
        httpClientSpy.get.and.returnValue(of(response));
        let latest: unknown;
        service.data$.subscribe((value) => (latest = value));

        service.setAcknowledged('abc', true).subscribe();
        expect(httpClientSpy.post.calls.mostRecent().args[0]).toMatch(/\/api\/btrfs\/filesystem\/abc\/acknowledge$/);
        expect(latest).toEqual(response);

        service.setAcknowledged('abc', false).subscribe();
        expect(httpClientSpy.post.calls.mostRecent().args[0]).toMatch(/\/abc\/unacknowledge$/);
    });
});
