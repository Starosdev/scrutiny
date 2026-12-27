import { NoopAnimationsModule } from '@angular/platform-browser/animations';
import { RegisterState } from '../dashboard/register/register-state.service';
import { Router, provideRouter } from '@angular/router';
import { DashboardDeviceArchiveDialogService } from 'app/layout/common/dashboard-device-archive-dialog/dashboard-device-archive-dialog.service';
import { InterfaceService } from 'app/core/interface.service';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { NO_ERRORS_SCHEMA } from '@angular/core';
import { DetailComponent } from './detail.component';
import { DetailService } from './detail.service';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { MatDialog } from '@angular/material/dialog';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';
import { MatTableModule } from '@angular/material/table';
import { MatSortModule } from '@angular/material/sort';
import { MatTooltipModule } from '@angular/material/tooltip';
import { MatDialogModule } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatSelectModule } from '@angular/material/select';
import { MatInputModule } from '@angular/material/input';
import { FormsModule } from '@angular/forms';
import { LOCALE_ID } from '@angular/core';
import { of, Subject, throwError } from 'rxjs';
import { SmartModel } from 'app/core/models/measurements/smart-model';
import { SmartAttributeModel } from 'app/core/models/measurements/smart-attribute-model';
import { PerformanceModel } from 'app/core/models/measurements/performance-model';
import { waitFor } from 'app/shared/testing/wait-for';
import { DeviceModel } from 'app/core/models/device-model';
import { AppConfig, AttributeOverride } from 'app/core/config/app.config';
import { DeviceErrorLogModel } from 'app/core/models/device-error-log-model';
import { DeviceSelfTestModel } from 'app/core/models/device-selftest-model';
import { selfTestAgeHours } from './self-test-age';
import { SharedModule } from 'app/shared/shared.module';
import { DetailSettingsModule } from 'app/layout/common/detail-settings/detail-settings.module';
import { AttributeOverrideService } from 'app/core/config/attribute-override.service';
import { TreoMediaWatcherService } from '@treo/services/media-watcher';
import { Location } from '@angular/common';

describe('DetailComponent', () => {
    let component: DetailComponent;
    let fixture: ComponentFixture<DetailComponent>;
    let mockDetailService: jasmine.SpyObj<DetailService>;
    let mockConfigService: jasmine.SpyObj<ScrutinyConfigService>;
    let mockOverrideService: jasmine.SpyObj<AttributeOverrideService>;
    let mockDialog: jasmine.SpyObj<MatDialog>;
    let dataSubject: Subject<any>;

    beforeEach(() => {
        dataSubject = new Subject<any>();

        const defaultConfig: AppConfig = {
            dashboard_display: 'name',
            file_size_si_units: false,
            powered_on_hours_unit: 'humanize',
            temperature_unit: 'celsius',
            metrics: { status_threshold: 3 },
            theme: 'light',
        };

        mockDetailService = jasmine.createSpyObj('DetailService', ['resetStatus', 'getData', 'getSelfTestData', 'getErrorLog', 'getPerformanceData', 'getReplacementRisk'], {
            data$: dataSubject.asObservable(),
        });
        mockDetailService.getSelfTestData.and.returnValue(
            of({
                success: true,
                data: {
                    self_tests: [],
                    health: { status: 'unknown', has_result: false, latest_observed_at: null, has_failures: false },
                },
            })
        );
        mockDetailService.getErrorLog.and.returnValue(of({ success: true, data: { error_log: null } }));
        mockDetailService.getPerformanceData.and.returnValue(of({ success: true, data: { history: [], baseline: null } }));
        mockDetailService.getReplacementRisk.and.returnValue(of({ success: true, data: null }));
        mockConfigService = jasmine.createSpyObj('ScrutinyConfigService', [], {
            config$: of(defaultConfig),
        });
        mockOverrideService = jasmine.createSpyObj('AttributeOverrideService', ['getOverrides', 'saveOverride', 'deleteOverride']);
        mockOverrideService.getOverrides.and.returnValue(of([]));
        mockDialog = jasmine.createSpyObj('MatDialog', ['open']);

        TestBed.configureTestingModule({
            imports: [
                NoopAnimationsModule,
                SharedModule,
                FormsModule,
                MatButtonModule,
                MatIconModule,
                MatMenuModule,
                MatTableModule,
                MatSortModule,
                MatTooltipModule,
                MatDialogModule,
                MatFormFieldModule,
                MatSelectModule,
                MatInputModule,
                DetailSettingsModule,
                DetailComponent,
            ],
            providers: [
                RegisterState,
                provideRouter([]),
                { provide: DashboardDeviceArchiveDialogService, useValue: {} },
                { provide: InterfaceService, useValue: { classic: true } },
                { provide: DetailService, useValue: mockDetailService },
                { provide: ScrutinyConfigService, useValue: mockConfigService },
                { provide: MatDialog, useValue: mockDialog },
                { provide: AttributeOverrideService, useValue: mockOverrideService },
                { provide: TreoMediaWatcherService, useValue: { onMediaChange$: of({ matchingAliases: [] }) } },
                { provide: Location, useValue: { back: () => {} } },
                { provide: LOCALE_ID, useValue: 'en-US' },
            ],
            schemas: [NO_ERRORS_SCHEMA],
        });

        fixture = TestBed.createComponent(DetailComponent);
        component = fixture.componentInstance;

        // Initialize required properties before ngOnInit runs
        component.device = { device_protocol: 'ATA' } as DeviceModel;
        component.smart_results = [];

        // Don't call detectChanges to avoid template rendering issues
        // We're only testing methods, not the template
    });

    it('should create', () => {
        expect(component).toBeTruthy();
    });

    it('should load self-tests when ATA device details arrive', () => {
        component.ngOnInit();

        dataSubject.next({
            data: {
                device: { device_id: 'device-1', device_protocol: 'ATA', smart_display_mode: 'scrutiny' },
                smart_results: [],
            },
            metadata: {},
        });

        expect(mockDetailService.getSelfTestData).toHaveBeenCalledWith('device-1');
    });

    it('reports a failed self-test request in Classic', () => {
        mockDetailService.getSelfTestData.and.returnValue(throwError(() => new Error('unavailable')));
        fixture.detectChanges();
        dataSubject.next({
            data: {
                device: { device_id: 'device-1', device_protocol: 'ATA', smart_display_mode: 'scrutiny' },
                smart_results: [],
            },
            metadata: {},
        });
        fixture.detectChanges();

        expect(fixture.nativeElement.textContent).toContain('Self-test history unavailable.');
    });

    it('should load self-tests when SCSI device details arrive', () => {
        component.ngOnInit();

        dataSubject.next({
            data: {
                device: { device_id: 'device-2', device_protocol: 'SCSI', smart_display_mode: 'scrutiny' },
                smart_results: [],
            },
            metadata: {},
        });

        expect(mockDetailService.getSelfTestData).toHaveBeenCalledWith('device-2');
    });

    it('should not load self-tests for NVMe devices', () => {
        component.ngOnInit();

        dataSubject.next({
            data: {
                device: { device_id: 'device-3', device_protocol: 'NVMe', smart_display_mode: 'scrutiny' },
                smart_results: [],
            },
            metadata: {},
        });

        expect(mockDetailService.getSelfTestData).not.toHaveBeenCalled();
        expect(component.selfTests).toEqual([]);
        expect(component.selfTestsLoaded).toBeTrue();
    });

    describe('error log', () => {
        const now = Math.floor(Date.now() / 1000);
        const day = 24 * 60 * 60;
        const ataLog: DeviceErrorLogModel = {
            device_id: 'disk',
            source: 'ata_extended',
            count: 1342,
            observed_at: now,
            last_increase_at: now - day,
            last_increase_by: 2,
            entries: [
                { number: 1342, description: 'Error: UNC at LBA = 0x00008f98 = 36760', lifetime_hours: 48, effective_lifetime_hours: 48 },
                { number: 1341, description: 'Error: ABRT', lifetime_hours: 40, effective_lifetime_hours: null },
            ],
        };
        const open = (classic: boolean, protocol: string, log: DeviceErrorLogModel | null): string => {
            mockDetailService.getErrorLog.and.returnValue(of({ success: true, data: { error_log: log } }));
            Object.assign(TestBed.inject(InterfaceService), { classic });
            fixture = TestBed.createComponent(DetailComponent);
            component = fixture.componentInstance;
            component.ngOnInit();
            dataSubject.next({ data: { device: { device_id: 'disk', device_protocol: protocol }, smart_results: [] }, metadata: {} });
            fixture.detectChanges();
            return fixture.nativeElement.textContent;
        };

        for (const classic of [true, false]) {
            it(`lists the logged errors in ${classic ? 'Classic' : 'the new interface'}`, () => {
                const summary = open(classic, 'ATA', ataLog);
                if (!classic) {
                    expect(summary).toMatch(/Logged errors\s*1,342\s*\(\+2 on /);
                    component.section = 'Error log';
                    fixture.changeDetectorRef.markForCheck();
                    fixture.detectChanges();
                }
                const text = fixture.nativeElement.textContent;
                expect(text).toContain('1,342 logged in total');
                expect(text).toContain('Error: UNC at LBA = 0x00008f98 = 36760');
                expect(text).toContain('2 days');
                expect(text).toContain('Unknown (may be wrapped)');
                expect(text).not.toContain('NVMe drives also count');
            });
        }

        it('lists the logged errors on a phone', () => {
            open(true, 'ATA', ataLog);
            component.isMobile = true;
            fixture.changeDetectorRef.markForCheck();
            fixture.detectChanges();
            expect(fixture.nativeElement.textContent).toMatch(/Error 1342\s*· Power-on age:\s*2 days/);
        });

        it('stops marking a rise after a week', () => {
            expect(open(false, 'ATA', { ...ataLog, last_increase_at: now - 8 * day })).not.toContain('(+2 on');
            expect(component.errorLogRoseRecently).toBeFalse();
        });

        it('tells an empty log from a missing one', () => {
            const empty = { ...ataLog, count: 0, last_increase_at: null, entries: [] };
            expect(open(true, 'ATA', empty)).toContain('No errors logged.');
            expect(open(true, 'ATA', null)).toContain('This drive did not report an error log.');
        });

        it('explains NVMe totals and a log without entries', () => {
            const text = open(true, 'NVMe', { ...ataLog, source: 'nvme', entries: [] });
            expect(text).toContain('NVMe drives also count commands they do not support');
            expect(text).toContain('holds no details about them');
        });

        it('does not ask for an error log on SCSI and eMMC', () => {
            for (const protocol of ['SCSI', 'eMMC']) {
                expect(open(true, protocol, null)).not.toContain('SMART Error Log');
                expect(component.secondarySections).not.toContain('Error log');
            }
            expect(mockDetailService.getErrorLog).not.toHaveBeenCalled();
        });

        it('reports a failed request', () => {
            open(true, 'ATA', ataLog);
            mockDetailService.getErrorLog.and.returnValue(throwError(() => new Error('unavailable')));
            component.errorLogError = true;
            component.retryReports();
            fixture.detectChanges();
            expect(fixture.nativeElement.textContent).toContain('Error log unavailable.');
        });
    });

    describe('self-test power-on age', () => {
        const row: DeviceSelfTestModel = {
            id: 1,
            created_at: '',
            updated_at: '',
            device_id: 'device-1',
            device_wwn: 'wwn-1',
            type_value: 2,
            type_string: 'Extended offline',
            status_value: 0,
            status_string: 'Completed without error',
            status_passed: true,
            lifetime_hours: 2464,
            effective_lifetime_hours: 68000,
        };

        it('keeps raw and resolved hours in the tooltip', () => {
            expect(component.selfTestAgeTooltip(row)).toContain('Controller lifetime: 2464 hours.');
            expect(component.selfTestAgeTooltip(row)).toContain('Resolved power-on age: 68000 hours.');
        });

        for (const hours of [null, undefined]) {
            it(`explains ambiguous age for ${hours}`, () => {
                const tooltip = component.selfTestAgeTooltip({ ...row, effective_lifetime_hours: hours });
                expect(tooltip).toContain('Absolute power-on age is unknown');
                expect(tooltip).toContain('2464 hours');
            });
        }

        for (const mobile of [false, true]) {
            it(`renders resolved and ambiguous ages with mobile=${mobile}`, () => {
                fixture.detectChanges();
                component.isMobile = mobile;
                component.config.powered_on_hours_unit = 'device_hours';
                component.selfTestsLoading = false;
                component.selfTestsLoaded = true;
                component.selfTests = [row, { ...row, id: 2, effective_lifetime_hours: null }, { ...row, id: 3, effective_lifetime_hours: 0 }];
                fixture.changeDetectorRef.markForCheck();
                fixture.detectChanges();
                const text = fixture.nativeElement.textContent;
                expect(text).toContain('68000 hours');
                expect(text).toContain('Unknown (may be wrapped)');
                expect(text).toContain('0 hours');
                expect(text).not.toContain('2464 hours');
            });
        }
    });

    describe('self-test age (#1322)', () => {
        const row = {
            id: 1,
            type_value: 2,
            type_string: 'Extended offline',
            status_value: 0,
            status_string: 'Completed without error',
            status_passed: true,
            lifetime_hours: 1000,
            effective_lifetime_hours: 1000,
        } as DeviceSelfTestModel;

        it('counts power-on time since the newest completed short or long test', () => {
            expect(selfTestAgeHours([row], 1720, false)).toBe(720);
            expect(selfTestAgeHours([{ ...row, effective_lifetime_hours: 1700, status_value: 121, status_passed: false }, row], 1720, false)).toBe(20);
            for (const skipped of [
                { status_value: 25 }, // aborted by host
                { status_value: 41 }, // interrupted by a reset
                { status_value: 249 }, // in progress
                { type_value: 3 }, // conveyance
            ]) {
                expect(selfTestAgeHours([{ ...row, effective_lifetime_hours: 1700, ...skipped }, row], 1720, false)).toBe(720);
            }
        });

        it('reads SCSI types and results', () => {
            expect(selfTestAgeHours([{ ...row, type_value: 6, status_value: 7 }], 1720, true)).toBe(720);
            for (const result of [1, 2, 3, 15]) {
                expect(selfTestAgeHours([{ ...row, status_value: result }], 1720, true)).toBeNull();
            }
        });

        it('makes no claim when the age is unknown', () => {
            expect(selfTestAgeHours([], 1720, false)).toBeNull();
            for (const hours of [null, undefined, 0, 1721]) {
                expect(selfTestAgeHours([{ ...row, effective_lifetime_hours: hours }, row], 1720, false)).toBeNull();
            }
            for (const powerOnHours of [null, undefined, 0]) {
                expect(selfTestAgeHours([row], powerOnHours, false)).toBeNull();
            }
            expect(selfTestAgeHours([{ ...row, effective_lifetime_hours: 65535 }], 90000, true)).toBeNull();
            expect(selfTestAgeHours([{ ...row, effective_lifetime_hours: 65535 }], 90000, false)).toBe(24465);
        });

        for (const classic of [true, false]) {
            it(`warns only above a limit that is set, with classic=${classic}`, () => {
                Object.assign(TestBed.inject(InterfaceService), { classic });
                fixture = TestBed.createComponent(DetailComponent);
                component = fixture.componentInstance;
                component.ngOnInit();
                const show = (limit: number | undefined, test: DeviceSelfTestModel) => {
                    mockDetailService.getSelfTestData.and.returnValue(of({ success: true, data: { self_tests: [test], health: null } }));
                    component.config.metrics.self_test_max_age_days = limit;
                    dataSubject.next({
                        data: {
                            device: { device_id: 'device-1', device_protocol: 'ATA', device_status: 0 },
                            smart_results: [{ date: new Date().toISOString(), temp: 30, power_on_hours: 1720, power_cycle_count: 1, attrs: {} }],
                        },
                        metadata: {},
                    });
                    fixture.changeDetectorRef.markForCheck();
                    fixture.detectChanges();
                    return fixture.nativeElement.textContent;
                };
                expect(show(29, row)).toContain('Self-test overdue');
                expect(show(29, row)).toContain('30 days');
                for (const limit of [undefined, 0, 30]) {
                    expect(show(limit, row)).not.toContain('Self-test overdue');
                }
                const unknown = show(1, { ...row, effective_lifetime_hours: null });
                expect(unknown).not.toContain('Self-test overdue');
                expect(unknown).toContain(classic ? 'is unknown' : 'Unknown');
            });
        }
    });

    describe('failure-rate attribution (#494)', () => {
        const render = (protocol: string, mobile: boolean): HTMLElement => {
            fixture.detectChanges();
            component.isMobile = mobile;
            component.device = { device_protocol: protocol } as DeviceModel;
            fixture.changeDetectorRef.markForCheck();
            fixture.detectChanges();
            return fixture.nativeElement as HTMLElement;
        };

        const riskWithProfile = (overrides: Record<string, unknown>): void => {
            component.replacementRisk = {
                device_protocol: 'ATA',
                score: 0,
                category: 'healthy',
                contributions: [],
                consumer_drive_profiles_enabled: true,
                consumer_drive_profile_applied: true,
                consumer_drive_profile_family: 'Hitachi Deskstar 7K1000.D',
                ...overrides,
            } as any;
        };

        for (const mobile of [false, true]) {
            it(`credits Backblaze Drive Stats beside ATA failure rates with mobile=${mobile}`, () => {
                const host = render('ATA', mobile);

                expect(host.textContent).toContain('Failure-rate baselines from');
                expect(host.querySelector('a[href*="hard-drive-test-data"]')).toBeTruthy();
                // No profile matched, so the profile clause must stay out of the line.
                expect(host.textContent).not.toContain('supplies thresholds');
            });
        }

        it("names the profile's own source once it supplies failure-rate thresholds", () => {
            riskWithProfile({
                consumer_drive_profile_observed_thresholds: true,
                consumer_drive_profile_source: 'linuxhw/SMART curated consumer HDD profile',
            });

            const host = render('ATA', false);

            expect(component.profileSuppliedFailureRateThresholds).toBeTrue();
            expect(host.textContent).toContain('linuxhw/SMART curated consumer HDD profile');
            expect(host.querySelector('a[href*="CONSUMER_DRIVE_PROFILES.md"]')).toBeTruthy();
        });

        it('does not hardcode one catalog for a profile from another source', () => {
            riskWithProfile({
                consumer_drive_profile_observed_thresholds: true,
                consumer_drive_profile_source: 'scrutiny ATA SSD compatibility profile',
            });

            const host = render('ATA', false);

            expect(host.textContent).toContain('scrutiny ATA SSD compatibility profile');
            expect(host.textContent).not.toContain('linuxhw');
        });

        it('stays silent about the profile when it overrides severities only', () => {
            // 25 of the 35 bundled profiles carry no observed thresholds, so the failure
            // rates on screen are still Backblaze-derived and must not be re-credited.
            riskWithProfile({
                consumer_drive_profile_observed_thresholds: false,
                consumer_drive_profile_source: 'linuxhw/SMART curated consumer SSD profile',
            });

            const host = render('ATA', false);

            expect(component.profileSuppliedFailureRateThresholds).toBeFalse();
            expect(host.textContent).toContain('Failure-rate baselines from');
            expect(host.textContent).not.toContain('supplies thresholds');
        });

        it('renders the attribution inside the Replacement Risk card too', () => {
            riskWithProfile({
                consumer_drive_profile_observed_thresholds: true,
                consumer_drive_profile_source: 'linuxhw/SMART curated consumer HDD profile',
            });

            const card = render('ATA', false).querySelector('[data-testid="risk-attribution"]');

            expect(card).toBeTruthy();
            expect(card.textContent).toContain('Failure-rate baselines from');
            expect(card.querySelector('a[href*="hard-drive-test-data"]')).toBeTruthy();
        });

        for (const mobile of [false, true]) {
            it(`omits the attribution for protocols that show no failure rate with mobile=${mobile}`, () => {
                const host = render('NVMe', mobile);

                expect(host.textContent).not.toContain('Failure-rate baselines from');
                expect(host.querySelector('a[href*="hard-drive-test-data"]')).toBeNull();
            });
        }

        it('keeps the attribution out of a non-ATA Replacement Risk card', () => {
            // The card gates on the payload's own protocol, not on the device, so a
            // populated non-ATA score must not reach the attribution block either.
            riskWithProfile({
                device_protocol: 'NVMe',
                consumer_drive_profile_applied: false,
                consumer_drive_profile_observed_thresholds: false,
                consumer_drive_profile_family: undefined,
            });

            const host = render('NVMe', false);

            expect(host.querySelector('[data-testid="risk-attribution"]')).toBeNull();
            expect(host.textContent).not.toContain('Failure-rate baselines from');
        });
    });

    for (const classic of [false, true]) {
        it(`shows eMMC readings as text and no temperature or hours with classic=${classic}`, () => {
            fixture.destroy();
            Object.assign(TestBed.inject(InterfaceService), { classic });
            fixture = TestBed.createComponent(DetailComponent);
            component = fixture.componentInstance;
            component.ngOnInit();
            const attrs = { life_time_a: { attribute_id: 'life_time_a', value: 10, thresh: 10, status: 2, status_reason: 'Near the end' } };
            dataSubject.next({
                data: {
                    device: { device_id: 'chip', device_name: 'mmcblk0', device_protocol: 'eMMC', device_status: 0 },
                    smart_results: [{ date: new Date().toISOString(), temp: 0, power_on_hours: 0, power_cycle_count: 0, attrs }],
                },
                metadata: { life_time_a: { display_name: 'Life Used, Memory Type A', critical: true } },
            });
            fixture.detectChanges();

            const text = fixture.nativeElement.textContent;
            expect(text).toContain('90-100% used');
            expect(text).not.toContain('0°');
            expect(text).not.toContain('Power Cycle Count');
            expect(text.includes('Not reported')).toBe(!classic);
            expect(component.secondarySections).not.toContain('Temperature');
        });
    }

    it('keeps Classic terminology and groups identical reasons with the affected attributes in Evidence', () => {
        expect(component.riskCategoryLabel('healthy')).toBe('Healthy');
        fixture.destroy();
        const ui = TestBed.inject(InterfaceService);
        Object.assign(ui, { classic: false });
        fixture = TestBed.createComponent(DetailComponent);
        component = fixture.componentInstance;
        component.ngOnInit();
        dataSubject.next({
            data: {
                device: { device_id: 'test', device_protocol: 'ATA', device_status: 2 },
                smart_results: [
                    {
                        date: '2026-01-01',
                        attrs: {
                            '5': { attribute_id: 5, name: 'Reallocated', raw_value: 8, status: 4, status_reason: 'Critical' },
                            '197': { attribute_id: 197, name: 'Pending', raw_value: 12345678901, status: 4, status_reason: 'Critical' },
                            '198': { attribute_id: 198, name: 'Offline', raw_value: 1, status: 2, status_reason: 'Warning' },
                        },
                    },
                ],
            },
            metadata: {},
        });
        expect(component.displayedStatus).toBe('failed');
        expect(component.riskCategoryLabel('healthy')).toBe('Low');
        expect(component.longReadings).toBeTrue();
        expect(component.reasons).toEqual([
            { reason: 'Critical', attributes: ['Reallocated', 'Pending'] },
            { reason: 'Warning', attributes: ['Offline'] },
        ]);
        dataSubject.next({ data: { device: { device_id: 'other', device_protocol: 'NVMe' }, smart_results: [] } });
        expect(component.longReadings).toBeFalse();
        expect(component.reasons).toEqual([]);
    });

    it('says when the drive stopped reporting, before the two-week reading age', () => {
        Object.assign(TestBed.inject(InterfaceService), { classic: false });
        fixture.destroy();
        fixture = TestBed.createComponent(DetailComponent);
        fixture.detectChanges();
        const notices = (stale: boolean | undefined, ageDays: number) => {
            const date = new Date(Date.now() - ageDays * 86400000).toISOString();
            dataSubject.next({ data: { device: { device_id: 'disk', device_protocol: 'ATA' }, smart_results: [{ date, attrs: {} }], stale }, metadata: {} });
            fixture.detectChanges();
            return Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('.rg-notice')).map((el) => el.textContent);
        };
        expect(notices(true, 1)).toEqual([jasmine.stringContaining('Not reporting.')]);
        expect(notices(true, 20)).toEqual([jasmine.stringContaining('Not reporting.')]);
        expect(notices(undefined, 20)).toEqual([jasmine.stringContaining('over two weeks old')]);
        expect(notices(false, 1)).toEqual([]);
    });

    it('explains retained failures, overrides and daily counter changes', () => {
        Object.assign(TestBed.inject(InterfaceService), { classic: false });
        const detail = TestBed.createComponent(DetailComponent).componentInstance;
        detail.ngOnInit();
        const device = { device_id: 'disk', device_protocol: 'ATA', device_status: 3 };
        const sample = (raw_value: number, status: number) => ({
            date: '2026-01-01',
            temp: 20,
            attrs: { 5: { attribute_id: 5, name: 'Reallocated Sectors', raw_value, status, status_reason: 'Sector count' } },
        });
        const update = (device_status: number, ...smart_results: unknown[]) => dataSubject.next({ data: { device: { ...device, device_status }, smart_results }, metadata: {} });
        update(0);
        expect(detail.headline).toBe('No SMART readings');
        update(3);
        expect(detail.statusSource).toBe('SMART and Scrutiny both failed');
        expect(detail.headline).toBe('Last known failure');
        update(3, sample(6, 4), { ...sample(2, 4), date: '2025-12-31' });
        expect(detail.headline).toBe('4 more sectors reallocated');
        expect(detail.hasFailureReason).toBeTrue();
        update(1, sample(0, 1));
        expect(detail.headline).toBe('Reallocated Sectors');
        update(1, sample(0, 0));
        expect(detail.headline).toBe('Drive check failed');
        update(0, sample(0, 2));
        expect(detail.headline).toBe('Attribute warning');
        update(0, sample(0, 0));
        expect(detail.headline).toBe('Enabled checks passed');
        detail.device.has_forced_failure = true;
        expect(detail.statusSource).toBe('Forced failure override');
        detail.showAll();
        expect(detail.section).toBe('SMART');
    });

    it('returns focus to Drive actions before a dialog captures its return target', async () => {
        Object.assign(TestBed.inject(InterfaceService), { classic: false });
        const detail = TestBed.createComponent(DetailComponent);
        detail.detectChanges();
        dataSubject.next({ data: { device: { device_id: 'disk', device_protocol: 'ATA', device_status: 0 }, smart_results: [] }, metadata: {} });
        detail.detectChanges();
        const trigger = detail.nativeElement.querySelector('[aria-label="Drive actions"]') as HTMLButtonElement;
        mockDialog.open.and.callFake(() => {
            expect(document.activeElement).toBe(trigger);
            return { componentInstance: { changed: false }, afterClosed: () => of(undefined) } as never;
        });

        for (const action of ['Drive settings', 'Archive…', 'Delete…']) {
            trigger.click();
            detail.detectChanges();
            await detail.whenStable();
            const item = Array.from(document.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')).find((button) => button.textContent.trim() === action)!;
            item.focus();
            item.click();
            detail.detectChanges();
            await detail.whenStable();
        }
        expect(mockDialog.open).toHaveBeenCalledTimes(3);
    });

    it('handles archive, delete and unarchive failures and returns only after success', () => {
        const router = TestBed.inject(Router);
        const back = spyOn(router, 'navigateByUrl');
        const unarchiveDevice = jasmine.createSpy('unarchive').and.returnValue(of({ success: true }));
        Object.assign(TestBed.inject(DashboardDeviceArchiveDialogService), { unarchiveDevice });
        component.device.device_id = 'disk';
        mockDialog.open.and.returnValues(
            { afterClosed: () => of(undefined) } as never,
            { afterClosed: () => of({ success: false }) } as never,
            { afterClosed: () => throwError(() => new Error('offline')) } as never
        );
        component.manage('delete');
        expect(component.actionFailed).toBeFalse();
        component.manage('archive');
        expect(component.actionFailed).toBeTrue();
        component.manage('delete');
        expect(component.actionFailed).toBeTrue();
        expect(back).not.toHaveBeenCalled();
        component.device.archived = true;
        component.manage('archive');
        expect(unarchiveDevice).toHaveBeenCalledWith('disk');
        expect(back).toHaveBeenCalledOnceWith('/dashboard');
    });

    it('moves between drives with the arrow keys, but not while they are in use elsewhere', () => {
        const go = spyOn(TestBed.inject(Router), 'navigate');
        const dialog = mockDialog as unknown as { openDialogs: unknown[] };
        dialog.openDialogs = [];
        Object.assign(component, { classic: false });
        component.register.order = ['a', 'b', 'c'];
        component.device.device_id = 'b';
        const press = (key: string, init: KeyboardEventInit = {}, target: Element = document.body) =>
            target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, ...init }));

        press('ArrowRight');
        press('ArrowLeft');
        expect(go.calls.allArgs()).toEqual([[['/device', 'c']], [['/device', 'a']]]);
        go.calls.reset();

        for (const modifier of ['altKey', 'ctrlKey', 'metaKey', 'shiftKey']) {
            press('ArrowRight', { [modifier]: true });
            press('ArrowLeft', { [modifier]: true });
        }
        press('ArrowRight', { repeat: true });
        const input = document.body.appendChild(document.createElement('input'));
        press('ArrowRight', {}, input);
        input.remove();
        dialog.openDialogs = [{}];
        press('ArrowRight');
        dialog.openDialogs = [];
        component.device.device_id = 'c';
        press('ArrowRight');
        component.device.device_id = 'elsewhere';
        press('ArrowRight');
        Object.assign(component, { classic: true });
        component.device.device_id = 'b';
        press('ArrowRight');
        expect(go).not.toHaveBeenCalled();
    });

    it('refreshes partial settings and reports failed reads and resets', () => {
        component.device.device_id = 'disk';
        mockDialog.open.and.returnValue({ componentInstance: { changed: true }, afterClosed: () => of(undefined) } as never);
        mockDetailService.getData.and.returnValue(throwError(() => new Error('offline')));
        component.openSettingsDialog();
        expect(mockDetailService.getData).toHaveBeenCalledOnceWith('disk');
        expect(component.actionFailed).toBeFalse();
        expect(component.reloadFailed).toBeTrue();
        component.reloadFailed = false;
        spyOn(window, 'confirm').and.returnValues(false, true);
        mockDetailService.resetStatus.and.returnValue(of({ success: true } as never));
        component.confirmReset();
        expect(mockDetailService.resetStatus).not.toHaveBeenCalled();
        component.confirmReset();
        expect(mockDetailService.resetStatus).toHaveBeenCalledOnceWith('disk');
        expect(component.actionFailed).toBeFalse();
        expect(component.reloadFailed).toBeTrue();
        mockDetailService.resetStatus.and.returnValue(throwError(() => new Error('offline')));
        component.resetDeviceStatus();
        expect(component.actionFailed).toBeTrue();
    });

    it('keeps an open dialog working when the same drive reloads, but not when the drive changes', () => {
        component.ngOnInit();
        const load = (device_id: string) => dataSubject.next({ data: { device: { device_id, device_protocol: 'ATA' }, smart_results: [] }, metadata: {} });
        load('disk');
        component.reloadFailed = true;
        const closed = new Subject<void>();
        mockDialog.open.and.returnValue({ componentInstance: { changed: true }, afterClosed: () => closed } as never);
        const reload = new Subject<never>();
        mockDetailService.getData.and.returnValue(reload);

        component.openSettingsDialog();
        load('disk');
        expect(component.reloadFailed).toBeFalse();
        closed.next();
        expect(mockDetailService.getData).toHaveBeenCalledOnceWith('disk');

        component.reloadDetails();
        expect(reload.observers.length).withContext('a newer reload replaces the older one').toBe(1);

        component.openSettingsDialog();
        load('other');
        closed.next();
        expect(mockDetailService.getData).toHaveBeenCalledTimes(2);
        expect(reload.observed).toBeFalse();
    });

    it('retries only unavailable reports', () => {
        component.device.device_id = 'disk';
        component.retryReports();
        expect(mockDetailService.getReplacementRisk).not.toHaveBeenCalled();
        component.testsError = true;
        component.errorLogError = true;
        component.benchmarkError = true;
        component.riskError = true;
        component.retryReports();
        expect(mockDetailService.getReplacementRisk).toHaveBeenCalled();
        expect(mockDetailService.getSelfTestData).toHaveBeenCalled();
        expect(mockDetailService.getErrorLog).toHaveBeenCalled();
        expect(mockDetailService.getPerformanceData).toHaveBeenCalled();
    });

    describe('displayedStatus', () => {
        const withThreshold = (status_threshold: number): void => {
            component.config = { ...component.config, metrics: { status_threshold } } as AppConfig;
        };

        beforeEach(() => {
            component.config = { metrics: { status_threshold: 3 } } as AppConfig;
            component.smart_results = [{ date: '2026-01-01' }] as SmartModel[];
        });

        it('keeps a failure even when reports have expired', () => {
            component.device = { device_status: 1 } as DeviceModel;
            component.smart_results = [];
            expect(component.displayedStatus).toBe('failed');
        });

        it('shows passed for a passing drive', () => {
            component.device = { device_status: 0 } as DeviceModel;
            expect(component.displayedStatus).toBe('passed');
        });

        it('shows failed for a failing drive with the both threshold', () => {
            component.device = { device_status: 2 } as DeviceModel;
            expect(component.displayedStatus).toBe('failed');
        });

        it('shows passed when the threshold hides the failure', () => {
            component.device = { device_status: 2 } as DeviceModel;
            withThreshold(1);
            expect(component.displayedStatus).toBe('passed');
        });

        it('shows failed for a forced failure on a passing drive', () => {
            component.device = { device_status: 0, has_forced_failure: true } as DeviceModel;
            expect(component.displayedStatus).toBe('failed');
        });

        it('shows unknown without SMART results', () => {
            component.device = { device_status: 0 } as DeviceModel;
            component.smart_results = null as any;
            expect(component.displayedStatus).toBe('unknown');
        });
    });

    describe('selfTestStatusLabel', () => {
        it('should return Passed for successful self-tests', () => {
            const selfTest = { status_passed: true } as DeviceSelfTestModel;
            expect(component.selfTestStatusLabel(selfTest)).toBe('Passed');
        });

        it('should return Attention for non-passing self-tests', () => {
            const selfTest = { status_passed: false } as DeviceSelfTestModel;
            expect(component.selfTestStatusLabel(selfTest)).toBe('Attention');
        });
    });

    describe('getSSDPercentageUsed', () => {
        it('should return null when smart_results is empty', () => {
            component.smart_results = [];
            expect(component.getSSDPercentageUsed()).toBeNull();
        });

        it('should return null when smart_results is null', () => {
            component.smart_results = null as any;
            expect(component.getSSDPercentageUsed()).toBeNull();
        });

        it('should return null when attrs is missing', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {},
                } as SmartModel,
            ];
            expect(component.getSSDPercentageUsed()).toBeNull();
        });

        it('should return null when attrs is null', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: null as any,
                } as SmartModel,
            ];
            expect(component.getSSDPercentageUsed()).toBeNull();
        });

        it('should return percentage_used value for NVMe drives', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'NVMe',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        percentage_used: {
                            attribute_id: 'percentage_used',
                            value: 25,
                            raw_value: undefined,
                            thresh: 100,
                            transformed_value: 25,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDPercentageUsed()).toBe(25);
        });

        it('should return devstat_7_8 raw_value for ATA drives when raw_value is available', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        devstat_7_8: {
                            attribute_id: 'devstat_7_8',
                            value: 50,
                            raw_value: 42,
                            thresh: 100,
                            transformed_value: 42,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDPercentageUsed()).toBe(42);
        });

        it('should fallback to value when raw_value is undefined for devstat_7_8', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        devstat_7_8: {
                            attribute_id: 'devstat_7_8',
                            value: 50,
                            raw_value: undefined,
                            thresh: 100,
                            transformed_value: 50,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDPercentageUsed()).toBe(50);
        });

        it('should prioritize percentage_used over devstat_7_8 when both are present', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'NVMe',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        percentage_used: {
                            attribute_id: 'percentage_used',
                            value: 30,
                            raw_value: undefined,
                            thresh: 100,
                            transformed_value: 30,
                            status: 0,
                        } as SmartAttributeModel,
                        devstat_7_8: {
                            attribute_id: 'devstat_7_8',
                            value: 50,
                            raw_value: 42,
                            thresh: 100,
                            transformed_value: 42,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDPercentageUsed()).toBe(30);
        });

        it('should handle zero values correctly', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'NVMe',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        percentage_used: {
                            attribute_id: 'percentage_used',
                            value: 0,
                            raw_value: undefined,
                            thresh: 100,
                            transformed_value: 0,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDPercentageUsed()).toBe(0);
        });
    });

    describe('getSSDWearoutValue', () => {
        it('should return null when smart_results is empty', () => {
            component.smart_results = [];
            expect(component.getSSDWearoutValue()).toBeNull();
        });

        it('should return null when smart_results is null', () => {
            component.smart_results = null as any;
            expect(component.getSSDWearoutValue()).toBeNull();
        });

        it('should return null when attrs is missing', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {},
                } as SmartModel,
            ];
            expect(component.getSSDWearoutValue()).toBeNull();
        });

        it('should return null when attrs is null', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: null as any,
                } as SmartModel,
            ];
            expect(component.getSSDWearoutValue()).toBeNull();
        });

        it('should return attribute 177 value (Samsung/Crucial)', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        '177': {
                            attribute_id: 177,
                            value: 95,
                            thresh: 10,
                            transformed_value: 95,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDWearoutValue()).toBe(95);
        });

        it('should return attribute 233 value (Intel) when 177 is not available', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        '233': {
                            attribute_id: 233,
                            value: 87,
                            thresh: 1,
                            transformed_value: 87,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDWearoutValue()).toBe(87);
        });

        it('should prioritize 177 over 233 when both are available', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        '177': {
                            attribute_id: 177,
                            value: 95,
                            thresh: 10,
                            transformed_value: 95,
                            status: 0,
                        } as SmartAttributeModel,
                        '233': {
                            attribute_id: 233,
                            value: 87,
                            thresh: 1,
                            transformed_value: 87,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDWearoutValue()).toBe(95);
        });

        it('should check all fallback attributes in correct order (177, 233, 231, 232)', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        '231': {
                            attribute_id: 231,
                            value: 80,
                            thresh: 10,
                            transformed_value: 80,
                            status: 0,
                        } as SmartAttributeModel,
                        '232': {
                            attribute_id: 232,
                            value: 75,
                            thresh: 0,
                            transformed_value: 75,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            // Should return 231 (Life Left) before 232 (Endurance Remaining)
            expect(component.getSSDWearoutValue()).toBe(80);
        });

        it('should return 232 when only 232 is available', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        '232': {
                            attribute_id: 232,
                            value: 75,
                            thresh: 0,
                            transformed_value: 75,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDWearoutValue()).toBe(75);
        });

        it('should handle zero values correctly', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        '177': {
                            attribute_id: 177,
                            value: 0,
                            thresh: 10,
                            transformed_value: 0,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDWearoutValue()).toBe(0);
        });

        it('should handle low values correctly (near end of life)', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        '233': {
                            attribute_id: 233,
                            value: 1,
                            thresh: 1,
                            transformed_value: 1,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];
            expect(component.getSSDWearoutValue()).toBe(1);
        });
    });

    describe('Integration: Priority between Percentage Used and Wearout Health', () => {
        it('should return percentage_used when both percentage_used and wearout attributes exist', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'NVMe',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        percentage_used: {
                            attribute_id: 'percentage_used',
                            value: 25,
                            raw_value: undefined,
                            thresh: 100,
                            transformed_value: 25,
                            status: 0,
                        } as SmartAttributeModel,
                        '177': {
                            attribute_id: 177,
                            value: 95,
                            thresh: 10,
                            transformed_value: 95,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];

            // Both methods should work independently
            expect(component.getSSDPercentageUsed()).toBe(25);
            expect(component.getSSDWearoutValue()).toBe(95);

            // In the template, percentage_used takes priority
            // This is handled by the @if/@else if logic in the template
        });

        it('should return devstat_7_8 when both devstat_7_8 and wearout attributes exist', () => {
            component.smart_results = [
                {
                    date: '2024-01-01T00:00:00Z',
                    device_wwn: 'test-wwn',
                    device_protocol: 'ATA',
                    temp: 40,
                    power_on_hours: 1000,
                    power_cycle_count: 10,
                    attrs: {
                        devstat_7_8: {
                            attribute_id: 'devstat_7_8',
                            value: 50,
                            raw_value: 42,
                            thresh: 100,
                            transformed_value: 42,
                            status: 0,
                        } as SmartAttributeModel,
                        '233': {
                            attribute_id: 233,
                            value: 87,
                            thresh: 1,
                            transformed_value: 87,
                            status: 0,
                        } as SmartAttributeModel,
                    },
                } as SmartModel,
            ];

            expect(component.getSSDPercentageUsed()).toBe(42);
            expect(component.getSSDWearoutValue()).toBe(87);
        });
    });

    describe('ATA attribute presentation', () => {
        const erase = { attribute_id: 173, name: 'Erase_Count', value: 100, raw_value: 226692420, raw_string: '0 3459 3396' } as SmartAttributeModel;
        const generic = { display_name: 'Good Block Count', display_type: 'raw', critical: true, ideal: 'high', description: 'Good blocks' };

        beforeEach(() => {
            component.metadata = {
                5: { ...generic, display_name: 'Reallocated Sectors Count', description: 'Reallocated sectors', ideal: 'low' },
                173: { ...generic, display_name: 'SSD Wear Leveling Count', display_type: 'normalized' },
                187: { ...generic, display_name: 'Reported Uncorrectable Errors', description: 'Errors unrecoverable by hardware ECC', ideal: 'low' },
                194: { ...generic, display_name: 'Temperature', display_type: 'transformed' },
                235: generic,
            };
            component.displayMode = 'raw';
        });

        it('prefers the reported label and omits conflicting ID-based annotations without changing status', () => {
            const attr = { ...erase, attribute_id: 235, name: 'Later_Bad_Block', failure_rate: 0.25, status: 1 };
            expect(component.getAttributeName(attr)).toBe('Later Bad Block');
            expect(component.getAttributeDescription(attr)).toBe('');
            expect(component.getAttributeIdeal(attr)).toBe('');
            expect(component.getAttributeCritical(attr)).toBeFalse();
            expect(component.getAttributeValueType(attr)).toBe('');
            expect(component.getAttributeWorst({ ...attr, worst: 10 })).toBe('');
            expect(component.getAttributeThreshold({ ...attr, thresh: 5 })).toBe('');
            component.displayMode = 'scrutiny';
            expect(component.getAttributeValueType(attr)).toBe('');
            expect(component.getAttributeFailureRate(attr)).toBeUndefined();
            component.ngAfterViewInit();
            expect(component.smartAttributeDataSource.sortingDataAccessor(attr, 'failure')).toBe(0.25);
            component.config = { time_format: '24' } as AppConfig;
            component.onlyCritical = true;
            const sample = { date: '2026-09-20T00:00:00Z', attrs: { 235: attr } } as unknown as SmartModel;
            expect(component['_generateSmartAttributeTableDataSource']([sample])[0].status).toBe(1);
        });

        it('keeps equivalent Scrutiny labels and metadata in every view without changing the reported name', () => {
            const labels = [
                [1, 'Raw_Read_Error_Rate', 'Read Error Rate'],
                [3, 'Spin_Up_Time', 'Spin-Up Time'],
                [5, 'Reallocated_Sector_Ct', 'Reallocated Sectors Count'],
                [5, 'Retired_Block_Count', 'Reallocated Sectors Count'],
                [5, 'Reallocated_Block_Count', 'Reallocated Sectors Count'],
                [5, 'Reallocate_NAND_Blk_Cnt', 'Reallocated Sectors Count'],
                [9, 'Power_On_Hours', 'Power-On Hours'],
                [11, 'Calibration_Retry_Count', 'Recalibration Retries or Calibration Retry Count'],
                [183, 'Runtime_Bad_Block', 'SATA Downshift Error Count or Runtime Bad Block'],
                [184, 'End-to-End_Error_Count', 'End-to-End error'],
                [187, 'Uncorrectable_Error_Cnt', 'Reported Uncorrectable Errors'],
                [187, 'Reported_Uncorr_Errors', 'Reported Uncorrectable Errors'],
                [187, 'Reported_UE_Counts', 'Reported Uncorrectable Errors'],
                [188, 'Command_Timeouts', 'Command Timeout'],
                [192, 'Power-Off_Retract_Count', 'Power-off Retract Count'],
                [197, 'Current_Pending_Sector', 'Current Pending Sector Count'],
                [197, 'Pending_Sector_Count', 'Current Pending Sector Count'],
                [197, 'Current_Pending_ECC_Cnt', 'Current Pending Sector Count'],
                [198, 'Offline_Uncorrectable', '(Offline) Uncorrectable Sector Count'],
                [198, 'Uncorrectable_Sector_Ct', '(Offline) Uncorrectable Sector Count'],
                [199, 'UDMA_CRC_Error_Count', 'UltraDMA CRC Error Count'],
                [254, 'Free_Fall_Sensor', 'Free Fall Protection'],
            ] as const;
            for (const [id, name, displayName] of labels) {
                component.metadata[id] = { ...generic, display_name: displayName };
                const attr = { ...erase, attribute_id: id, name, failure_rate: 0.25 };
                for (const mode of ['scrutiny', 'raw', 'normalized'] as const) {
                    component.displayMode = mode;
                    expect(component.getAttributeName(attr)).toBe(displayName);
                    expect(component.getAttributeCritical(attr)).withContext(name).toBeTrue();
                    expect(component.getAttributeDescription(attr)).withContext(name).toBe(generic.description);
                    expect(component.getAttributeIdeal(attr)).withContext(name).toBe(generic.ideal);
                    expect(component.getAttributeFailureRate(attr)).withContext(name).toBe(0.25);
                    expect(attr.name).toBe(name);
                }
            }
        });

        it('does not infer equivalence from shared words or partial aliases', () => {
            const attr = { ...erase, attribute_id: 5, name: 'Pending_Reallocated_Sector_Ct' };
            expect(component.getAttributeName(attr)).toBe('Pending Reallocated Sector Ct');
            expect(component.getAttributeDescription(attr)).toBe('');
            expect(component.getAttributeCritical(attr)).toBeFalse();
        });

        it('spaces vendor names without changing acronyms or the stored smartctl name', () => {
            const labels = [
                [7, 'Seek_Error_Rate', 'Seek Error Rate'],
                [8, 'Seek_Time_Performance', 'Seek Time Performance'],
                [10, 'Spin_Retry_Count', 'Spin Retry Count'],
                [168, 'SATA_PHY_Error_Count', 'SATA PHY Error Count'],
                [169, 'Unknown_Innodisk_Attr', 'Unknown Innodisk Attr'],
                [170, 'Bad_Block_Count', 'Bad Block Count'],
                [173, 'Erase_Count', 'Erase Count'],
                [175, 'Bad_Cluster_Table_Count', 'Bad Cluster Table Count'],
                [176, 'Uncorr_RECORD_Count', 'Uncorr RECORD Count'],
                [225, 'Unknown_Innodisk_Attr', 'Unknown Innodisk Attr'],
                [229, 'Flash_ID', 'Flash ID'],
                [235, 'Later_Bad_Block', 'Later Bad Block'],
                [236, 'Unstable_Power_Count', 'Unstable Power Count'],
                [240, 'Write_Head', 'Write Head'],
            ] as const;
            for (const [id, name, expected] of labels) {
                const attr = { ...erase, attribute_id: id, name };
                expect(component.getAttributeName(attr)).toBe(expected);
                expect(attr.name).toBe(name);
            }
        });

        it('displays packed and hexadecimal strings but sorts and charts numeric samples including older data', () => {
            component.config = { time_format: '24' } as AppConfig;
            component.onlyCritical = false;
            component.ngAfterViewInit();
            const results = [
                { date: '2026-09-20T00:00:00Z', attrs: { 173: { ...erase } } },
                { date: '2026-09-19T00:00:00Z', attrs: { 173: { attribute_id: 173, value: 99, raw_value: 42 } } },
            ] as unknown as SmartModel[];
            const [row] = component['_generateSmartAttributeTableDataSource'](results);
            expect(component.getAttributeName(row)).toBe('Erase Count');
            expect(row.name).toBe('Erase_Count');
            expect(component.getDisplayValue(row)).toBe('0 3459 3396');
            expect(component.smartAttributeDataSource.sortingDataAccessor(row, 'value')).toBe(row.value);
            expect(row.chartData[0].data.map((point) => point.y)).toEqual([42, 226692420]);
            expect(row.raw_value).toBe(226692420);
            const hex = { ...erase, attribute_id: 229, name: 'Flash_ID', raw_string: '0x0000ABCD', raw_value: 43981 };
            expect(component.getDisplayValue(hex)).toBe('0x0000ABCD');
            expect(component.getAttributeValue(hex)).toBe(43981);
        });

        it('keeps matching HDD metadata and falls back for legacy names and empty raw strings', () => {
            const hdd = { ...erase, attribute_id: 5, name: 'Reallocated_Sector_Ct', raw_value: 0, raw_string: undefined };
            expect(component.getAttributeName(hdd)).toBe('Reallocated Sectors Count');
            expect(component.getAttributeDescription(hdd)).toBe('Reallocated sectors');
            expect(component.getAttributeCritical(hdd)).toBeTrue();
            expect(component.getAttributeIdeal(hdd)).toBe('low');
            expect(component.getDisplayValue(hdd)).toBe(0);
            expect(component.getDisplayValue({ ...hdd, raw_string: '  ' })).toBe(0);
            for (const name of [undefined, '', '  ', 'Unknown', 'Unknown_Attribute']) {
                expect(component.getAttributeName({ ...hdd, name })).toBe('Reallocated Sectors Count');
            }
            expect(component.getAttributeName({ ...hdd, attribute_id: 250, name: undefined })).toBe('Unknown Attribute Name');
        });

        it('preserves the metadata for Reported_Uncorrect from the SAT fixture', () => {
            const attr = { ...erase, attribute_id: 187, name: 'Reported_Uncorrect', failure_rate: 0.25 };
            expect(component.getAttributeName(attr)).toBe('Reported Uncorrectable Errors');
            expect(component.getAttributeCritical(attr)).toBeTrue();
            expect(component.getAttributeDescription(attr)).toBe('Errors unrecoverable by hardware ECC');
            expect(component.getAttributeIdeal(attr)).toBe('low');
            expect(component.getAttributeFailureRate(attr)).toBe(0.25);
        });

        it('uses the existing label and annotations for smartctl drive-type placeholders', () => {
            for (const name of ['Unknown_SSD_Attribute', 'Unknown_HDD_Attribute']) {
                const attr = { ...erase, attribute_id: 5, name, failure_rate: 0.25 };
                expect(component.getAttributeName(attr)).toBe('Reallocated Sectors Count');
                expect(component.getAttributeDescription(attr)).toBe('Reallocated sectors');
                expect(component.getAttributeCritical(attr)).toBeTrue();
                expect(component.getAttributeIdeal(attr)).toBe('low');
                expect(component.getAttributeFailureRate(attr)).toBe(0.25);
                expect(attr.name).toBe(name);
            }
            expect(component.getAttributeName({ ...erase, name: 'Unknown_Innodisk_Attr' })).toBe('Unknown Innodisk Attr');
        });

        it('shows formatted Raw temperature while charting degrees and retaining the original sort key', () => {
            component.config = { time_format: '24' } as AppConfig;
            component.onlyCritical = false;
            component.ngAfterViewInit();
            const temp = { ...erase, attribute_id: 194, name: 'Temperature_Celsius', value: 51, raw_value: 163210330144, raw_string: '32 (Min/Max 24/38)', transformed_value: 32 };
            const sample = { date: '2026-09-20T00:00:00Z', attrs: { 194: temp } } as unknown as SmartModel;
            const [row] = component['_generateSmartAttributeTableDataSource']([sample]);
            expect(component.getDisplayValue(row)).toBe('32 (Min/Max 24/38)');
            expect(component.getDisplayValue({ ...row, raw_string: undefined })).toBe(163210330144);
            expect(row.chartData[0].data[0].y).toBe(32);
            expect(component.smartAttributeDataSource.sortingDataAccessor(row, 'value')).toBe(51);
            expect(component.getAttributeValueType(row)).toBe('raw');
        });

        it('labels power-on time and temperature by the converted unit whatever smartctl calls them', () => {
            component.metadata[9] = { ...generic, display_name: 'Power-On Hours', display_type: 'transformed' };
            const labels = [
                [9, 'Power_On_Minutes', 'Power-On Hours'],
                [9, 'Power_On_Half_Minutes', 'Power-On Hours'],
                [9, 'Power_On_Seconds', 'Power-On Hours'],
                [9, 'Power_On_Hours_and_Msec', 'Power-On Hours'],
                [194, 'Temperature_Internal', 'Temperature'],
                [194, 'Drive_Temperature', 'Temperature'],
                [194, 'Device_Temperature', 'Temperature'],
            ] as const;
            for (const [id, name, displayName] of labels) {
                const attr = { ...erase, attribute_id: id, name, raw_value: 103805, raw_string: '1730h+05m', transformed_value: 1730 };
                for (const mode of ['normalized', 'scrutiny'] as const) {
                    component.displayMode = mode;
                    expect(component.getAttributeName(attr)).withContext(name).toBe(displayName);
                    expect(component.getDisplayValue(attr)).withContext(name).toBe(1730);
                    expect(component.getAttributeValueType(attr)).withContext(name).toBe('transformed');
                }
                component.displayMode = 'raw';
                expect(component.getDisplayValue(attr)).toBe('1730h+05m');
            }
        });

        it('does not convert an unrelated counter that shares the ID of a converted attribute', () => {
            component.metadata[9] = { ...generic, display_name: 'Power-On Hours', display_type: 'transformed' };
            component.metadata[188] = { ...generic, display_name: 'Command Timeout', display_type: 'transformed' };
            const labels = [
                [9, 'Proprietary_9', 'Proprietary 9'],
                [188, 'Vendor_Counter', 'Vendor Counter'],
                [194, 'Temperature_Celsius_x10', 'Temperature Celsius x10'],
            ] as const;
            for (const [id, name, displayName] of labels) {
                const attr = { ...erase, attribute_id: id, name, raw_value: 325, raw_string: undefined, transformed_value: 69 };
                expect(component.getAttributeName(attr)).toBe(displayName);
                for (const [mode, expected] of [
                    ['scrutiny', 325],
                    ['raw', 325],
                    ['normalized', 100],
                ] as const) {
                    component.displayMode = mode;
                    expect(component.getDisplayValue(attr)).withContext(`${name} ${mode}`).toBe(expected);
                    expect(component.getAttributeValue(attr)).withContext(`${name} ${mode} chart`).toBe(expected);
                }
            }
        });

        it('shows a converted value of zero instead of the normalized value', () => {
            component.metadata[188] = { ...generic, display_name: 'Command Timeout', display_type: 'transformed' };
            const attr = { ...erase, attribute_id: 188, name: 'Command_Timeout', raw_value: 0, raw_string: '0', transformed_value: 0 };
            for (const mode of ['normalized', 'scrutiny', 'raw'] as const) {
                component.displayMode = mode;
                expect(component.getAttributeValue(attr)).withContext(mode).toBe(0);
            }
            component.displayMode = 'scrutiny';
            // Samples stored before an ID was converted also carry 0, but with a raw value.
            component.metadata[9] = { ...generic, display_name: 'Power-On Hours', display_type: 'transformed' };
            expect(component.getAttributeValue({ ...attr, attribute_id: 9, name: 'Power_On_Hours', raw_value: 41579 })).toBe(100);
        });

        it('keeps transformed values outside Raw and handles device statistics and other protocols', () => {
            const temp = { ...erase, attribute_id: 194, name: 'Temperature_Celsius', raw_string: '32 (Min/Max 20/47)', transformed_value: 32 };
            expect(component.getDisplayValue({ ...erase, attribute_id: 'devstat_7_8', raw_string: undefined, raw_value: undefined })).toBe(100);
            for (const mode of ['normalized', 'scrutiny'] as const) {
                component.displayMode = mode;
                expect(component.getDisplayValue(temp)).toBe(32);
                expect(component.getAttributeValueType(temp)).toBe('transformed');
                expect(component.getDisplayValue(erase)).toBe(100);
                expect(component.getRawDisplayValue(erase)).toBe('0 3459 3396');
            }
            component.device = { device_protocol: 'NVMe' } as DeviceModel;
            component.displayMode = 'raw';
            expect(component.getDisplayValue(erase)).toBe(100);
            expect(component.getAttributeName(erase)).toBe('SSD Wear Leveling Count');
            const unknown = { ...erase, attribute_id: 'other', failure_rate: 0.1 };
            expect(component.getAttributeDescription(unknown)).toBe('Unknown');
            expect(component.getAttributeFailureRate(unknown)).toBe(0.1);
        });
    });

    describe('SMART attribute history with missing samples (#871)', () => {
        const sample = (date: string, attrs: { [id: string]: Partial<SmartAttributeModel> }): SmartModel => ({ date, attrs }) as unknown as SmartModel;

        beforeEach(() => {
            component.config = { time_format: '24' } as AppConfig;
            component.metadata = {};
            component.onlyCritical = false;
        });

        it('builds the table when an older sample lacks an attribute the latest sample has', () => {
            const results = [
                sample('2026-09-20T00:00:00Z', {
                    '5': { attribute_id: 5, value: 100, thresh: 10, status: 0 },
                    devstat_7_8: { attribute_id: 'devstat_7_8', value: 98, thresh: -1, status: 0 },
                }),
                sample('2026-09-19T00:00:00Z', { '5': { attribute_id: 5, value: 100, thresh: 10, status: 0 } }),
                sample('2026-09-18T00:00:00Z', {}),
            ];

            const rows = component['_generateSmartAttributeTableDataSource'](results);

            expect(rows.length).toBe(2);
            const history = (id: string) => rows.find((r) => `${r.attribute_id}` === id).chartData[0].data;
            expect(history('5').length).toBe(2);
            expect(history('devstat_7_8').length).toBe(1);
        });
    });

    describe('override scoping', () => {
        const attr = { attribute_id: 183 } as SmartAttributeModel;

        beforeEach(() => {
            component.device = { device_protocol: 'ATA', device_id: 'dev-a', wwn: '0x5002538844584d30' } as DeviceModel;
            mockOverrideService.saveOverride.and.returnValue(of({ protocol: 'ATA', attribute_id: '183' }));
            spyOn<any>(component, '_refreshAfterOverrideChange');
        });

        // A WWN can be shared by more than one device, and the server refuses to resolve
        // an acknowledgement by a shared WWN (#939), so every action is scoped by device_id.
        it('scopes acknowledge, ignore and force_status by device_id, not wwn', () => {
            component.acknowledgeAttribute(attr);
            component.ignoreAttribute(attr);
            component.forcePassedAttribute(attr);

            expect(mockOverrideService.saveOverride).toHaveBeenCalledTimes(3);
            for (const call of mockOverrideService.saveOverride.calls.all()) {
                const sent = call.args[0];
                expect(sent.device_id).toBe('dev-a');
                expect(sent.wwn).toBeUndefined();
            }
        });

        it('prefers a device_id override over a legacy wwn one over a global one', () => {
            const global: AttributeOverride = { id: 1, protocol: 'ATA', attribute_id: '183', action: 'ignore' };
            const legacy: AttributeOverride = { id: 2, protocol: 'ATA', attribute_id: '183', wwn: '0x5002538844584d30', action: 'ignore' };
            const own: AttributeOverride = { id: 3, protocol: 'ATA', attribute_id: '183', device_id: 'dev-a', action: 'acknowledge', pinned_value: 1 };
            const build = (overrides: AttributeOverride[]) => {
                component.activeOverrides = overrides;
                component['_buildOverrideMap']();
                return component.getOverrideForAttribute(183)?.id;
            };

            expect(build([own, legacy, global])).toBe(3);
            expect(build([global, legacy])).toBe(2);
            expect(build([global])).toBe(1);
        });

        it('ignores an override scoped to another device that shares the wwn', () => {
            component.activeOverrides = [{ id: 4, protocol: 'ATA', attribute_id: '183', device_id: 'dev-b', action: 'acknowledge', pinned_value: 1 }];
            component['_buildOverrideMap']();

            expect(component.getOverrideForAttribute(183)).toBeNull();
        });
    });

    describe('filesystems', () => {
        const filesystem = (mountPoint: string, backingDevices?: string[], usedPercent = 10) =>
            ({
                host_id: 'atlas',
                mount_point: mountPoint,
                source_device: '/dev/sda1',
                filesystem_type: 'ext4',
                total_bytes: 100,
                used_bytes: 60,
                available_bytes: 40,
                used_percent: usedPercent,
                updated_at: '',
                backing_devices: backingDevices,
            }) as never;

        it('names the other drives a filesystem spans, never this one', () => {
            component.device = { device_name: 'sda' } as DeviceModel;

            expect(component.filesystemSharedWith(filesystem('/array', ['sda', 'sdb', 'sdc']))).toEqual(['sdb', 'sdc']);
            expect(component.filesystemSharedWith(filesystem('/', ['sda']))).toEqual([]);
            expect(component.filesystemSharedWith(filesystem('/', undefined))).toEqual([]);
        });

        it('reports the collector reason when the host mounts could not be read', () => {
            component.filesystemStatus = {
                host_id: 'atlas',
                status: 'unavailable',
                reason: 'collector could not inspect eligible host mounts',
                filesystem_count: 0,
                updated_at: '',
            };

            expect(component.filesystemEmptyMessage()).toBe('collector could not inspect eligible host mounts');
        });

        it('falls back to a generic reason when the collector gave none', () => {
            component.filesystemStatus = { host_id: 'atlas', status: 'unavailable', filesystem_count: 0, updated_at: '' };

            expect(component.filesystemEmptyMessage()).toContain('could not inspect');
        });

        it('names the host id mismatch when the collector reports for other hosts only', () => {
            component.device = { host_id: '' } as DeviceModel;
            component.filesystemStatus = null;
            component.filesystemCollectorReporting = true;

            const message = component.filesystemEmptyMessage();
            expect(message).toContain('other hosts');
            expect(message).toContain('COLLECTOR_HOST_ID');
        });

        it('quotes the host id in the mismatch message when the drive has one', () => {
            component.device = { host_id: 'atlas' } as DeviceModel;
            component.filesystemStatus = null;
            component.filesystemCollectorReporting = true;

            expect(component.filesystemEmptyMessage()).toContain('"atlas"');
        });

        it('names every cause when the host reported but this drive has nothing attributed', () => {
            component.filesystemStatus = { host_id: 'atlas', status: 'available', filesystem_count: 3, updated_at: '' };

            const message = component.filesystemEmptyMessage();
            expect(message).toContain('backing devices');
            expect(message).toContain('sysfs');
            expect(message).toContain('host id');
        });

        it('colours the usage bar by how full the filesystem is', () => {
            expect(component.filesystemUsageClass(filesystem('/', ['sda'], 10))).toBe('bg-green-500');
            expect(component.filesystemUsageClass(filesystem('/', ['sda'], 85))).toBe('bg-yellow-500');
            expect(component.filesystemUsageClass(filesystem('/', ['sda'], 95))).toBe('bg-red-500');
        });
    });

    describe('overrideDescription', () => {
        it('names the pinned value for an acknowledge override', () => {
            expect(component.overrideDescription({ protocol: 'NVMe', attribute_id: 'media_errors', action: 'acknowledge', pinned_value: 3 })).toBe('Acknowledged at 3');
        });

        it('distinguishes acknowledge from the permanent force_status override', () => {
            expect(component.overrideDescription({ protocol: 'NVMe', attribute_id: 'media_errors', action: 'force_status', status: 'passed' })).toBe('Forced passed');
            expect(component.overrideDescription({ protocol: 'NVMe', attribute_id: 'media_errors', action: 'ignore' })).toBe('Ignored');
        });
    });

    describe('performance charts', () => {
        it('do not print raw values on the points', async () => {
            const sample = {
                seq_read_bw_bytes: 3e9,
                seq_write_bw_bytes: 2e9,
                rand_read_iops: 4e5,
                rand_write_iops: 3e5,
                rand_read_lat_ns_avg: 8e4,
                rand_read_lat_ns_p95: 12e4,
                rand_read_lat_ns_p99: 2e5,
            } as PerformanceModel;
            const history = ['2026-12-19', '2026-12-20', '2026-12-21'].map((date) => ({ ...sample, date: `${date}T08:00:00Z` }));
            mockDetailService.getPerformanceData.and.returnValue(of({ success: true, data: { history, baseline: null } }));

            component.ngOnInit();
            dataSubject.next({
                data: {
                    device: { device_id: 'device-1', device_protocol: 'NVMe', smart_display_mode: 'scrutiny' },
                    smart_results: [],
                },
                metadata: {},
            });
            fixture.detectChanges();
            const element: HTMLElement = fixture.nativeElement;
            const charts = Array.from(element.querySelectorAll('apx-chart'));
            expect(charts).toHaveSize(3);
            await waitFor(() => charts.every((chart) => chart.querySelector('.apexcharts-area')));

            expect(element.querySelectorAll('.apexcharts-datalabel')).toHaveSize(0);
        });
    });
});
