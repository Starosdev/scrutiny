import { Component, ChangeDetectionStrategy, inject, DOCUMENT } from '@angular/core';
import { InterfaceService } from './core/interface.service';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { signal } from '@angular/core';
import { NavigationEnd, NavigationError, NavigationStart, Router, RouterOutlet } from '@angular/router';

@Component({
    selector: 'app-root',
    templateUrl: './app.component.html',
    styleUrls: ['./app.component.scss'],
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [RouterOutlet],
})
export class AppComponent {
    readonly failed = signal('');
    readonly router = inject(Router);
    constructor() {
        this.router.events.pipe(takeUntilDestroyed()).subscribe((event) => {
            if (event instanceof NavigationError) this.failed.set(event.url);
            if (event instanceof NavigationEnd || event instanceof NavigationStart) this.failed.set('');
        });
        inject(DOCUMENT).body.classList.toggle('register-ui', !inject(InterfaceService).classic);
    }
}
