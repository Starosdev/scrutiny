import { Injectable, signal } from '@angular/core';
import { DashboardSort } from 'app/core/config/app.config';
import { DeviceSummaryModel } from 'app/core/models/device-summary-model';
import { DriveHealth } from 'app/core/models/device-summary-response-wrapper';

export type RegisterView = 'list' | 'cards' | 'temperature' | 'compare';
export interface RegisterQuery {
    page: number;
    search: string;
    host: string;
    health: DriveHealth | '';
    notReporting: boolean;
    archived: boolean;
    sort: DashboardSort;
}

export const defaultQuery: RegisterQuery = { page: 1, search: '', host: '', health: '', notReporting: false, archived: false, sort: 'status_desc' };

@Injectable()
export class RegisterState {
    readonly query = signal(defaultQuery);
    readonly view = signal<RegisterView>('list');
    readonly selected = signal<DeviceSummaryModel[]>([]);
    readonly comparing = signal(false);
    fromComparison = false;
    order: string[] = [];
    returnTo = '/dashboard';
    focusId = '';
    scroll = 0;

    clearComparison(): void {
        this.selected.set([]);
        this.comparing.set(false);
        if (this.view() === 'compare') this.view.set('list');
        if (this.fromComparison) {
            this.fromComparison = false;
            this.order = [];
            this.focusId = '';
        }
    }
}
