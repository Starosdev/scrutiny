import { ComponentFixture, TestBed } from '@angular/core/testing';
import { DetailService } from 'app/modules/detail/detail.service';
import { of, throwError } from 'rxjs';
import { MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';

import { DetailSettingsComponent } from './detail-settings.component';

describe('DetailSettingsComponent', () => {
    let component: DetailSettingsComponent;
    let fixture: ComponentFixture<DetailSettingsComponent>;

    beforeEach(() => {
        TestBed.configureTestingModule({
            imports: [DetailSettingsComponent],
            providers: [
                { provide: MAT_DIALOG_DATA, useValue: { deviceId: 'disk', curMuted: false, curLabel: '' } },
                { provide: MatDialogRef, useValue: { close: jasmine.createSpy('close') } },
                {
                    provide: DetailService,
                    useValue: {
                        setLabel: jasmine.createSpy('label').and.returnValues(
                            throwError(() => new Error('Unavailable')),
                            of({ success: true })
                        ),
                        setMuted: jasmine.createSpy('mute').and.returnValue(of({ success: true })),
                        setMissedPingTimeout: jasmine.createSpy('timeout').and.returnValue(of({ success: false })),
                    },
                },
            ],
        }).compileComponents();
    });

    beforeEach(() => {
        fixture = TestBed.createComponent(DetailSettingsComponent);
        component = fixture.componentInstance;
        fixture.detectChanges();
    });

    it('leaves space for wrapped hints at phone width', () => {
        const host: HTMLElement = fixture.nativeElement;
        host.style.display = 'block';
        host.style.width = '288px';
        const fields = host.querySelectorAll('mat-form-field');
        const hints = host.querySelectorAll('mat-hint');
        expect(hints).toHaveSize(2);
        expect(hints[0].getBoundingClientRect().bottom).toBeLessThanOrEqual(fields[1].getBoundingClientRect().top);
        expect(hints[1].getBoundingClientRect().bottom).toBeLessThanOrEqual(host.querySelector('mat-dialog-actions').getBoundingClientRect().top);
    });

    it('retains failed fields and retries only unsaved changes', async () => {
        const service = TestBed.inject(DetailService);
        const dialog = TestBed.inject(MatDialogRef);
        component.label = 'Parity';
        component.muted = true;
        const pending = component.save();
        expect(dialog.disableClose).toBeTrue();
        await component.save();
        await pending;
        fixture.detectChanges();
        expect(fixture.nativeElement.querySelector('[role=alert]').textContent).toContain('Custom label');
        expect(dialog.close).not.toHaveBeenCalled();
        expect(component.label).toBe('Parity');
        expect(component.changed).toBeTrue();
        await component.save();
        expect(service.setMuted).toHaveBeenCalledOnceWith('disk', true);
        expect(service.setLabel).toHaveBeenCalledTimes(2);
        expect(dialog.close).toHaveBeenCalled();
    });

    it('keeps the dialog open on an unsuccessful response', async () => {
        component.missedPingTimeoutOverride = 42;
        await component.save();
        expect(component.failed).toEqual(['Missed ping timeout']);
        expect(component.changed).toBeFalse();
        expect(TestBed.inject(MatDialogRef).disableClose).toBeFalse();
    });
});
