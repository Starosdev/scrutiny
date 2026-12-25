import { APP_BASE_HREF } from '@angular/common';
import { Injectable, inject } from '@angular/core';

/** Local presentation preference only. Never send this through shared /api/settings. */
@Injectable({ providedIn: 'root' })
export class InterfaceService {
    private readonly key = 'scrutiny:interface:' + (inject(APP_BASE_HREF, { optional: true }) ?? document.baseURI);
    readonly classic = this.readClassic();

    private readClassic(): boolean {
        try {
            return localStorage.getItem(this.key) === 'classic';
        } catch {
            return false;
        }
    }

    switchInterface(): void {
        const next = this.classic ? 'register' : 'classic';
        try {
            localStorage.setItem(this.key, next);
        } catch {
            window.alert('Your browser blocked local storage. Allow storage for this site to switch interfaces.');
            return;
        }
        // Recreate the matching lazy routes at the same installation, path and query.
        window.location.reload();
    }
}
