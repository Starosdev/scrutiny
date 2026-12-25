import { TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { InterfaceService } from 'app/core/interface.service';
import { MobileSettingsComponent } from './mobile-settings.component';

describe('Mobile settings', () => {
    it('opens each requested panel and keeps Classic settings full screen', () => {
        const open = jasmine.createSpy('open');
        TestBed.configureTestingModule({
            providers: [
                provideRouter([]),
                { provide: MatDialog, useValue: { open } },
                { provide: ScrutinyConfigService, useValue: { config$: of({}) } },
                { provide: InterfaceService, useValue: { classic: false } },
            ],
        });
        const fixture = TestBed.createComponent(MobileSettingsComponent);
        fixture.detectChanges();
        const panels = fixture.componentInstance.sections;
        expect(panels).toHaveSize(6);
        const buttons = fixture.nativeElement.querySelectorAll('.preferences button');
        panels.forEach(([section], index) => {
            buttons[index].click();
            expect(open.calls.mostRecent().args[1].data).toEqual({ section });
        });
        fixture.componentInstance.openSettings();
        expect(open.calls.mostRecent().args[1].height).toBe('100vh');
    });

    [false, true].forEach((classic) => {
        it(`links the server version to its release in the ${classic ? 'classic' : 'new'} interface`, () => {
            TestBed.configureTestingModule({
                providers: [
                    provideRouter([]),
                    { provide: MatDialog, useValue: {} },
                    { provide: ScrutinyConfigService, useValue: { config$: of({ server_version: '2.0.0' }) } },
                    { provide: InterfaceService, useValue: { classic } },
                ],
            });
            const fixture = TestBed.createComponent(MobileSettingsComponent);
            fixture.detectChanges();
            const link: HTMLAnchorElement = fixture.nativeElement.querySelector('a[target="_blank"]');
            expect(link.href).toBe('https://github.com/Starosdev/scrutiny/releases/tag/v2.0.0');
            expect(link.textContent).toContain('2.0.0');
        });
    });
});
