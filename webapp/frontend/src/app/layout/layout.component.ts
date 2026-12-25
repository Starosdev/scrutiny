import { RegisterState } from 'app/modules/dashboard/register/register-state.service';
import { RegisterShellComponent } from './layouts/register/register-shell.component';
import { InterfaceService } from 'app/core/interface.service';
import { Component, OnDestroy, OnInit, ViewEncapsulation, DOCUMENT, inject, ChangeDetectionStrategy } from '@angular/core';

import { ActivatedRoute, NavigationEnd, Router } from '@angular/router';
import { MatSlideToggleChange as MatSlideToggleChange } from '@angular/material/slide-toggle';
import { Subject } from 'rxjs';
import { filter, takeUntil } from 'rxjs/operators';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { TreoDrawerService } from '@treo/components/drawer';
import { TreoMediaWatcherService } from '@treo/services/media-watcher';
import { Layout } from 'app/layout/layout.types';
import { AppConfig, Theme } from 'app/core/config/app.config';
import { EmptyLayoutComponent } from './layouts/empty/empty.component';
import { MaterialLayoutComponent } from './layouts/horizontal/material/material.component';
import { MobileLayoutComponent } from './layouts/mobile/mobile-layout.component';

@Component({
    providers: [RegisterState],
    selector: 'layout',
    templateUrl: './layout.component.html',
    styleUrls: ['./layout.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [RegisterShellComponent, EmptyLayoutComponent, MaterialLayoutComponent, MobileLayoutComponent],
})
export class LayoutComponent implements OnInit, OnDestroy {
    readonly ui = inject(InterfaceService);
    private readonly _activatedRoute = inject(ActivatedRoute);
    private readonly _scrutinyConfigService = inject(ScrutinyConfigService);
    private readonly _treoDrawerService = inject(TreoDrawerService);
    private readonly _document = inject(DOCUMENT);
    private readonly _router = inject(Router);
    private readonly _treoMediaWatcherService = inject(TreoMediaWatcherService);

    config: AppConfig;
    layout: Layout;
    theme: Theme;

    // Private
    private _isMobile: boolean = false;
    private readonly _unsubscribeAll: Subject<void>;
    private readonly media = window.matchMedia('(prefers-color-scheme: dark)');
    private readonly onSystemTheme = (): void => {
        if (this.config?.theme === 'system') {
            this._document.body.classList.toggle('treo-theme-dark', this.media.matches);
            this._document.body.classList.toggle('treo-theme-light', !this.media.matches);
        }
    };

    /**
     * Constructor
     *
     * @param {ActivatedRoute} _activatedRoute
     * @param {ScrutinyConfigService} _scrutinyConfigService
     * @param {TreoDrawerService} _treoDrawerService
     * @param {DOCUMENT} _document
     * @param {Router} _router
     */
    constructor() {
        // Set the private defaults
        this._unsubscribeAll = new Subject();

        this.media.addEventListener('change', this.onSystemTheme);
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Lifecycle hooks
    // -----------------------------------------------------------------------------------------------------

    /**
     * On init
     */
    ngOnInit(): void {
        // Subscribe to config changes
        this._scrutinyConfigService.config$.pipe(takeUntil(this._unsubscribeAll)).subscribe((config: AppConfig) => {
            // Store the config
            this.config = config;

            // Store the theme
            this.theme = config.theme;

            // Update the selected theme class name on body
            const themeName = 'treo-theme-' + this.determineTheme(config);
            const toRemove: string[] = [];
            this._document.body.classList.forEach((className: string) => {
                if (className.startsWith('treo-theme-') && className !== themeName) {
                    toRemove.push(className);
                }
            });
            toRemove.forEach((cls: string) => this._document.body.classList.remove(cls));
            this._document.body.classList.add(themeName);

            // Update the layout
            this._updateLayout();
        });

        // Subscribe to NavigationEnd event
        this._router.events
            .pipe(
                filter((event) => event instanceof NavigationEnd),
                takeUntil(this._unsubscribeAll)
            )
            .subscribe(() => {
                // Update the layout
                this._updateLayout();
            });

        // Subscribe to media changes to detect mobile breakpoint
        this._treoMediaWatcherService.onMediaChange$.pipe(takeUntil(this._unsubscribeAll)).subscribe(({ matchingAliases }) => {
            this._isMobile = matchingAliases.includes('lt-md');
            this._updateLayout();
        });
    }

    /**
     * On destroy
     */
    ngOnDestroy(): void {
        this.media.removeEventListener('change', this.onSystemTheme);
        // Unsubscribe from all subscriptions
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Private methods
    // -----------------------------------------------------------------------------------------------------

    /**
     * Checks if theme should be set to dark based on config & system settings
     */
    private determineTheme(config: AppConfig): string {
        if (config.theme === 'system') {
            return this.media.matches ? 'dark' : 'light';
        } else {
            return config.theme;
        }
    }

    /**
     * Update the selected layout
     */
    private _updateLayout(): void {
        if (!this.config) {
            return;
        }

        // Get the current activated route
        let route = this._activatedRoute;
        while (route.firstChild) {
            route = route.firstChild;
        }

        // 1. Set the layout from the config
        this.layout = this.config.layout;

        // 2. Get the query parameter from the current route and
        // set the layout and save the layout to the config
        const layoutFromQueryParam = route.snapshot.queryParamMap.get('layout') as Layout;
        if (layoutFromQueryParam) {
            this.config.layout = this.layout = layoutFromQueryParam;
        }

        // 3. Iterate through the paths and change the layout as we find
        // a config for it.
        //
        // The reason we do this is that there might be empty grouping
        // paths or componentless routes along the path. Because of that,
        // we cannot just assume that the layout configuration will be
        // in the last path's config or in the first path's config.
        //
        // So, we get all the paths that matched starting from root all
        // the way to the current activated route, walk through them one
        // by one and change the layout as we find the layout config. This
        // way, layout configuration can live anywhere within the path and
        // we won't miss it.
        //
        // Also, this will allow overriding the layout in any time so we
        // can have different layouts for different routes.
        const paths = route.pathFromRoot;
        paths.forEach((path) => {
            // Check if there is a 'layout' data
            if (path.routeConfig && path.routeConfig.data && path.routeConfig.data.layout) {
                // Set the layout
                this.layout = path.routeConfig.data.layout;
            }
        });

        if (this._isMobile) {
            this.layout = 'mobile';
        }
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Public methods
    // -----------------------------------------------------------------------------------------------------

    /**
     * Set the layout on the config
     *
     * @param layout
     */
    setLayout(layout: Layout): void {
        // Clear the 'layout' query param to allow layout changes
        this._router
            .navigate([], {
                queryParams: {
                    layout: null,
                },
                queryParamsHandling: 'merge',
            })
            .then(() => {
                // Set the config
                this._scrutinyConfigService.config = { layout };
            });
    }

    /**
     * Set the theme on the config
     *
     * @param change
     */
    setTheme(change: MatSlideToggleChange): void {
        this._scrutinyConfigService.config = { theme: change.checked ? 'dark' : 'light' };
    }
}
