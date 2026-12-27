import { TestBed } from '@angular/core/testing';
import { MatIconRegistry } from '@angular/material/icon';
import { provideRouter } from '@angular/router';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { MDADMArrayModel } from 'app/core/models/mdadm-array-model';
import { of, throwError } from 'rxjs';
import { MDADMComponent } from './mdadm.component';
import { MDADMService } from './mdadm.service';

describe('MDADMComponent', () => {
    it('says on the card when a change cannot be saved, and clears it when it is', async () => {
        const array = (uuid: string) => ({ uuid, name: uuid, host_id: 'atlas', level: 'raid1', devices: [], muted: false }) as unknown as MDADMArrayModel;
        const service = jasmine.createSpyObj<MDADMService>('MDADMService', ['getSummaryData', 'muteArray', 'unmuteArray', 'archiveArray', 'deleteArray']);
        service.getSummaryData.and.returnValue(of([array('md0'), array('md1')]));
        const iconRegistry = jasmine.createSpyObj<MatIconRegistry>('MatIconRegistry', ['getNamedSvgIcon']);
        iconRegistry.getNamedSvgIcon.and.returnValue(of(document.createElementNS('http://www.w3.org/2000/svg', 'svg')));
        await TestBed.configureTestingModule({
            imports: [MDADMComponent],
            providers: [
                provideRouter([]),
                { provide: MatIconRegistry, useValue: iconRegistry },
                { provide: ScrutinyConfigService, useValue: { config$: of({}) } },
                { provide: MDADMService, useValue: service },
            ],
        }).compileComponents();
        const fixture = TestBed.createComponent(MDADMComponent);
        fixture.detectChanges();
        spyOn(window, 'confirm').and.returnValue(true);
        const component = fixture.componentInstance;
        const md1 = component.arrays[1];
        const alerts = () => {
            fixture.detectChanges();
            return Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('.array-row')).map((card) => !!card.querySelector('[role="alert"]'));
        };

        for (const [method, act] of [
            ['muteArray', () => component.toggleMuted(md1)],
            ['archiveArray', () => component.archiveArray(md1)],
            ['deleteArray', () => component.deleteArray(md1)],
        ] as const) {
            component.failedUuid = null;
            service[method].and.returnValue(throwError(() => new Error('offline')));
            act();
            expect(alerts()).withContext(method).toEqual([false, true]);
            expect(md1.muted).toBeFalse();
        }

        service.muteArray.and.returnValue(of({ success: true }));
        component.toggleMuted(md1);
        expect(alerts()).toEqual([false, false]);
        expect(md1.muted).toBeTrue();

        service.deleteArray.and.returnValue(of({ success: true }));
        component.deleteArray(md1);
        expect(alerts()).toEqual([false]);
    });
});
