import { Component, inject, signal, computed, ChangeDetectionStrategy, afterRenderEffect } from '@angular/core';
import { AsyncPipe, DatePipe, DOCUMENT } from '@angular/common';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { toSignal, toObservable } from '@angular/core/rxjs-interop';
import { of, switchMap, catchError, map, startWith } from 'rxjs';
import { MatDialog } from '@angular/material/dialog';
import { MatPaginator } from '@angular/material/paginator';
import { MatIcon } from '@angular/material/icon';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { DeviceSummaryModel } from 'app/core/models/device-summary-model';
import { DeviceSummaryPage, DriveHealth } from 'app/core/models/device-summary-response-wrapper';
import { DriveExportData, DriveExportDialogComponent } from 'app/layout/common/drive-export-dialog/drive-export-dialog.component';
import { FileSizePipe } from 'app/shared/file-size.pipe';
import { TemperaturePipe } from 'app/shared/temperature.pipe';
import { DeviceTitlePipe } from 'app/shared/device-title.pipe';
import { DetailService } from '../../detail/detail.service';
import { DashboardService } from '../dashboard.service';
import { DashboardComponent } from '../dashboard.component';
import { RegisterState, RegisterQuery, defaultQuery } from './register-state.service';
import { DriveBulkAction, DriveBulkDialogComponent } from './drive-bulk-dialog.component';
import { driveHealth, healthLabels, counters } from './drive-health';
import { StorageOverviewComponent } from '../../storage/storage-overview.component';

@Component({
    selector: 'drive-register',
    imports: [AsyncPipe, RouterLink, MatIcon, MatPaginator, FormsModule, FileSizePipe, TemperaturePipe, DatePipe, DashboardComponent, StorageOverviewComponent],
    templateUrl: './drive-register.component.html',
    styleUrl: './drive-register.component.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class DriveRegisterComponent {
    readonly state = inject(RegisterState);
    private readonly service = inject(DashboardService);
    private readonly router = inject(Router);
    private readonly doc = inject(DOCUMENT);
    private readonly dialog = inject(MatDialog);
    readonly config = toSignal(inject(ScrutinyConfigService).config$);
    readonly overview = inject(ActivatedRoute).snapshot.routeConfig?.path === 'mobile-home';
    readonly query = this.overview ? signal(defaultQuery) : this.state.query;
    readonly view = this.overview ? signal<'list'>('list') : this.state.view;
    readonly labels = healthLabels;
    readonly counters = counters;
    readonly statuses: DriveHealth[] = ['failed', 'unknown', 'passed'];
    readonly selected = this.state.selected;
    private readonly details = inject(DetailService);
    // Fetch current risk for selected drives only while comparing.
    readonly risks = computed(() =>
        this.selected().map(({ device }) =>
            this.details.getReplacementRisk(device.device_id).pipe(
                map(({ data, success }) => (success && data?.score != null ? data.score + '/100' : 'Unavailable')),
                catchError(() => of('Unavailable'))
            )
        )
    );
    readonly filtersOpen = signal(false);
    readonly viewsOpen = signal(false);
    readonly comparing = this.overview ? signal(false) : this.state.comparing;
    // Separate from the comparison, which holds at most four drives.
    readonly managing = signal(false);
    readonly managed = signal<DeviceSummaryModel[]>([]);
    readonly managedIds = computed(() => new Set(this.managed().map((item) => item.device.device_id)));
    readonly pageManaged = computed(() => this.rows().length > 0 && this.rows().every((row) => this.managedIds().has(row.item.device.device_id)));
    readonly hostPage = signal(0);
    readonly searchText = signal(this.query().search);
    readonly isList = computed(() => this.view() === 'list' || this.view() === 'compare');
    private readonly request = computed(() => (this.isList() ? { view: 'list', query: this.query() } : { view: this.view(), query: this.query() }));
    readonly response = toSignal(
        toObservable(this.request).pipe(
            switchMap(({ view, query }) =>
                this.service
                    .getSummaryPage(
                        view === 'list'
                            ? { page: query.page, pageSize: 25, archived: query.archived, sort: query.sort, display: 'label', register: query }
                            : { page: 1, groupBy: 'host' }
                    )
                    .pipe(
                        map((page: DeviceSummaryPage) => ({ page, error: false })),
                        catchError(() => of({ page: null, error: true })),
                        startWith({ page: null, error: false })
                    )
            )
        )
    );
    readonly page = computed(() => this.response()?.page);
    readonly pagination = computed(() => this.page()?.pagination);
    readonly meta = computed(() => this.pagination()?.register);
    readonly rows = computed(() => {
        const data = this.page()?.summary ?? {};
        const q = this.query();
        const meta = this.meta();
        const order = meta?.order ?? Object.keys(data);
        const rows = order
            .filter((id) => !!data[id])
            .map((id) => {
                const item = data[id];
                return { id, item, ...driveHealth(item, this.config()?.metrics?.status_threshold) };
            });
        if (meta) return rows;
        // Older servers ignore register filters. Never describe these matches as fleet-wide.
        return rows.filter(({ health, item }) => {
            const d = item.device;
            return (
                !!d.archived === q.archived &&
                (!q.health || health === q.health) &&
                (!q.notReporting || item.stale) &&
                (!q.host || d.host_id === q.host) &&
                [d.host_id, d.label, d.device_name, d.model_name, d.device_id].some((value) => value?.toLowerCase().includes(q.search.toLowerCase()) || !q.search)
            );
        });
    });
    readonly visible = computed(() => (this.overview ? this.rows().filter((row) => row.health !== 'passed') : this.rows()));
    readonly hosts = computed(() => this.meta()?.hosts.slice(this.hostPage() * 10, this.hostPage() * 10 + 10) ?? []);
    readonly ids = computed(() => this.selected().map((item) => item.device.device_id));

    constructor() {
        afterRenderEffect(() => {
            if (this.view() !== 'compare' && !this.page()) return;
            const last = Math.max(this.pagination()?.total_pages ?? 1, 1);
            if (this.pagination() && this.isList() && this.query().page > last) {
                this.filter({ page: last });
                return;
            }
            if (!this.state.focusId) return;
            const target = this.doc.getElementById('drive-' + this.state.focusId);
            const shell = this.doc.querySelector('register-shell');
            if (target && shell) {
                shell.scrollTop = this.state.scroll;
                target.focus({ preventScroll: true });
                target.scrollIntoView({ block: 'nearest' });
            }
            this.state.focusId = '';
        });
    }

    title(item: DeviceSummaryModel): string {
        const d = item.device;
        return d.label || DeviceTitlePipe.deviceTitleForType(d, this.config()?.dashboard_display) || d.device_name || d.model_name || d.device_id;
    }

    filter(patch: Partial<RegisterQuery>): void {
        this.query.update((q) => ({ ...q, page: 1, ...patch }));
        if (patch.archived !== undefined) {
            this.selected.set([]);
            this.managed.set([]);
            this.hostPage.set(0);
        }
    }

    clear(): void {
        this.searchText.set('');
        this.filter({ search: '', health: '', host: '', notReporting: false });
    }

    reload(): void {
        this.query.update((q) => ({ ...q }));
    }

    select(item: DeviceSummaryModel): void {
        const id = item.device.device_id;
        this.selected.update((items) => (items.some((x) => x.device.device_id === id) ? items.filter((x) => x.device.device_id !== id) : [...items, item].slice(0, 4)));
    }

    toggleComparing(): void {
        this.comparing.set(!this.comparing());
        this.managing.set(false);
        this.managed.set([]);
    }

    toggleManaging(): void {
        this.managing.set(!this.managing());
        this.managed.set([]);
        this.comparing.set(false);
    }

    manage(item: DeviceSummaryModel): void {
        const id = item.device.device_id;
        this.managed.update((items) => (this.managedIds().has(id) ? items.filter((x) => x.device.device_id !== id) : [...items, item]));
    }

    managePage(): void {
        const page = this.rows().map((row) => row.item);
        const ids = new Set(page.map((item) => item.device.device_id));
        const others = this.managed().filter((item) => !ids.has(item.device.device_id));
        this.managed.set(this.pageManaged() ? others : [...others, ...page]);
    }

    private managedDrives(): DriveExportData['drives'] {
        return this.managed().map((item) => ({
            id: item.device.device_id,
            title: [this.title(item), item.device.host_id, item.device.device_name].filter(Boolean).join(' / '),
        }));
    }

    exportManaged(): void {
        this.dialog.open<DriveExportDialogComponent, DriveExportData>(DriveExportDialogComponent, {
            width: '520px',
            maxWidth: '95vw',
            data: { drives: this.managedDrives() },
        });
    }

    runManaged(action: DriveBulkAction): void {
        const drives = this.managedDrives();
        this.dialog
            .open<DriveBulkDialogComponent, unknown, string[]>(DriveBulkDialogComponent, {
                width: '520px',
                maxWidth: '95vw',
                // Browser Back during a run would hide which drives already changed.
                closeOnNavigation: false,
                data: { action, drives },
            })
            .afterClosed()
            .subscribe((changed) => {
                if (!changed?.length) return;
                this.managed.update((items) => items.filter((item) => !changed.includes(item.device.device_id)));
                this.state.clearComparison();
                this.reload();
            });
    }

    remember(id: string): void {
        this.state.returnTo = this.router.url.split(/[?#]/)[0];
        this.state.fromComparison = this.view() === 'compare';
        this.state.order = this.state.fromComparison ? this.ids() : this.visible().map((row) => row.id);
        this.state.focusId = id;
        this.state.scroll = this.doc.querySelector('register-shell')?.scrollTop ?? 0;
    }

    health(item: DeviceSummaryModel): string {
        return healthLabels[driveHealth(item, this.config()?.metrics?.status_threshold).health];
    }
}
