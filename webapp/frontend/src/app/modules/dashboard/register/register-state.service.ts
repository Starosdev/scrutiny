import { Injectable, signal } from '@angular/core';
import { DashboardSort } from 'app/core/config/app.config';
import { DriveHealth } from 'app/core/models/device-summary-response-wrapper';

export type RegisterView = 'list' | 'cards' | 'temperature' | 'compare';
export interface RegisterQuery {
    page: number;
    search: string;
    host: string;
    health: DriveHealth | '';
    archived: boolean;
    sort: DashboardSort;
}

export const defaultQuery: RegisterQuery = { page: 1, search: '', host: '', health: '', archived: false, sort: 'status_desc' };

@Injectable()
export class RegisterState {
    readonly query = signal(defaultQuery);
    readonly view = signal<RegisterView>('list');
    order: string[] = [];
    returnTo = '/dashboard';
    focusId = '';
    scroll = 0;
}
