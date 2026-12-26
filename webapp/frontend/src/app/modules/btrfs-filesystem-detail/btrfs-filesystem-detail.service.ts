import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { BehaviorSubject, Observable } from 'rxjs';
import { switchMap, tap } from 'rxjs/operators';
import { getBasePath } from 'app/app.routing';
import { BtrfsFilesystemDetailsResponseWrapper } from 'app/core/models/btrfs-filesystem-summary-model';

@Injectable({
    providedIn: 'root',
})
export class BtrfsFilesystemDetailService {
    private readonly _httpClient = inject(HttpClient);

    private readonly _data: BehaviorSubject<BtrfsFilesystemDetailsResponseWrapper>;

    constructor() {
        this._data = new BehaviorSubject(null);
    }

    get data$(): Observable<BtrfsFilesystemDetailsResponseWrapper> {
        return this._data.asObservable();
    }

    getData(uuid: string, durationKey = 'week'): Observable<BtrfsFilesystemDetailsResponseWrapper> {
        return this._httpClient
            .get(getBasePath() + `/api/btrfs/filesystem/${uuid}/details`, { params: { duration_key: durationKey } })
            .pipe(tap((response: BtrfsFilesystemDetailsResponseWrapper) => this._data.next(response)));
    }

    setMuted(uuid: string, muted: boolean): Observable<any> {
        return this._httpClient.post(getBasePath() + `/api/btrfs/filesystem/${uuid}/${muted ? 'mute' : 'unmute'}`, {});
    }

    /** Acknowledges the current errors, or clears the acknowledgment, then reloads the details. */
    setAcknowledged(uuid: string, acknowledged: boolean, durationKey = 'week'): Observable<any> {
        const action = acknowledged ? 'acknowledge' : 'unacknowledge';
        return this._httpClient.post(getBasePath() + `/api/btrfs/filesystem/${uuid}/${action}`, {}).pipe(switchMap(() => this.getData(uuid, durationKey)));
    }

    setLabel(uuid: string, label: string): Observable<any> {
        return this._httpClient.post(getBasePath() + `/api/btrfs/filesystem/${uuid}/label`, { label });
    }
}
