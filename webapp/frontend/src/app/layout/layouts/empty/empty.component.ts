import { Component, DOCUMENT, inject, OnDestroy, ViewEncapsulation, ChangeDetectionStrategy } from '@angular/core';
import { Subject } from 'rxjs';
import { RouterOutlet } from '@angular/router';

@Component({
    selector: 'empty-layout',
    templateUrl: './empty.component.html',
    styleUrls: ['./empty.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [RouterOutlet],
})
export class EmptyLayoutComponent implements OnDestroy {
    // Private
    private readonly _unsubscribeAll: Subject<void>;

    /**
     * Constructor
     */
    constructor() {
        const doc = inject(DOCUMENT);
        // Public routes have no authenticated config. Use system appearance until sign-in.
        const dark = doc.defaultView?.matchMedia('(prefers-color-scheme: dark)').matches;
        doc.body.classList.toggle('treo-theme-dark', !!dark);
        doc.body.classList.toggle('treo-theme-light', !dark);
        // Set the private defaults
        this._unsubscribeAll = new Subject();
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Lifecycle hooks
    // -----------------------------------------------------------------------------------------------------

    /**
     * On destroy
     */
    ngOnDestroy(): void {
        // Unsubscribe from all subscriptions
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }
}
