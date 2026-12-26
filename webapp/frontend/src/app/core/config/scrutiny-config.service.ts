import { Injectable, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { TREO_APP_CONFIG } from '@treo/services/config/config.constants';
import { BehaviorSubject, EMPTY, Observable, Subject } from 'rxjs';
import { getBasePath } from '../../app.routing';
import { catchError, concatMap, map, tap } from 'rxjs/operators';
import { AppConfig } from './app.config';
import { merge } from 'lodash';

@Injectable({
    providedIn: 'root',
})
export class ScrutinyConfigService {
    readonly saveFailed = signal(false);
    readonly loadFailed = signal(false);
    private readonly _httpClient = inject(HttpClient);

    // Private
    private readonly _config: BehaviorSubject<AppConfig>;
    private readonly _defaultConfig: AppConfig;
    private readonly _saves = new Subject<AppConfig>();
    private _hasLoadedRemoteConfig = false;

    constructor() {
        const defaultConfig = inject<AppConfig>(TREO_APP_CONFIG);

        // Set the private defaults
        this._defaultConfig = merge({}, defaultConfig);
        this._config = new BehaviorSubject(this._defaultConfig);

        // One save at a time, so a save never reads settings that an earlier save is about to change.
        this._saves
            .pipe(
                concatMap((value) =>
                    this._save(value).pipe(
                        catchError((error) => {
                            this.saveFailed.set(true);
                            console.error('Failed to save settings:', error);
                            return EMPTY;
                        })
                    )
                )
            )
            .subscribe();
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Accessors
    // -----------------------------------------------------------------------------------------------------

    /**
     * Setter & getter for config
     */
    set config(value: AppConfig) {
        // get the current config, merge the new values, and then submit. (setTheme only sets a single key, not the whole obj)
        // Optimistic update: apply changes immediately for responsive UI
        this._config.next(merge({}, this._config.getValue(), value));

        this._saves.next(value);
    }

    get config$(): Observable<AppConfig> {
        if (!this._hasLoadedRemoteConfig) {
            this._hasLoadedRemoteConfig = true;

            // Kick off the initial load as a side effect
            this._httpClient
                .get(getBasePath() + '/api/settings')
                .pipe(
                    map((response: any) => {
                        const merged = this._mergeWithDefaults(this._defaultConfig, response.settings);
                        return {
                            ...merged,
                            server_version: response.server_version,
                            collector_trigger_enabled: response.collector_trigger_enabled,
                            zfs_pool_modifications_allowed: response.zfs_pool_modifications_allowed ?? false,
                            uptime_kuma_config: response.uptime_kuma_config,
                            auto_archive_stale_days_config: response.auto_archive_stale_days_config,
                        };
                    }),
                    tap((settings: AppConfig) => {
                        this.loadFailed.set(false);
                        this._config.next(settings);
                    })
                )
                .subscribe({
                    error: (error) => {
                        // Let the next subscriber, such as the settings dialog, try again.
                        this._hasLoadedRemoteConfig = false;
                        this.loadFailed.set(true);
                        console.error('Failed to load settings:', error);
                    },
                });
        }

        // Always return the BehaviorSubject so subscribers stay alive for future updates
        return this._config.asObservable();
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Public methods
    // -----------------------------------------------------------------------------------------------------

    /**
     * Resets the config to the default
     */
    reset(): void {
        // Set the config
        this.config = this._defaultConfig;
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Private methods
    // -----------------------------------------------------------------------------------------------------

    /**
     * The API replaces every setting, so apply the change to the settings saved on the server.
     * This page may still hold the defaults or an old copy.
     */
    private _save(value: AppConfig): Observable<AppConfig> {
        const url = getBasePath() + '/api/settings';
        return this._httpClient.get(url).pipe(
            concatMap((saved: any) => {
                if (!saved?.settings) {
                    throw new Error('The settings response has no settings');
                }
                return this._httpClient.post(url, merge({}, saved.settings, value));
            }),
            map((response: any) => {
                const merged = this._mergeWithDefaults(this._defaultConfig, response.settings);
                // Preserve server-capability flags. These are not part of saved
                // settings, so fall back to the current config when the save
                // response omits them, otherwise the "Run collectors" button
                // (gated on collector_trigger_enabled) vanishes after any save.
                const current = this._config.getValue();
                return {
                    ...merged,
                    server_version: response.server_version ?? current.server_version,
                    collector_trigger_enabled: response.collector_trigger_enabled ?? current.collector_trigger_enabled,
                    zfs_pool_modifications_allowed: response.zfs_pool_modifications_allowed ?? current.zfs_pool_modifications_allowed ?? false,
                    uptime_kuma_config: response.uptime_kuma_config ?? current.uptime_kuma_config,
                    auto_archive_stale_days_config: response.auto_archive_stale_days_config ?? current.auto_archive_stale_days_config,
                };
            }),
            tap((settings: AppConfig) => {
                this.saveFailed.set(false);
                this._config.next(settings);
            })
        );
    }

    /**
     * Deep-merges API settings over defaults, treating empty strings, null,
     * and undefined as "missing" (keeps the default value).
     * Cannot use lodash merge because it treats "" as a valid override.
     */
    private _mergeWithDefaults(defaults: any, api: any): any {
        if (!api || typeof api !== 'object') {
            return { ...defaults };
        }
        const result = { ...defaults };

        // For keys in defaults: use API value unless it's empty/null/undefined
        for (const key of Object.keys(result)) {
            if (!(key in api)) {
                continue;
            }
            const apiVal = api[key];
            const defVal = result[key];

            // Recurse into nested objects (but not arrays)
            if (defVal && typeof defVal === 'object' && !Array.isArray(defVal) && apiVal && typeof apiVal === 'object' && !Array.isArray(apiVal)) {
                result[key] = this._mergeWithDefaults(defVal, apiVal);
            } else if (apiVal === '' || apiVal === null || apiVal === undefined) {
                // Keep the default — API value is empty/missing
            } else {
                result[key] = apiVal;
            }
        }

        // Carry over API keys not present in defaults (e.g. when defaults is partial)
        for (const key of Object.keys(api)) {
            if (!(key in result)) {
                result[key] = api[key];
            }
        }

        return result;
    }
}
