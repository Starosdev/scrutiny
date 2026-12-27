import { TestBed } from '@angular/core/testing';
import { MatIconRegistry } from '@angular/material/icon';
import { provideRouter } from '@angular/router';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { of, Subject } from 'rxjs';
import { BtrfsFilesystemDetailComponent } from './btrfs-filesystem-detail.component';
import { BtrfsFilesystemDetailService } from './btrfs-filesystem-detail.service';

describe('BtrfsFilesystemDetailComponent', () => {
    it('says when a mute cannot be saved, and updates the button when it is', async () => {
        const setMuted = jasmine.createSpy('setMuted');
        const iconRegistry = jasmine.createSpyObj<MatIconRegistry>('MatIconRegistry', ['getNamedSvgIcon']);
        iconRegistry.getNamedSvgIcon.and.returnValue(of(document.createElementNS('http://www.w3.org/2000/svg', 'svg')));
        await TestBed.configureTestingModule({
            imports: [BtrfsFilesystemDetailComponent],
            providers: [
                provideRouter([]),
                { provide: MatIconRegistry, useValue: iconRegistry },
                { provide: ScrutinyConfigService, useValue: { config$: of({}) } },
                {
                    provide: BtrfsFilesystemDetailService,
                    useValue: { data$: of({ success: true, data: { filesystem: { uuid: '1', muted: false, status: 'ONLINE' }, metrics_history: [] } }), setMuted },
                },
            ],
        }).compileComponents();
        const fixture = TestBed.createComponent(BtrfsFilesystemDetailComponent);
        fixture.detectChanges();
        const button = Array.from<HTMLButtonElement>(fixture.nativeElement.querySelectorAll('button')).find((b) => b.textContent.trim() === 'Mute');
        const alert = () => fixture.nativeElement.querySelector('[role="alert"]')?.textContent;
        // the answer arrives after the click has been drawn, as it does over the network
        const click = (): Subject<unknown> => {
            const answer = new Subject<unknown>();
            setMuted.and.returnValue(answer);
            button.click();
            fixture.detectChanges();
            return answer;
        };

        click().error(new Error('offline'));
        fixture.detectChanges();
        expect(alert()).toContain('Could not save the change');
        expect(button.textContent.trim()).toBe('Mute');

        const retry = click();
        expect(alert()).toBeUndefined();
        retry.next({ success: true });
        fixture.detectChanges();
        expect(setMuted).toHaveBeenCalledWith('1', true);
        expect(button.textContent.trim()).toBe('Unmute');
    });
});
