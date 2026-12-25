import { InterfaceService } from 'app/core/interface.service';
import { Injectable, inject } from '@angular/core';
import { ActivatedRouteSnapshot, Router, RouterStateSnapshot } from '@angular/router';
import { Observable, of } from 'rxjs';
import { catchError } from 'rxjs/operators';
import { ZFSPoolDetailService } from 'app/modules/zfs-pool-detail/zfs-pool-detail.service';
import { ZFSPoolDetailsResponseWrapper } from 'app/core/models/zfs-pool-summary-model';

@Injectable({
    providedIn: 'root',
})
export class ZFSPoolDetailResolver {
    private readonly _zfsPoolDetailService = inject(ZFSPoolDetailService);
    private readonly ui = inject(InterfaceService);
    private readonly _router = inject(Router);

    resolve(route: ActivatedRouteSnapshot, _state: RouterStateSnapshot): Observable<ZFSPoolDetailsResponseWrapper> {
        return this._zfsPoolDetailService.getData(route.params.guid).pipe(
            catchError((error) => {
                if (!this.ui.classic) throw error;
                console.error('Failed to load ZFS pool details:', error);
                this._router.navigate(['/zfs-pools']);
                return of(null);
            })
        );
    }
}
