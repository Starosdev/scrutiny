import { Component, input } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { MatIconTestingModule } from '@angular/material/icon/testing';
import { provideRouter } from '@angular/router';
import { of, throwError } from 'rxjs';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { DeviceSummaryModel } from 'app/core/models/device-summary-model';
import { DetailService } from '../../detail/detail.service';
import { StorageOverviewComponent } from '../../storage/storage-overview.component';
import { DashboardService } from '../dashboard.service';
import { DriveRegisterComponent } from './drive-register.component';
import { RegisterState } from './register-state.service';

@Component({ selector: 'storage-overview', template: '' })
class StorageStub {
    mode = input<string>();
}

describe('Drive register comparison', () => {
    const drive = (device_id: string) => ({ device: { device_id, device_status: 2 }, smart: { risk_score: 68 } }) as DeviceSummaryModel;
    let state: RegisterState;
    let fetchRisk: jasmine.Spy;

    beforeEach(() => {
        fetchRisk = jasmine
            .createSpy('getReplacementRisk')
            .and.callFake((id: string) => (id === 'missing' ? throwError(() => new Error('Unavailable')) : of({ success: true, data: { score: id === 'zero' ? 0 : 41 } })));
        TestBed.configureTestingModule({
            imports: [DriveRegisterComponent, MatIconTestingModule],
            providers: [
                RegisterState,
                provideRouter([]),
                { provide: ScrutinyConfigService, useValue: { config$: of({ metrics: { status_threshold: 3 } }) } },
                { provide: DashboardService, useValue: { getSummaryPage: () => of({ summary: {}, pagination: { total_pages: 1 } }) } },
                { provide: DetailService, useValue: { getReplacementRisk: fetchRisk } },
            ],
        }).overrideComponent(DriveRegisterComponent, { remove: { imports: [StorageOverviewComponent] }, add: { imports: [StorageStub] } });
        state = TestBed.inject(RegisterState);
        state.comparing.set(true);
    });

    it('loads full scores only in Compare and isolates missing scores from real zeroes', () => {
        const fixture = TestBed.createComponent(DriveRegisterComponent);
        const component = fixture.componentInstance;
        for (const id of ['sample', 'missing', 'zero']) component.select(drive(id));
        fixture.detectChanges();
        expect(fetchRisk).not.toHaveBeenCalled();
        state.view.set('compare');
        fixture.detectChanges();
        const cells = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('.comparison tbody tr:nth-child(2) td'));
        expect(cells.map((cell) => cell.innerText)).toEqual(['41/100', 'Unavailable', '0/100']);
        expect(fetchRisk.calls.count()).toBe(3);
    });

    it('shows replacement risk for a drive that still passes', () => {
        const passed = { device: { device_id: 'sample', device_status: 0 }, smart: { temp: 31, risk_category: 'replace_soon' } } as DeviceSummaryModel;
        spyOn(TestBed.inject(DashboardService), 'getSummaryPage').and.returnValue(of({ summary: { sample: passed }, pagination: { total_pages: 1 } } as never));
        const fixture = TestBed.createComponent(DriveRegisterComponent);
        fixture.detectChanges();
        const text = fixture.nativeElement.querySelector('.evidence')?.textContent;
        expect(text).toContain('Checks passed');
        expect(text).toContain('Replace Soon');
    });

    it('keeps selection order and snapshots when returning from a device', () => {
        const fixture = TestBed.createComponent(DriveRegisterComponent);
        const component = fixture.componentInstance;
        for (const id of ['b', 'a', 'c', 'd', 'extra']) component.select(drive(id));
        state.view.set('compare');
        component.remember('a');
        expect(state.fromComparison).toBeTrue();
        expect(state.order).toEqual(['b', 'a', 'c', 'd']);
        fixture.destroy();
        const returned = TestBed.createComponent(DriveRegisterComponent).componentInstance;
        expect(returned.view()).toBe('compare');
        expect(returned.comparing()).toBeTrue();
        expect(returned.ids()).toEqual(state.order);
        state.clearComparison();
        expect(returned.ids()).toEqual([]);
        expect(returned.view()).toBe('list');
        expect(state.fromComparison).toBeFalse();
    });

    it('recovers from an unavailable page and clears selection on archive switches', () => {
        const disk = drive('b');
        const page = { summary: { b: disk }, pagination: { total_pages: 1, register: { order: ['b'], hosts: [], failed: 1, passed: 0, unknown: 0 } } };
        const fetch = spyOn(TestBed.inject(DashboardService), 'getSummaryPage').and.returnValues(
            throwError(() => new Error('unavailable')),
            of(page as never),
            of(page as never)
        );
        const fixture = TestBed.createComponent(DriveRegisterComponent);
        const component = fixture.componentInstance;
        fixture.detectChanges();
        expect(component.response().error).toBeTrue();
        component.reload();
        fixture.detectChanges();
        expect(component.visible().map((row) => row.id)).toEqual(['b']);
        component.remember('b');
        expect(state.order).toEqual(['b']);
        component.select(disk);
        component.filter({ archived: true });
        fixture.detectChanges();
        expect(component.ids()).toEqual([]);
        expect(component.query().page).toBe(1);
        expect(fetch).toHaveBeenCalledTimes(3);
    });

    it('narrows results locally on an older server and resets filters', () => {
        const disk = drive('b');
        disk.device.host_id = 'host';
        const summary = { b: disk, a: drive('a') };
        spyOn(TestBed.inject(DashboardService), 'getSummaryPage').and.returnValue(of({ summary, pagination: { total_pages: 1 } } as never));
        const fixture = TestBed.createComponent(DriveRegisterComponent);
        const component = fixture.componentInstance;
        fixture.detectChanges();
        component.filter({ health: 'failed', host: 'host', search: 'HOST' });
        expect(component.visible().map((row) => row.id)).toEqual(['b']);
        component.filter({ health: 'passed' });
        expect(component.visible()).toEqual([]);
        component.clear();
        expect(component.visible()).toHaveSize(2);
        component.select(disk);
        component.select(disk);
        expect(component.ids()).toEqual([]);
    });

    it('filters drives that stopped reporting and offers the filter only when there are any', () => {
        const page = (not_reporting?: number) =>
            of({ summary: { b: drive('b') }, pagination: { total_pages: 1, register: { order: ['b'], hosts: [], failed: 1, passed: 0, unknown: 0, not_reporting } } } as never);
        const fetch = spyOn(TestBed.inject(DashboardService), 'getSummaryPage').and.returnValue(page());
        const fixture = TestBed.createComponent(DriveRegisterComponent);
        const component = fixture.componentInstance;
        const button = () => Array.from<HTMLButtonElement>(fixture.nativeElement.querySelectorAll('.counts button')).find((item) => item.innerText.includes('not reporting'));
        fixture.detectChanges();
        expect(button()).toBeUndefined();

        fetch.and.returnValue(page(2));
        component.reload();
        fixture.detectChanges();
        expect(button().innerText).toContain('2 not reporting');
        button().click();
        fixture.detectChanges();
        expect(fetch.calls.mostRecent().args[0].register.notReporting).toBeTrue();
        expect(button().getAttribute('aria-pressed')).toBe('true');

        // The way out must survive monitoring being switched off.
        fetch.and.returnValue(page());
        component.reload();
        fixture.detectChanges();
        expect(button()).toBeDefined();
        component.clear();
        fixture.detectChanges();
        expect(component.query().notReporting).toBeFalse();
        expect(button()).toBeUndefined();
    });

    it('manages more drives than a comparison holds, across pages, and keeps the failed ones selected', () => {
        const ids = ['a', 'b', 'c', 'd', 'e'];
        const page = (names: string[]) => ({
            summary: Object.fromEntries(names.map((id) => [id, drive(id)])),
            pagination: { page: 1, total_pages: 2, register: { order: names, hosts: [], failed: 6, passed: 0, unknown: 0 } },
        });
        const fetch = spyOn(TestBed.inject(DashboardService), 'getSummaryPage').and.callFake((request) => of(page(request.page === 2 ? ['f'] : ids) as never));
        const open = spyOn(TestBed.inject(MatDialog), 'open').and.returnValue({ afterClosed: () => of(['a', 'f']) } as never);
        const fixture = TestBed.createComponent(DriveRegisterComponent);
        const component = fixture.componentInstance;
        fixture.detectChanges();
        component.select(drive('a'));

        component.toggleManaging();
        fixture.detectChanges();
        expect(component.comparing()).toBeFalse();
        const button = (text: string) => Array.from<HTMLButtonElement>(fixture.nativeElement.querySelectorAll('button')).find((item) => item.textContent.trim() === text);
        expect(button('Archive…').disabled).toBeTrue();
        button('Select page').click();
        fixture.detectChanges();
        expect(fixture.nativeElement.querySelectorAll('.drive input:checked')).toHaveSize(5);
        component.filter({ page: 2 });
        fixture.detectChanges();
        fixture.nativeElement.querySelector('.drive input').click();
        fixture.detectChanges();
        expect(component.managed()).toHaveSize(6);

        const before = fetch.calls.count();
        button('Delete…').click();
        fixture.detectChanges();
        const data = open.calls.mostRecent().args[1].data as { action: string; drives: { id: string }[] };
        expect(data.action).toBe('delete');
        expect(open.calls.mostRecent().args[1].closeOnNavigation).toBeFalse();
        expect(data.drives.map(({ id }) => id)).toEqual([...ids, 'f']);
        expect(Array.from(component.managedIds())).toEqual(['b', 'c', 'd', 'e']);
        expect(component.ids()).toEqual([]);
        expect(fetch.calls.count()).toBe(before + 1);

        component.filter({ archived: true });
        fixture.detectChanges();
        expect(component.managed()).toEqual([]);
        expect(button('Unarchive…')).toBeDefined();
    });

    it('changes nothing when the manage dialog is cancelled', () => {
        spyOn(TestBed.inject(MatDialog), 'open').and.returnValue({ afterClosed: () => of(undefined) } as never);
        const component = TestBed.createComponent(DriveRegisterComponent).componentInstance;
        const reload = spyOn(component, 'reload');
        component.manage(drive('a'));
        component.runManaged('archive');
        expect(component.managed()).toHaveSize(1);
        expect(reload).not.toHaveBeenCalled();
        component.manage(drive('a'));
        expect(component.managed()).toEqual([]);
    });
});
