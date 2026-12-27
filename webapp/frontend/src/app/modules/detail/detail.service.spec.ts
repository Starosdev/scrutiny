import { HttpClient } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { DeviceSelfTestsResponseWrapper } from 'app/core/models/device-selftests-response-wrapper';
import { DetailService } from './detail.service';
import { of } from 'rxjs';
import { sda } from 'app/data/mock/device/details/sda';
import { DeviceDetailsResponseWrapper } from 'app/core/models/device-details-response-wrapper';

describe('DetailService', () => {
    describe('#getData', () => {
        let service: DetailService;
        let httpClientSpy: jasmine.SpyObj<HttpClient>;

        beforeEach(() => {
            httpClientSpy = jasmine.createSpyObj('HttpClient', ['get']);
            TestBed.configureTestingModule({
                providers: [DetailService, { provide: HttpClient, useValue: httpClientSpy }],
            });
            service = TestBed.inject(DetailService);
        });
        it('should return getData() (HttpClient called once)', (done: DoneFn) => {
            httpClientSpy.get.and.returnValue(of(sda));

            service.getData('test').subscribe((value) => {
                expect(value).toBe(sda as DeviceDetailsResponseWrapper);
                done();
            });
            expect(httpClientSpy.get.calls.count()).withContext('one call').toBe(1);
        });
    });

    describe('#getSelfTestData', () => {
        let service: DetailService;
        let httpClientSpy: jasmine.SpyObj<HttpClient>;

        beforeEach(() => {
            httpClientSpy = jasmine.createSpyObj('HttpClient', ['get']);
            TestBed.configureTestingModule({
                providers: [DetailService, { provide: HttpClient, useValue: httpClientSpy }],
            });
            service = TestBed.inject(DetailService);
        });

        it('should return getSelfTestData() (HttpClient called once)', (done: DoneFn) => {
            const response: DeviceSelfTestsResponseWrapper = {
                success: true,
                data: {
                    self_tests: [],
                    health: {
                        status: 'unknown',
                        has_result: false,
                        latest_observed_at: null,
                        has_failures: false,
                    },
                },
            };
            httpClientSpy.get.and.returnValue(of(response));

            service.getSelfTestData('test').subscribe((value) => {
                expect(value).toBe(response);
                done();
            });
            expect(httpClientSpy.get.calls.count()).withContext('one call').toBe(1);
        });

        it('requests the error log of the device', () => {
            httpClientSpy.get.and.returnValue(of({ success: true, data: { error_log: null } }));
            service.getErrorLog('test').subscribe();
            expect(httpClientSpy.get.calls.mostRecent().args[0]).toMatch(/\/api\/device\/test\/error-log$/);
        });
    });
});
