import { MAT_DIALOG_DATA } from '@angular/material/dialog';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatIconTestingModule } from '@angular/material/icon/testing';
import { HttpClient } from '@angular/common/http';
import { BehaviorSubject, of, throwError } from 'rxjs';
import { DashboardSettingsComponent } from './dashboard-settings.component';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { AttributeOverrideService } from 'app/core/config/attribute-override.service';
import { DashboardService } from 'app/modules/dashboard/dashboard.service';
import { NotifyUrlService } from 'app/core/config/notify-url.service';
import { AppConfig, appConfig, DashboardSort, DEFAULT_TEMPERATURE_THRESHOLD_CELSIUS, DEFAULT_TEMPERATURE_DURATION_MINUTES } from 'app/core/config/app.config';

describe('DashboardSettingsComponent', () => {
    let component: DashboardSettingsComponent;
    let fixture: ComponentFixture<DashboardSettingsComponent>;
    let configService: { config$: BehaviorSubject<AppConfig>; config?: AppConfig };

    beforeEach(async () => {
        configService = { config$: new BehaviorSubject<AppConfig>(structuredClone(appConfig)) };
        TestBed.configureTestingModule({
            imports: [DashboardSettingsComponent, MatIconTestingModule],
            providers: [
                { provide: ScrutinyConfigService, useValue: configService },
                { provide: AttributeOverrideService, useValue: {} },
                { provide: DashboardService, useValue: { getSummaryData: jasmine.createSpy().and.returnValue(of({})) } },
                { provide: NotifyUrlService, useValue: {} },
                { provide: HttpClient, useValue: {} },
            ],
        });
        fixture = TestBed.createComponent(DashboardSettingsComponent);
        component = fixture.componentInstance;
        spyOn(component, 'loadOverrides');
        spyOn(component, 'loadNotifyUrls');
        fixture.detectChanges();
        await fixture.whenStable();
    });

    it('uses distinct active hosts without a dashboard page and preserves the hidden page size', () => {
        const summary = {
            first: { device: { host_id: 'nas' } },
            second: { device: { host_id: 'nas' } },
            third: { device: { host_id: 'backup', archived: true } },
        };
        const getSummaryData = TestBed.inject(DashboardService).getSummaryData as jasmine.Spy;
        getSummaryData.and.returnValue(of(summary));
        configService.config$.next({ ...appConfig, dashboard_host_page_size: 25 });
        component.loadOverrideDevices();
        fixture.detectChanges();
        expect(fixture.nativeElement.textContent).not.toContain('Hosts Per Page');
        component.saveSettings();
        expect(configService.config.dashboard_host_page_size).toBe(25);

        summary.third.device.archived = false;
        component.loadOverrideDevices();
        fixture.detectChanges();
        expect(fixture.nativeElement.textContent).toContain('Hosts Per Page');
    });

    it('shows Uptime Kuma values from the configuration without changing the saved ones', async () => {
        const metrics = { ...appConfig.metrics, uptime_kuma_enabled: false, uptime_kuma_push_url: 'https://kuma.example.com/api/push/saved' };
        const field = (label: string): HTMLElement =>
            Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('mat-form-field')).find((el) => el.querySelector('mat-label')?.textContent.trim() === label);
        const show = async (config: Partial<AppConfig>): Promise<void> => {
            configService.config$.next({ ...appConfig, ...config });
            fixture.changeDetectorRef.markForCheck();
            fixture.detectChanges();
            await fixture.whenStable();
            fixture.detectChanges();
        };

        await show({ metrics, uptime_kuma_config: { enabled: true, push_url_set: true } });
        expect(field('Uptime Kuma Push Monitor').textContent).toContain('Enabled');
        expect(field('Uptime Kuma Push Monitor').textContent).toContain('Set by the Scrutiny configuration');
        expect(field('Uptime Kuma Push Monitor').querySelector('mat-select').getAttribute('aria-disabled')).toBe('true');
        expect(field('Push URL').querySelector('input').disabled).toBeTrue();
        expect(field('Push URL').querySelector('input').value).toBe('Set by the Scrutiny configuration');
        component.saveSettings();
        expect(configService.config.metrics.uptime_kuma_enabled).toBeFalse();
        expect(configService.config.metrics.uptime_kuma_push_url).toBe(metrics.uptime_kuma_push_url);

        await show({ metrics: { ...metrics, uptime_kuma_enabled: true }, uptime_kuma_config: { enabled: false, push_url_set: false } });
        expect(field('Uptime Kuma Push Monitor').textContent).toContain('Disabled');
        expect(field('Push URL')).toBeUndefined();

        await show({ metrics: { ...metrics, uptime_kuma_enabled: true }, uptime_kuma_config: { enabled: null, push_url_set: false } });
        expect(field('Uptime Kuma Push Monitor').querySelector('mat-select').getAttribute('aria-disabled')).toBe('false');
        expect(field('Push URL').querySelector('input').disabled).toBeFalse();
        expect(field('Push URL').querySelector('input').value).toBe(metrics.uptime_kuma_push_url);
    });

    it('shows the active sort for saved values without a direction', async () => {
        const labels: Array<[DashboardSort, string]> = [
            ['status', 'Status (Failed First)'],
            ['title', 'Title (A-Z)'],
            ['age', 'Age (Newest First)'],
            ['capacity_desc', 'Capacity (Largest First)'],
        ];
        for (const [dashboard_sort, label] of labels) {
            configService.config$.next({ ...appConfig, dashboard_sort });
            fixture.changeDetectorRef.markForCheck();
            fixture.detectChanges();
            await fixture.whenStable();
            fixture.detectChanges();
            const field = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('mat-form-field')).find((el) =>
                el.querySelector('mat-label')?.textContent.includes('Sort By')
            );
            expect(field.querySelector('.mat-mdc-select-value').textContent.trim()).toBe(label);
        }
    });

    it('loads defaults and preserves an immediate duration', () => {
        expect(component.notifyOnTemperature).toBeFalse();
        expect(component.temperatureThresholdCelsius).toBe(55);
        expect(component.temperatureDurationMinutes).toBe(30);
        configService.config$.next({ ...appConfig, metrics: { ...appConfig.metrics, temperature_duration_minutes: 0 } });
        expect(component.temperatureDurationMinutes).toBe(0);
    });

    it('round-trips both units and switches units without changing Celsius', () => {
        component.temperatureThresholdDisplay = 60;
        expect(component.temperatureThresholdCelsius).toBe(60);
        component.setTemperatureUnit('fahrenheit');
        expect(component.temperatureThresholdDisplay).toBe(140);
        component.temperatureThresholdDisplay = 131;
        expect(component.temperatureThresholdCelsius).toBe(55);
        expect(component.temperatureThresholdMin).toBeCloseTo(33.8);
        expect(component.temperatureThresholdMax).toBe(302);
        component.setTemperatureUnit('celsius');
        expect(component.temperatureThresholdDisplay).toBe(55);
        expect(component.temperatureThresholdMin).toBe(1);
        expect(component.temperatureThresholdMax).toBe(150);
    });

    it('keeps boundary thresholds valid when switching units and leaves invalid values invalid', () => {
        component.notifyOnTemperature = true;
        for (const boundary of [component.temperatureThresholdMin, component.temperatureThresholdMax]) {
            component.temperatureThresholdDisplay = boundary;
            component.setTemperatureUnit('fahrenheit');
            expect(component.temperatureSettingsInvalid).toBeFalse();
            component.setTemperatureUnit('celsius');
            expect(component.temperatureThresholdDisplay).toBe(boundary);
            expect(component.temperatureSettingsInvalid).toBeFalse();
        }
        component.temperatureThresholdDisplay = 0.9;
        component.setTemperatureUnit('fahrenheit');
        component.setTemperatureUnit('celsius');
        expect(component.temperatureSettingsInvalid).toBeTrue();
    });

    it('rejects a filesystem usage threshold outside 0 to 100 and accepts the bounds', () => {
        for (const invalid of [null, -1, 101, 50.5]) {
            component.filesystemUsageThresholdPercent = invalid;
            expect(component.filesystemUsageThresholdInvalid).toBeTrue();
            expect(component.notificationSettingsInvalid).toBeTrue();
        }
        for (const valid of [0, 1, 100]) {
            component.filesystemUsageThresholdPercent = valid;
            expect(component.filesystemUsageThresholdInvalid).toBeFalse();
        }
    });

    it('saves whole auto-archive days from 0 to 3650', () => {
        for (const invalid of [null, -1, 3651, 1.5]) {
            component.autoArchiveStaleDays = invalid;
            expect(component.notificationSettingsInvalid).toBeTrue();
        }
        component.autoArchiveStaleDays = 30;
        expect(component.notificationSettingsInvalid).toBeFalse();
        component.saveSettings();
        expect(configService.config.metrics.auto_archive_stale_days).toBe(30);
    });

    it('saves a whole self-test age limit from 0 to 3650', () => {
        for (const invalid of [null, -1, 3651, 1.5]) {
            component.selfTestMaxAgeDays = invalid;
            expect(component.notificationSettingsInvalid).toBeTrue();
        }
        component.selfTestMaxAgeDays = 45;
        expect(component.notificationSettingsInvalid).toBeFalse();
        component.saveSettings();
        expect(configService.config.metrics.self_test_max_age_days).toBe(45);
    });

    it('shows a configured auto-archive time read-only and keeps the saved one', async () => {
        configService.config$.next({ ...appConfig, metrics: { ...appConfig.metrics, auto_archive_stale_days: 5 }, auto_archive_stale_days_config: 30 });
        fixture.changeDetectorRef.markForCheck();
        fixture.detectChanges();
        await fixture.whenStable();
        const field = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('mat-form-field')).find((el) => el.textContent.includes('Archive Silent Drives After'));
        expect(field.querySelector('input').value).toBe('30');
        expect(field.querySelector('input').disabled).toBeTrue();
        expect(field.querySelector('.mat-mdc-form-field-subscript-wrapper').textContent).toContain('Set by the Scrutiny configuration');
        component.saveSettings();
        expect(configService.config.metrics.auto_archive_stale_days).toBe(5);
    });

    it('saves Celsius and a zero duration', () => {
        component.notifyOnTemperature = true;
        component.setTemperatureUnit('fahrenheit');
        component.temperatureThresholdDisplay = 140;
        component.temperatureDurationMinutes = 0;
        component.saveSettings();
        expect(configService.config?.metrics?.notify_on_temperature).toBeTrue();
        expect(configService.config?.metrics?.temperature_threshold_celsius).toBe(60);
        expect(configService.config?.metrics?.temperature_duration_minutes).toBe(0);
    });

    it('rejects empty and out-of-range thresholds while enabled', () => {
        component.notifyOnTemperature = true;
        for (const invalid of [null, NaN, Infinity, 0, 0.9, 150.1, 151]) {
            component.temperatureThresholdDisplay = invalid;
            component.normalizeTemperatureThreshold();
            expect(component.temperatureSettingsInvalid).toBeTrue();
            component.saveSettings();
            expect(configService.config).toBeUndefined();
        }
        component.notifyOnTemperature = false;
        expect(component.temperatureSettingsInvalid).toBeFalse();
    });

    it('rejects invalid durations', () => {
        component.notifyOnTemperature = true;
        for (const invalid of [null, -1, 0.5, Infinity, 153722868]) {
            component.temperatureDurationMinutes = invalid;
            expect(component.temperatureSettingsInvalid).toBeTrue();
        }
    });

    it('uses valid defaults for invalid hidden values when notifications are disabled', () => {
        component.notifyOnTemperature = false;
        for (const invalid of [null, NaN, Infinity, -1, component.temperatureThresholdMax + 1]) {
            component.temperatureThresholdDisplay = invalid;
            component.saveSettings();
            expect(configService.config?.metrics?.temperature_threshold_celsius).toBe(DEFAULT_TEMPERATURE_THRESHOLD_CELSIUS);
        }
        for (const invalid of [null, NaN, Infinity, -1, 0.5, component.maxTemperatureDurationMinutes + 1]) {
            component.temperatureDurationMinutes = invalid;
            component.saveSettings();
            expect(configService.config?.metrics?.temperature_duration_minutes).toBe(DEFAULT_TEMPERATURE_DURATION_MINUTES);
            expect(configService.config?.metrics?.notify_on_temperature).toBeFalse();
        }
    });

    it('preserves valid hidden settings, including immediate delivery, when disabled', () => {
        component.notifyOnTemperature = false;
        component.setTemperatureUnit('fahrenheit');
        const threshold = 60;
        component.temperatureThresholdCelsius = threshold;
        for (const duration of [0, component.maxTemperatureDurationMinutes]) {
            component.temperatureDurationMinutes = duration;
            component.saveSettings();
            expect(configService.config?.metrics?.temperature_threshold_celsius).toBe(threshold);
            expect(configService.config?.metrics?.temperature_duration_minutes).toBe(duration);
        }
    });

    it('preserves fractional and empty values when switching units and rounds on save', () => {
        component.notifyOnTemperature = true;
        component.temperatureThresholdDisplay = 55.5;
        component.setTemperatureUnit('fahrenheit');
        expect(component.temperatureThresholdDisplay).toBeCloseTo(131.9);
        component.setTemperatureUnit('celsius');
        expect(component.temperatureThresholdDisplay).toBeCloseTo(55.5);
        component.saveSettings();
        expect(configService.config?.metrics?.temperature_threshold_celsius).toBe(56);
        component.temperatureThresholdDisplay = null;
        component.setTemperatureUnit('fahrenheit');
        expect(component.temperatureThresholdDisplay).toBeNull();
    });

    it('preserves Fahrenheit keystrokes until blur', async () => {
        configService.config$.next({ ...appConfig, temperature_unit: 'fahrenheit', metrics: { ...appConfig.metrics, notify_on_temperature: true } });
        fixture.changeDetectorRef.markForCheck();
        fixture.detectChanges();
        await fixture.whenStable();
        const input: HTMLInputElement = fixture.nativeElement.querySelector('input[step="any"]');
        for (const value of ['1', '13', '131', '131.5']) {
            input.value = value;
            input.dispatchEvent(new Event('input'));
            fixture.detectChanges();
            await fixture.whenStable();
            expect(input.value).toBe(value);
        }
        input.dispatchEvent(new Event('blur'));
        fixture.detectChanges();
        await fixture.whenStable();
        expect(input.value).toBe('131');
    });

    it('normalizes fractional Celsius only on blur and keeps cleared input invalid', async () => {
        component.notifyOnTemperature = true;
        fixture.changeDetectorRef.markForCheck();
        fixture.detectChanges();
        await fixture.whenStable();
        const input: HTMLInputElement = fixture.nativeElement.querySelector('input[step="any"]');
        input.value = '55.5';
        input.dispatchEvent(new Event('input'));
        fixture.detectChanges();
        await fixture.whenStable();
        expect(input.value).toBe('55.5');
        input.dispatchEvent(new Event('blur'));
        fixture.detectChanges();
        await fixture.whenStable();
        expect(input.value).toBe('56');
        input.value = '';
        input.dispatchEvent(new Event('input'));
        input.dispatchEvent(new Event('blur'));
        fixture.detectChanges();
        await fixture.whenStable();
        expect(input.value).toBe('');
        const saveButton: HTMLButtonElement = fixture.nativeElement.querySelector('button[cdkFocusInitial]');
        expect(saveButton.disabled).toBeTrue();
    });
});

describe('DashboardSettingsComponent notification channel fields', () => {
    let component: DashboardSettingsComponent;
    let fixture: ComponentFixture<DashboardSettingsComponent>;

    beforeEach(async () => {
        TestBed.configureTestingModule({
            imports: [DashboardSettingsComponent, MatIconTestingModule],
            providers: [
                { provide: ScrutinyConfigService, useValue: { config$: new BehaviorSubject<AppConfig>(structuredClone(appConfig)) } },
                { provide: AttributeOverrideService, useValue: {} },
                { provide: DashboardService, useValue: {} },
                { provide: NotifyUrlService, useValue: {} },
                { provide: HttpClient, useValue: {} },
            ],
        });
        fixture = TestBed.createComponent(DashboardSettingsComponent);
        component = fixture.componentInstance;
        spyOn(component, 'loadOverrides');
        spyOn(component, 'loadOverrideDevices');
        spyOn(component, 'loadNotifyUrls');
        // Width of the settings dialog in the #937 report.
        fixture.nativeElement.style.display = 'block';
        fixture.nativeElement.style.width = '760px';
        document.body.appendChild(fixture.nativeElement);
        component.showAddUrlForm = true;
        component.selectedEngine = 'shoutrrr';
        component.selectedShoutrrrService = 'smtp';
        fixture.detectChanges();
        await fixture.whenStable();
    });

    afterEach(() => fixture.nativeElement.remove());

    it('wraps SMTP fields instead of shrinking them into one row (#937)', () => {
        const host = fixture.nativeElement.querySelector('input[placeholder="smtp.gmail.com"]').closest('mat-form-field');
        const fields: HTMLElement[] = Array.from(host.parentElement.children);
        const rows = new Set(fields.map((field) => Math.round(field.getBoundingClientRect().top)));
        expect(fields.length).toBe(6);
        expect(rows.size).toBeGreaterThan(1);
        for (const field of fields.filter((element) => element.classList.contains('field-lg'))) {
            expect(field.getBoundingClientRect().width).toBeGreaterThanOrEqual(200);
        }
    });
});

describe('DashboardSettingsComponent notification URL errors', () => {
    let component: DashboardSettingsComponent;
    let fixture: ComponentFixture<DashboardSettingsComponent>;
    let notifyService: { addNotifyUrl: jasmine.Spy; testNotifyUrl: jasmine.Spy; setHeartbeatEnabled: jasmine.Spy };

    beforeEach(async () => {
        notifyService = {
            addNotifyUrl: jasmine.createSpy('addNotifyUrl'),
            testNotifyUrl: jasmine.createSpy('testNotifyUrl'),
            setHeartbeatEnabled: jasmine.createSpy('setHeartbeatEnabled'),
        };
        TestBed.configureTestingModule({
            imports: [DashboardSettingsComponent, MatIconTestingModule],
            providers: [
                { provide: ScrutinyConfigService, useValue: { config$: new BehaviorSubject<AppConfig>(structuredClone(appConfig)) } },
                { provide: AttributeOverrideService, useValue: {} },
                { provide: DashboardService, useValue: {} },
                { provide: NotifyUrlService, useValue: notifyService },
                { provide: HttpClient, useValue: {} },
            ],
        });
        fixture = TestBed.createComponent(DashboardSettingsComponent);
        component = fixture.componentInstance;
        spyOn(component, 'loadOverrides');
        spyOn(component, 'loadOverrideDevices');
        spyOn(component, 'loadNotifyUrls');
        fixture.detectChanges();
        await fixture.whenStable();
    });

    it('warns before expansion and keeps inactive channels removable', async () => {
        component.notifyUrls = [{ id: 7, source: 'ui', url: 'script://masked', heartbeatEnabled: true, skipReason: 'Move this script to notify.urls.' }];
        fixture.changeDetectorRef.markForCheck();
        fixture.detectChanges();
        await fixture.whenStable();
        fixture.detectChanges();
        const root: HTMLElement = fixture.nativeElement;
        expect(root.querySelector('mat-expansion-panel-header [role="status"]').textContent).toContain('inactive');
        const row = root.querySelector('tr.mat-mdc-row');
        expect(row.textContent).toContain('Delivery disabled.');
        expect(row.textContent).toContain('Move this script to notify.urls.');
        expect(row.querySelector<HTMLButtonElement>('button[aria-label="Send test notification"]').disabled).toBeTrue();
        expect(row.querySelector<HTMLButtonElement>('button[role="switch"]').disabled).toBeTrue();
        expect(row.querySelector<HTMLButtonElement>('button[aria-label="Remove notification channel"]').disabled).toBeFalse();
        component.notifyUrls = [];
        fixture.changeDetectorRef.markForCheck();
        fixture.detectChanges();
        expect(root.textContent).not.toContain('Some notification channels are inactive');
    });

    it('shows the server message when saving a rejected URL returns 400', () => {
        notifyService.addNotifyUrl.and.returnValue(throwError(() => ({ status: 400, error: { success: false, error: 'script:// URLs can only be set in the config file.' } })));
        component.selectedEngine = 'shoutrrr';
        component.selectedShoutrrrService = 'custom';
        component.newUrlRaw = 'script:///bin/evil';
        component.showAddUrlForm = true;
        component.addNotifyUrl();
        fixture.detectChanges();
        expect(component.showAddUrlForm).toBeTrue();
        // In the form next to Save, not above the channel list.
        const save = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('button')).find((el) => el.textContent.trim() === 'Save' && !el.closest('mat-dialog-actions'));
        const alert = save.parentElement.previousElementSibling;
        expect(alert.getAttribute('role')).toBe('alert');
        expect(alert.textContent).toContain('script:// URLs can only be set in the config file.');
    });

    it('shows the server message when a test returns 400', () => {
        notifyService.testNotifyUrl.and.returnValue(throwError(() => ({ status: 400, error: { error: 'Unsafe URL' } })));
        component.testNotifyUrl({ id: 3, url: 'x', source: 'ui' } as any);
        expect(component.notifyUrlError).toBe('Unsafe URL');
        expect(component.testingUrlId).toBeNull();
    });

    it('shows an error and moves the heartbeat switch back when saving it fails', async () => {
        notifyService.setHeartbeatEnabled.and.returnValue(throwError(() => ({ status: 0 })));
        component.notifyUrls = [{ id: 7, source: 'ui', url: 'discord://masked', heartbeatEnabled: true }];
        fixture.changeDetectorRef.markForCheck();
        fixture.detectChanges();
        await fixture.whenStable();
        const heartbeat = () => fixture.nativeElement.querySelector('tr.mat-mdc-row button[role="switch"]') as HTMLButtonElement;
        expect(heartbeat().getAttribute('aria-checked')).toBe('true');
        heartbeat().click();
        fixture.detectChanges();
        await fixture.whenStable();
        expect(notifyService.setHeartbeatEnabled).toHaveBeenCalledOnceWith(7, false);
        expect(heartbeat().getAttribute('aria-checked')).toBe('true');
        const alerts = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('[role="alert"]')).map((el) => el.textContent.trim());
        expect(alerts).toContain('Could not change the heartbeat setting. Try again.');
    });

    it('falls back to the errors array, then a generic message', () => {
        expect(component.notifyUrlErrorMessage({ error: { errors: ['boom'] } }, 'x')).toBe('boom');
        expect(component.notifyUrlErrorMessage({}, 'fallback')).toBe('fallback');
    });
});

describe('Register settings scopes', () => {
    for (const section of ['Navigation', 'Scheduled reports', 'Health and alerts', 'Display']) {
        it('saves only the visible section for ' + section, () => {
            const config = { config$: of(structuredClone(appConfig)), config: undefined as AppConfig };
            TestBed.configureTestingModule({
                imports: [DashboardSettingsComponent, MatIconTestingModule],
                providers: [
                    { provide: MAT_DIALOG_DATA, useValue: { section } },
                    { provide: ScrutinyConfigService, useValue: config },
                    { provide: AttributeOverrideService, useValue: {} },
                    { provide: DashboardService, useValue: { getSummaryPage: () => of({ pagination: { unfiltered_host_count: 2 } }) } },
                    { provide: NotifyUrlService, useValue: {} },
                    { provide: HttpClient, useValue: {} },
                ],
            });
            const fixture = TestBed.createComponent(DashboardSettingsComponent);
            fixture.detectChanges();
            const component = fixture.componentInstance;
            component.saveSettings();
            const update = config.config;
            expect(!!update.navigation).toBe(section === 'Navigation');
            expect(!!update.collector).toBe(section === 'Health and alerts');
            expect('theme' in update).toBe(section === 'Display');
            expect('report_enabled' in (update.metrics ?? {})).toBe(section === 'Scheduled reports');
            expect('status_threshold' in (update.metrics ?? {})).toBe(section === 'Health and alerts');
            if (section === 'Display') expect(component.hasMultipleActiveHosts).toBeTrue();
        });
    }
});
