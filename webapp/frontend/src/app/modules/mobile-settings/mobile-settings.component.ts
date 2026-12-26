import { InterfaceService } from 'app/core/interface.service';
import { AsyncPipe } from '@angular/common';
import { Component, ViewEncapsulation, inject, ChangeDetectionStrategy } from '@angular/core';
import { MatDialog } from '@angular/material/dialog';
import { DashboardSettingsComponent } from 'app/layout/common/dashboard-settings/dashboard-settings.component';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { MatButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { RouterLink } from '@angular/router';
import { getVersionUrl } from 'app/shared/release-url.utils';

@Component({
    selector: 'mobile-settings',
    templateUrl: './mobile-settings.component.html',
    styleUrls: ['./mobile-settings.component.scss'],
    encapsulation: ViewEncapsulation.None,
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [AsyncPipe, MatButton, MatIcon, RouterLink],
})
export class MobileSettingsComponent {
    private readonly dialog = inject(MatDialog);

    readonly config$ = inject(ScrutinyConfigService).config$;

    readonly ui = inject(InterfaceService);
    readonly getVersionUrl = getVersionUrl;
    readonly sections = [
        ['Display', 'Appearance, units and card layout'],
        ['Health and alerts', 'Status thresholds, collectors, notifications and quiet hours'],
        ['Scheduled reports', 'Delivery times and exports'],
        ['SMART overrides', 'Exceptions for individual attributes'],
        ['Notification channels', 'Destinations and test messages'],
        ['Navigation', 'Storage and workload links'],
    ];

    openSettings(section = ''): void {
        if (section) {
            this.dialog.open(DashboardSettingsComponent, {
                data: { section },
                width: '860px',
                maxWidth: '100vw',
                maxHeight: '100dvh',
                panelClass: 'register-settings',
            });

            return;
        }
        this.dialog.open(DashboardSettingsComponent, {
            width: '100vw',
            maxWidth: '100vw',
            height: '100vh',
            panelClass: 'mobile-settings-dialog',
        });
    }
}
