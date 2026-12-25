import { HttpClient } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { TREO_APP_CONFIG } from '@treo/services/config/config.constants';
import { of, Subject, throwError } from 'rxjs';
import { AppConfig, appConfig } from './app.config';
import { ScrutinyConfigService } from './scrutiny-config.service';

describe('ScrutinyConfigService', () => {
    let service: ScrutinyConfigService;
    let httpClientSpy: jasmine.SpyObj<HttpClient>;

    beforeEach(() => {
        httpClientSpy = jasmine.createSpyObj('HttpClient', ['get', 'post']);
        TestBed.configureTestingModule({
            providers: [ScrutinyConfigService, { provide: HttpClient, useValue: httpClientSpy }, { provide: TREO_APP_CONFIG, useValue: appConfig }],
        });
        service = TestBed.inject(ScrutinyConfigService);
    });

    it('keeps ZFS pool mutation controls hidden until server enables them', () => {
        const remoteConfig = new Subject<any>();
        let latestConfig: AppConfig;
        httpClientSpy.get.and.returnValue(remoteConfig);

        service.config$.subscribe((config) => (latestConfig = config));
        expect(latestConfig.zfs_pool_modifications_allowed).toBeFalse();

        remoteConfig.next({ settings: {}, zfs_pool_modifications_allowed: true });
        expect(latestConfig.zfs_pool_modifications_allowed).toBeTrue();
    });

    it('preserves server ZFS capability after saving dashboard settings', () => {
        httpClientSpy.get.and.returnValue(of({ settings: {}, zfs_pool_modifications_allowed: true }));
        httpClientSpy.post.and.returnValue(of({ settings: { theme: 'dark' }, zfs_pool_modifications_allowed: true }));
        let latestConfig: AppConfig;

        service.config$.subscribe((config) => (latestConfig = config));
        service.config = { theme: 'dark' };

        expect(latestConfig.theme).toBe('dark');
        expect(latestConfig.zfs_pool_modifications_allowed).toBeTrue();
    });

    it('keeps the Uptime Kuma configuration flags after a save', () => {
        const uptime_kuma_config = { enabled: true, push_url_set: true };
        httpClientSpy.get.and.returnValue(of({ settings: {}, uptime_kuma_config }));
        httpClientSpy.post.and.returnValue(of({ settings: { theme: 'dark' } }));
        let latestConfig: AppConfig;

        service.config$.subscribe((config) => (latestConfig = config));
        expect(latestConfig.uptime_kuma_config).toEqual(uptime_kuma_config);
        service.config = { theme: 'dark' };

        expect(latestConfig.uptime_kuma_config).toEqual(uptime_kuma_config);
    });

    it('keeps other saved settings when a change is made before they load', () => {
        const initialLoad = new Subject<any>();
        const saved = { theme: 'light', navigation: { show_zfs_pools: false }, metrics: { uptime_kuma_enabled: true } };
        httpClientSpy.get.and.returnValues(initialLoad, of({ settings: saved }));
        httpClientSpy.post.and.callFake(((_url: string, body: any) => of({ settings: body })) as any);
        let latestConfig: AppConfig;

        service.config$.subscribe((config) => (latestConfig = config));
        service.config = { theme: 'dark' };

        expect(httpClientSpy.post.calls.mostRecent().args[1]).toEqual({ ...saved, theme: 'dark' });
        expect(latestConfig.navigation.show_zfs_pools).toBeFalse();
    });

    it('saves nothing when the saved settings cannot be read, and still accepts later changes', () => {
        spyOn(console, 'error');
        httpClientSpy.get.and.returnValues(
            throwError(() => new Error('offline')),
            of({ settings: { layout: 'material' } })
        );
        httpClientSpy.post.and.callFake(((_url: string, body: any) => of({ settings: body })) as any);

        service.config = { theme: 'dark' };
        expect(httpClientSpy.post).not.toHaveBeenCalled();
        expect(service.saveFailed()).toBeTrue();

        service.config = { theme: 'system' };
        expect(service.saveFailed()).toBeFalse();
        expect(httpClientSpy.post.calls.mostRecent().args[1]).toEqual({ layout: 'material', theme: 'system' });
    });

    it('saves nothing when the response has no settings', () => {
        spyOn(console, 'error');
        httpClientSpy.get.and.returnValue(of({ success: true }));

        service.config = { theme: 'dark' };

        expect(httpClientSpy.post).not.toHaveBeenCalled();
        expect(console.error).toHaveBeenCalled();
    });

    it('finishes one save before it reads the settings for the next', () => {
        const firstPost = new Subject<any>();
        httpClientSpy.get.and.returnValues(of({ settings: { theme: 'light' } }), of({ settings: { theme: 'dark' } }));
        httpClientSpy.post.and.returnValues(firstPost, of({ settings: {} }));

        service.config = { theme: 'dark' };
        service.config = { dashboard_host_page_size: 25 };
        expect(httpClientSpy.get).toHaveBeenCalledTimes(1);

        firstPost.next({ settings: { theme: 'dark' } });
        firstPost.complete();
        expect(httpClientSpy.post.calls.mostRecent().args[1]).toEqual({ theme: 'dark', dashboard_host_page_size: 25 });
    });

    it('loads the settings again for the next subscriber after a failed load', () => {
        spyOn(console, 'error');
        httpClientSpy.get.and.returnValues(
            throwError(() => new Error('offline')),
            of({ settings: { theme: 'dark' } })
        );
        let latestConfig: AppConfig;

        service.config$.subscribe();
        service.config$.subscribe((config) => (latestConfig = config));

        expect(latestConfig.theme).toBe('dark');
    });

    it('loads the backend server version for runtime display', () => {
        httpClientSpy.get.and.returnValue(of({ settings: {}, server_version: '1.73.0' }));
        let latestConfig: AppConfig;

        service.config$.subscribe((config) => (latestConfig = config));

        expect(latestConfig.server_version).toBe('1.73.0');
    });
});
