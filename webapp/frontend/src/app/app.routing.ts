import { inject } from '@angular/core';
import { InterfaceService } from 'app/core/interface.service';
import { Route } from '@angular/router';
import { LayoutComponent } from 'app/layout/layout.component';
import { EmptyLayoutComponent } from 'app/layout/layouts/empty/empty.component';
import { AuthGuard } from 'app/core/auth/auth.guard';

// @formatter:off
export function getAppBaseHref(): string {
    return getBasePath() + '/web';
}

// @formatter:off
// tslint:disable:max-line-length
export function getBasePath(): string {
    return window.location.pathname.split('/web').slice(0, 1)[0];
}

// @formatter:off
// tslint:disable:max-line-length
export const appRoutes: Route[] = [
    // Redirect empty path to '/example'
    { path: '', pathMatch: 'full', redirectTo: 'dashboard' },

    // Auth & landing routes (no guard, empty layout)
    {
        path: '',
        component: EmptyLayoutComponent,
        children: [
            { path: 'login', loadChildren: () => import('app/modules/auth/auth.module').then((m) => m.AuthModule) },
            { path: 'home', loadChildren: () => import('app/modules/landing/home/home.module').then((m) => m.LandingHomeModule) },
        ],
    },

    // Protected routes (guarded when auth is enabled)
    {
        path: '',
        component: LayoutComponent,
        canActivate: [AuthGuard],
        children: [
            ...['dashboard', 'mobile-drives', 'mobile-home'].map((path) => ({
                path,
                canMatch: [() => !inject(InterfaceService).classic],
                loadComponent: () => import('app/modules/dashboard/register/drive-register.component').then((m) => m.DriveRegisterComponent),
            })),
            {
                path: 'storage',
                canMatch: [() => !inject(InterfaceService).classic],
                loadComponent: () => import('app/modules/storage/storage-overview.component').then((m) => m.StorageOverviewComponent),
            },
            // Classic has individual storage pages and no combined overview.
            { path: 'storage', pathMatch: 'full', redirectTo: 'dashboard' },
            // Classic routes
            { path: 'dashboard', loadChildren: () => import('app/modules/dashboard/dashboard.module').then((m) => m.DashboardModule) },
            { path: 'device/:device_id', loadChildren: () => import('app/modules/detail/detail.module').then((m) => m.DetailModule) },

            // ZFS Pools
            { path: 'zfs-pools', loadChildren: () => import('app/modules/zfs-pools/zfs-pools.module').then((m) => m.ZFSPoolsModule) },
            { path: 'zfs-pool/:guid', loadChildren: () => import('app/modules/zfs-pool-detail/zfs-pool-detail.module').then((m) => m.ZFSPoolDetailModule) },
            { path: 'btrfs-filesystems', loadChildren: () => import('app/modules/btrfs-filesystems/btrfs-filesystems.module').then((m) => m.BtrfsFilesystemsModule) },
            {
                path: 'btrfs-filesystem/:uuid',
                loadChildren: () => import('app/modules/btrfs-filesystem-detail/btrfs-filesystem-detail.module').then((m) => m.BtrfsFilesystemDetailModule),
            },

            // MDADM RAID
            { path: 'mdadm', loadChildren: () => import('app/modules/mdadm/mdadm.module').then((m) => m.MDADMModule) },

            // Workload Insights
            { path: 'workload', loadChildren: () => import('app/modules/workload/workload.module').then((m) => m.WorkloadModule) },

            // SMART host management
            { path: 'hosts', loadChildren: () => import('app/modules/hosts/hosts.module').then((m) => m.HostsModule) },

            // Named API tokens
            { path: 'api-tokens', loadComponent: () => import('app/modules/api-tokens/api-tokens.component').then((m) => m.ApiTokensComponent) },

            // Mobile-only routes
            { path: 'mobile-home', loadChildren: () => import('app/modules/mobile-home/mobile-home.module').then((m) => m.MobileHomeModule) },
            { path: 'mobile-drives', loadChildren: () => import('app/modules/dashboard/dashboard.module').then((m) => m.DashboardModule) },
            { path: 'mobile-settings', loadChildren: () => import('app/modules/mobile-settings/mobile-settings.module').then((m) => m.MobileSettingsModule) },

            // 404 & Catch all
            // {path: '404-not-found', pathMatch: 'full', loadChildren: () => import('app/modules/admin/pages/errors/error-404/error-404.module').then(m => m.Error404Module)},
            // {path: '**', redirectTo: '404-not-found'}
        ],
    },
];
