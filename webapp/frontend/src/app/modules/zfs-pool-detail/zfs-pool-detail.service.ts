import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { BehaviorSubject, Observable } from 'rxjs';
import { switchMap, tap } from 'rxjs/operators';
import { getBasePath } from 'app/app.routing';
import { ZFSPoolDetailsResponseWrapper } from 'app/core/models/zfs-pool-summary-model';

@Injectable({
    providedIn: 'root',
})
export class ZFSPoolDetailService {
    private readonly _httpClient = inject(HttpClient);

    // Observables
    private readonly _data: BehaviorSubject<ZFSPoolDetailsResponseWrapper>;

    constructor() {
        this._data = new BehaviorSubject(null);
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Accessors
    // -----------------------------------------------------------------------------------------------------

    get data$(): Observable<ZFSPoolDetailsResponseWrapper> {
        return this._data.asObservable();
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Public methods
    // -----------------------------------------------------------------------------------------------------

    getData(guid: string, durationKey = 'week'): Observable<ZFSPoolDetailsResponseWrapper> {
        return this._httpClient.get(getBasePath() + `/api/zfs/pool/${guid}/details`, { params: { duration_key: durationKey } }).pipe(
            tap((response: ZFSPoolDetailsResponseWrapper) => {
                this._data.next(response);
            })
        );
    }

    setMuted(guid: string, muted: boolean): Observable<any> {
        const action = muted ? 'mute' : 'unmute';
        return this._httpClient.post(getBasePath() + `/api/zfs/pool/${guid}/${action}`, {});
    }

    /** Acknowledges the current errors, or clears the acknowledgment, then reloads the details. */
    setAcknowledged(guid: string, acknowledged: boolean, durationKey = 'week'): Observable<any> {
        const action = acknowledged ? 'acknowledge' : 'unacknowledge';
        return this._httpClient.post(getBasePath() + `/api/zfs/pool/${guid}/${action}`, {}).pipe(switchMap(() => this.getData(guid, durationKey)));
    }

    setLabel(guid: string, label: string): Observable<any> {
        return this._httpClient.post(getBasePath() + `/api/zfs/pool/${guid}/label`, { label });
    }
}
