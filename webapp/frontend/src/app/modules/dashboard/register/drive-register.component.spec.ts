import { Component, input } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { appConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { StorageOverviewComponent } from '../../storage/storage-overview.component';
import { DashboardService } from '../dashboard.service';
import { DriveRegisterComponent } from './drive-register.component';
import { RegisterState } from './register-state.service';

@Component({ selector: 'storage-overview', template: '' })
class StorageOverviewStubComponent {
    readonly mode = input<string>();
}

describe('DriveRegisterComponent', () => {
    it('shows the replacement risk of drives that pass their checks', () => {
        const drive = (device_id: string, risk_category: string) => ({ device: { device_id, device_status: 0, capacity: 1 }, smart: { temp: 30, risk_category } });
        TestBed.configureTestingModule({
            imports: [DriveRegisterComponent],
            providers: [
                provideRouter([]),
                RegisterState,
                { provide: ScrutinyConfigService, useValue: { config$: of(appConfig) } },
                {
                    provide: DashboardService,
                    useValue: { getSummaryPage: () => of({ summary: { worn: drive('worn', 'replace_soon'), good: drive('good', 'healthy') } }) },
                },
            ],
        });
        TestBed.overrideComponent(DriveRegisterComponent, { remove: { imports: [StorageOverviewComponent] }, add: { imports: [StorageOverviewStubComponent] } });
        const fixture = TestBed.createComponent(DriveRegisterComponent);
        fixture.detectChanges();
        fixture.detectChanges();

        const evidence = (id: string): string => fixture.nativeElement.querySelector(`#drive-${id} .evidence`).textContent;
        expect(evidence('worn')).toContain('Checks passed');
        expect(evidence('worn')).toContain('Replace Soon');
        expect(evidence('good').trim()).toBe('Checks passed');
    });
});
