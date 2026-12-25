import { TestBed } from '@angular/core/testing';
import { MatIconRegistry } from '@angular/material/icon';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { MDADMArrayDetailResponseWrapper } from 'app/core/models/mdadm-array-model';
import { MDADMService } from 'app/modules/mdadm/mdadm.service';
import { waitFor } from 'app/shared/testing/wait-for';
import { of } from 'rxjs';
import { MDADMDetailComponent } from './mdadm-detail.component';

describe('MDADMDetailComponent', () => {
    it('fits the health history chart in its box', async () => {
        const sample = { active_devices: 2, working_devices: 2, failed_devices: 0, spare_devices: 0, state: 'active', sync_progress: 0 };
        const response: MDADMArrayDetailResponseWrapper = {
            success: true,
            data: {
                array: {
                    uuid: '1',
                    name: 'md0',
                    level: 'raid1',
                    devices: ['/dev/sda', '/dev/sdb'],
                    archived: false,
                    muted: false,
                    created_at: '2026-08-01T00:00:00Z',
                    updated_at: '2026-08-01T00:00:00Z',
                },
                history: [
                    { ...sample, date: '2026-08-01T00:00:00Z' },
                    { ...sample, date: '2026-08-02T00:00:00Z' },
                ],
                latest_metrics: { ...sample, date: '2026-08-02T00:00:00Z' },
            },
        };
        const iconRegistry = jasmine.createSpyObj<MatIconRegistry>('MatIconRegistry', ['getNamedSvgIcon']);
        iconRegistry.getNamedSvgIcon.and.returnValue(of(document.createElementNS('http://www.w3.org/2000/svg', 'svg')));

        await TestBed.configureTestingModule({
            imports: [MDADMDetailComponent],
            providers: [
                provideRouter([]),
                { provide: MatIconRegistry, useValue: iconRegistry },
                { provide: ActivatedRoute, useValue: { snapshot: { paramMap: convertToParamMap({ uuid: '1' }) } } },
                { provide: ScrutinyConfigService, useValue: { config$: of<AppConfig>({}) } },
                { provide: MDADMService, useValue: { getDetails: () => of(response) } },
            ],
        }).compileComponents();
        const fixture = TestBed.createComponent(MDADMDetailComponent);
        fixture.detectChanges();
        const chart: HTMLElement = fixture.nativeElement.querySelector('apx-chart');
        await waitFor(() => chart.querySelector('.apexcharts-line') !== null);

        const toolbar = chart.querySelector('.apexcharts-toolbar').getBoundingClientRect();
        const legend = chart.querySelector('.apexcharts-legend').getBoundingClientRect();
        expect(legend.top).toBeGreaterThan(toolbar.bottom);
        const box = chart.parentElement;
        expect(chart.querySelector('svg').getBoundingClientRect().height).toBe(box.clientHeight);
        expect(box.scrollHeight).toBe(box.clientHeight);
    });
});
