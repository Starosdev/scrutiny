import { ComponentFixture, TestBed, fakeAsync, tick } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { Router } from '@angular/router';
import { DeviceSummaryPage } from 'app/core/models/device-summary-response-wrapper';
import { BehaviorSubject, of, throwError } from 'rxjs';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { DashboardComponent } from './dashboard.component';
import { DashboardService } from './dashboard.service';
import { TemperatureSelection } from './temperature-selection';

describe('DashboardComponent', () => {
    let component: DashboardComponent;
    let fixture: ComponentFixture<DashboardComponent>;
    let settings: BehaviorSubject<AppConfig>;
    let pageData: BehaviorSubject<DeviceSummaryPage>;
    let dashboardService: jasmine.SpyObj<DashboardService>;

    beforeEach(() => {
        const config: AppConfig = {
            dashboard_columns: 2,
            dashboard_density: 'comfortable',
            line_stroke: 'smooth',
            temperature_unit: 'celsius',
            theme: 'light',
            time_format: '24',
        };
        const temperatureSelection = new TemperatureSelection({
            getItem: () => null,
            setItem: () => undefined,
        });
        spyOn(temperatureSelection, 'restore').and.callThrough();

        pageData = new BehaviorSubject<DeviceSummaryPage>({
            summary: {},
            pagination: { page: 1, page_size: 10, total_items: 0, total_pages: 0, attention_count: 0 },
        });
        dashboardService = jasmine.createSpyObj(
            'DashboardService',
            ['getSummaryPage', 'getTemperatureDeviceOptions', 'getSummaryTempData', 'getFilesystemSummaryData', 'runCollectors', 'getCollectorRunStatus'],
            { pageData$: pageData.asObservable(), temperatureSelection }
        );
        dashboardService.getTemperatureDeviceOptions.and.returnValue(
            of(
                Array.from({ length: 19 }, (_, index) => ({
                    device_id: `drive-${index + 1}`,
                    host_id: 'host-1',
                    label: '',
                    device_name: `sd${String.fromCharCode(97 + index)}`,
                    model_name: 'Test Drive',
                    serial_number: `serial-${index + 1}`,
                }))
            )
        );
        dashboardService.getSummaryTempData.and.returnValue(
            of({
                'drive-1': [{ date: '2026-08-03T12:00:00Z', temp: 64 }],
            })
        );
        dashboardService.getFilesystemSummaryData.and.returnValue(of({ filesystems: {}, hosts: {} }));
        dashboardService.getSummaryPage.and.returnValue(
            of({
                summary: {},
                pagination: {
                    page: 1,
                    page_size: 10,
                    total_items: 0,
                    total_pages: 0,
                    attention_count: 0,
                },
            })
        );

        settings = new BehaviorSubject(config);
        TestBed.configureTestingModule({
            imports: [DashboardComponent],
            providers: [
                { provide: DashboardService, useValue: dashboardService },
                { provide: ScrutinyConfigService, useValue: { config$: settings } },
                { provide: MatDialog, useValue: { open: jasmine.createSpy('open') } },
                {
                    provide: Router,
                    useValue: {
                        navigate: jasmine.createSpy('navigate'),
                        navigateByUrl: jasmine.createSpy('navigateByUrl'),
                        onSameUrlNavigation: 'ignore',
                        routeReuseStrategy: { shouldReuseRoute: () => true },
                        url: '/dashboard?x=2#top',
                    },
                },
            ],
        });

        fixture = TestBed.createComponent(DashboardComponent);
        component = fixture.componentInstance;
        fixture.detectChanges();
    });

    it('preserves the query and fragment on a Classic dashboard refresh', () => {
        settings.next({ ...settings.value, theme: 'dark' });
        expect(TestBed.inject(Router).navigateByUrl).toHaveBeenCalledOnceWith('/dashboard?x=2#top');
    });

    it('reports unavailable temperature devices and filesystems independently', () => {
        dashboardService.getTemperatureDeviceOptions.and.returnValue(throwError(() => new Error('offline')));
        component.loadTemperatureDevices();
        expect(component.temperatureError).toBeTrue();
        dashboardService.getFilesystemSummaryData.and.returnValue(throwError(() => new Error('offline')));
        component.loadFilesystemSummary();
        expect(component.filesystemError).toBeTrue();
    });

    afterEach(() => {
        fixture.destroy();
    });

    it('shows selected drives out of available drives', () => {
        const driveFilterButton = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('button')).find((button) => button.textContent?.includes('Drives ('));

        expect(driveFilterButton?.textContent).toContain('Drives (0/19)');
        expect(driveFilterButton?.textContent).not.toContain(`/${component.temperatureSelection.maxSelected})`);
    });

    it('restores selection against active temperature devices', () => {
        expect(component.temperatureSelection.restore).toHaveBeenCalledWith(jasmine.arrayContaining(['drive-1']));
    });

    it('binds loaded temperature data before the lazy chart instance exists', () => {
        component.toggleTemperatureDevice('drive-1');

        expect(component.temperatureOptions.series).toEqual([
            {
                name: 'host-1: /dev/sda - Test Drive',
                data: [{ x: new Date('2026-08-03T12:00:00Z'), y: 64 }],
            },
        ]);
    });

    it('keeps current page after archiving when that page still exists', () => {
        component.pagination = {
            page: 2,
            page_size: 25,
            total_items: 75,
            total_pages: 3,
            attention_count: 0,
        };

        component.onDeviceArchived('drive-1');

        expect(dashboardService.getSummaryPage).toHaveBeenCalledWith(jasmine.objectContaining({ page: 2, groupBy: 'host', pageSize: 10 }));
    });

    it('loads the new last page after archiving empties the current page', () => {
        const page = (currentPage: number, totalPages: number) =>
            of({
                summary: {},
                pagination: {
                    page: currentPage,
                    page_size: 10,
                    total_items: 20,
                    total_pages: totalPages,
                    attention_count: 0,
                },
            });
        dashboardService.getSummaryPage.and.returnValues(page(3, 2), page(2, 2));
        component.pagination = {
            page: 3,
            page_size: 10,
            total_items: 21,
            total_pages: 3,
            attention_count: 0,
        };

        component.onDeviceArchived('drive-1');

        expect(dashboardService.getSummaryPage.calls.argsFor(0)[0]).toEqual(jasmine.objectContaining({ page: 3 }));
        expect(dashboardService.getSummaryPage.calls.argsFor(1)[0]).toEqual(jasmine.objectContaining({ page: 2 }));
    });

    it('shows host controls only for multiple groups, even on a one-host page or with no matches', () => {
        const root: HTMLElement = fixture.nativeElement;
        for (const [hosts, matches] of [
            [0, 0],
            [1, 1],
            [2, 2],
            [2, 1],
            [2, 0],
            [1, 1],
        ]) {
            pageData.next({ summary: {}, pagination: { ...component.pagination, unfiltered_host_count: hosts, total_items: matches } });
            fixture.detectChanges();
            expect(!!root.querySelector('input[name="hostSearch"]')).toBe(hosts > 1);
            expect(!!root.querySelector('mat-paginator[aria-label="Select SMART host page"]')).toBe(hosts > 1);
        }
    });

    it('keeps an applied search clearable after switching to a single archived host', () => {
        component.hostSearch = 'other';
        component.applyHostSearch();
        component.toggleArchived();
        pageData.next({ summary: {}, pagination: { ...component.pagination, unfiltered_host_count: 1, total_items: 0 } });
        component.hostSearch = '';
        fixture.detectChanges();
        const root: HTMLElement = fixture.nativeElement;
        expect(root.querySelector('input[name="hostSearch"]')).not.toBeNull();
        expect(root.querySelector('mat-paginator')).toBeNull();
        root.querySelector<HTMLButtonElement>('form button[type="button"]').click();
        fixture.detectChanges();
        expect(root.querySelector('input[name="hostSearch"]')).toBeNull();
        expect(dashboardService.getSummaryPage).toHaveBeenCalledWith(jasmine.objectContaining({ page: 1, archived: true, hostSearch: '' }));
    });

    it('applies trimmed host search across paginated dashboard results', () => {
        component.hostSearch = ' host-42 ';

        component.applyHostSearch();

        expect(dashboardService.getSummaryPage).toHaveBeenCalledWith(jasmine.objectContaining({ page: 1, hostSearch: 'host-42' }));
    });

    it('exports the drives on the page, without those the archive filter hides', () => {
        const exportButton = () => Array.from<HTMLButtonElement>(fixture.nativeElement.querySelectorAll('button')).find((button) => button.textContent.trim().endsWith('Export'));
        expect(exportButton().disabled).toBeTrue();

        const drive = (id: string, name: string, archived: boolean) => ({ device: { device_id: id, device_name: name, host_id: 'nas', archived } });
        pageData.next({
            summary: { b: drive('b', 'sdb', false), a: drive('a', 'sda', false), old: drive('old', 'sdc', true) },
            pagination: component.pagination,
        } as unknown as DeviceSummaryPage);
        // The cards need services this test does not provide.
        component.hostGroups = {};
        fixture.detectChanges();
        exportButton().click();

        const open = TestBed.inject(MatDialog).open as jasmine.Spy;
        expect(open.calls.mostRecent().args[1].data.drives).toEqual([
            { id: 'a', title: '/dev/sda / nas' },
            { id: 'b', title: '/dev/sdb / nas' },
        ]);

        component.showArchived = true;
        component.openExportDialog();
        expect(open.calls.mostRecent().args[1].data.drives).toEqual([{ id: 'old', title: '/dev/sdc / nas' }]);
    });

    it('reloads only after the triggered collector run has finished', fakeAsync(() => {
        const reload = spyOn<any>(component, '_reloadPage');
        dashboardService.runCollectors.and.returnValue(of({ success: true }));
        dashboardService.getCollectorRunStatus.and.returnValues(of(true), of(true), of(false));

        component.runCollectors();
        expect(component.isTriggering).toBeTrue();

        tick(4000);
        expect(reload).not.toHaveBeenCalled();

        tick(2000);
        expect(reload).toHaveBeenCalledTimes(1);
        expect(dashboardService.getCollectorRunStatus).toHaveBeenCalledTimes(3);
    }));

    it('explains a 409 and waits for the run already in progress', fakeAsync(() => {
        const reload = spyOn<any>(component, '_reloadPage');
        dashboardService.runCollectors.and.returnValue(throwError(() => ({ status: 409 })));
        dashboardService.getCollectorRunStatus.and.returnValue(of(false));

        component.runCollectors();
        expect(component.collectorRunMessage).toContain('already in progress');

        tick(2000);
        expect(reload).toHaveBeenCalledTimes(1);
    }));
});
