import { Component, input } from '@angular/core';
import { TestBed } from '@angular/core/testing';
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
});
