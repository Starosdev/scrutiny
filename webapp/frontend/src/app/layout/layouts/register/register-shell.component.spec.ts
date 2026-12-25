import { TestBed } from '@angular/core/testing';
import { MatIconTestingModule } from '@angular/material/icon/testing';
import { NavigationEnd, Router, provideRouter } from '@angular/router';
import { of, Subject } from 'rxjs';
import { AuthService } from 'app/core/auth/auth.service';
import { InterfaceService } from 'app/core/interface.service';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { RegisterShellComponent } from './register-shell.component';

describe('Register shell', () => {
    function renderShell() {
        const events = new Subject<NavigationEnd>();
        const settings = { config$: of({}), loadFailed: () => false, saveFailed: () => false, config: {} };
        TestBed.configureTestingModule({
            imports: [MatIconTestingModule],
            providers: [
                provideRouter([]),
                { provide: InterfaceService, useValue: {} },
                { provide: AuthService, useValue: { authEnabled$: of(true) } },
                { provide: ScrutinyConfigService, useValue: settings },
            ],
        });
        const router = TestBed.inject(Router);
        spyOnProperty(router, 'events').and.returnValue(events);
        const fixture = TestBed.createComponent(RegisterShellComponent);
        fixture.detectChanges();
        return { fixture, events, settings };
    }

    it('keeps the toolbar and main content aligned as the desktop grows', () => {
        const { fixture } = renderShell();
        const shell: HTMLElement = fixture.nativeElement;
        const main = shell.querySelector('main')!;
        const toolbar = shell.querySelector<HTMLElement>('.toolbar')!;
        let previous = 0;
        for (const width of [1440, 1920, 3440]) {
            shell.style.width = width + 'px';
            const content = main.clientWidth - parseFloat(getComputedStyle(main).paddingInlineStart) - parseFloat(getComputedStyle(main).paddingInlineEnd);
            expect(content).toBeGreaterThan(previous);
            expect(toolbar.clientWidth).toBe(main.clientWidth);
            expect(getComputedStyle(toolbar).paddingInlineStart).toBe(getComputedStyle(main).paddingInlineStart);
            previous = content;
        }
    });

    it('tracks deep links, resets scrolling and focuses the new page after navigation', () => {
        const { fixture, events, settings } = renderShell();
        const main = fixture.nativeElement.querySelector('main');
        const focus = spyOn(main, 'focus');
        for (const [url, section] of [
            ['/device/42', 'drives'],
            ['/hosts?x=2', 'hosts'],
            ['/workload', 'workload'],
            ['/mobile-settings', 'mobile-settings'],
            ['/api-tokens', 'mobile-settings'],
            ['/mdadm/a', 'storage'],
            ['/zfs-pool/d', 'storage'],
        ]) {
            events.next(new NavigationEnd(1, url, url));
            expect(fixture.componentInstance.section()).toBe(section);
            expect(focus).toHaveBeenCalledWith({ preventScroll: true });
        }
        fixture.componentInstance.setTheme('dark');
        expect(settings.config).toEqual({ theme: 'dark' });
    });
});
