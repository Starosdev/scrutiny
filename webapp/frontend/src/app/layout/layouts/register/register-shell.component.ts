import { Component, ElementRef, inject, ChangeDetectionStrategy } from '@angular/core';
import { Router, RouterOutlet, RouterLink, NavigationEnd } from '@angular/router';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { filter, map } from 'rxjs';
import { MatMenuModule } from '@angular/material/menu';
import { MatIcon } from '@angular/material/icon';
import { AuthService } from 'app/core/auth/auth.service';
import { InterfaceService } from 'app/core/interface.service';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { Theme } from 'app/core/config/app.config';
import { MenuTriggerRestoreFocusDirective } from 'app/shared/menu-trigger-restore-focus.directive';

@Component({
    selector: 'register-shell',
    imports: [RouterOutlet, RouterLink, MatMenuModule, MenuTriggerRestoreFocusDirective, MatIcon],
    templateUrl: './register-shell.component.html',
    styleUrl: './register-shell.component.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class RegisterShellComponent {
    readonly ui = inject(InterfaceService);
    readonly auth = inject(AuthService);
    readonly signedIn = toSignal(this.auth.authEnabled$);
    readonly settings = inject(ScrutinyConfigService);
    readonly config = toSignal(this.settings.config$);
    private readonly router = inject(Router);
    readonly section = toSignal(
        this.router.events.pipe(
            filter((e): e is NavigationEnd => e instanceof NavigationEnd),
            map((e) => this.destination(e.urlAfterRedirects))
        ),
        { initialValue: this.destination(this.router.url) }
    );
    readonly themes: Theme[] = ['system', 'light', 'dark'];

    constructor() {
        const shell = inject(ElementRef<HTMLElement>).nativeElement;
        this.router.events
            .pipe(
                filter((event) => event instanceof NavigationEnd),
                takeUntilDestroyed()
            )
            .subscribe(() => {
                shell.scrollTop = 0;
                shell.querySelector('main')?.focus({ preventScroll: true });
            });
    }

    reload(): void {
        window.location.reload();
    }

    setTheme(theme: Theme): void {
        this.settings.config = { theme };
    }

    private destination(url: string): string {
        const path = url.split(/[/?#]/)[1];
        if (path === 'hosts' || path === 'workload' || path === 'mobile-settings') return path;
        if (path === 'api-tokens') return 'mobile-settings';
        if (/^(storage|mdadm|btrfs-|zfs-)/.test(path)) return 'storage';
        return 'drives';
    }
}
