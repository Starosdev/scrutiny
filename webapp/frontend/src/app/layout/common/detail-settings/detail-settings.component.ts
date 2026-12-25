import { Component, inject, ChangeDetectionStrategy } from '@angular/core';
import { firstValueFrom, Observable } from 'rxjs';
import { DetailService } from 'app/modules/detail/detail.service';
import { MatDialogRef, MAT_DIALOG_DATA, MatDialogTitle, MatDialogContent, MatDialogActions, MatDialogClose } from '@angular/material/dialog';
import { CdkScrollable } from '@angular/cdk/scrolling';
import { ReactiveFormsModule, FormsModule } from '@angular/forms';
import { MatFormField, MatLabel, MatHint } from '@angular/material/form-field';
import { MatInput } from '@angular/material/input';
import { MatSelect } from '@angular/material/select';
import { MatOption } from '@angular/material/autocomplete';
import { MatButton } from '@angular/material/button';

@Component({
    selector: 'app-detail-settings',
    templateUrl: './detail-settings.component.html',
    styleUrls: ['./detail-settings.component.scss'],
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [
        MatDialogTitle,
        CdkScrollable,
        MatDialogContent,
        ReactiveFormsModule,
        FormsModule,
        MatFormField,
        MatLabel,
        MatInput,
        MatHint,
        MatSelect,
        MatOption,
        MatDialogActions,
        MatButton,
        MatDialogClose,
    ],
})
export class DetailSettingsComponent {
    private readonly dialog = inject(MatDialogRef<DetailSettingsComponent>);
    private readonly service = inject(DetailService);
    saving = false;
    changed = false;
    failed: string[] = [];

    data = inject<{
        deviceId: string;
        curMuted: boolean;
        curLabel: string;
        curMissedPingTimeoutOverride: number;
        globalMissedPingTimeout: number;
    }>(MAT_DIALOG_DATA);

    muted: boolean;
    label: string;
    missedPingTimeoutOverride: number;

    async save(): Promise<void> {
        if (this.saving) return;
        this.failed = [];
        this.saving = true;
        this.dialog.disableClose = true;
        const data = this.data;
        const writes: Promise<void>[] = [];
        if (this.muted !== data.curMuted) {
            writes.push(
                this.write('Notifications', this.service.setMuted(data.deviceId, this.muted), () => {
                    data.curMuted = this.muted;
                })
            );
        }
        if (this.label !== (data.curLabel || '')) {
            writes.push(
                this.write('Custom label', this.service.setLabel(data.deviceId, this.label), () => {
                    data.curLabel = this.label;
                })
            );
        }
        if (this.missedPingTimeoutOverride !== (data.curMissedPingTimeoutOverride || 0)) {
            writes.push(
                this.write('Missed ping timeout', this.service.setMissedPingTimeout(data.deviceId, this.missedPingTimeoutOverride), () => {
                    data.curMissedPingTimeoutOverride = this.missedPingTimeoutOverride;
                })
            );
        }
        await Promise.all(writes);
        this.saving = false;
        this.dialog.disableClose = false;
        if (!this.failed.length) this.dialog.close();
    }

    private async write(field: string, request: Observable<{ success: boolean }>, accept: () => void): Promise<void> {
        const result = await firstValueFrom(request).catch(() => null);
        if (!result?.success) {
            this.failed.push(field);
            return;
        }
        accept();
        this.changed = true;
    }

    constructor() {
        const data = this.data;

        this.muted = data.curMuted;
        this.label = data.curLabel || '';
        this.missedPingTimeoutOverride = data.curMissedPingTimeoutOverride || 0;
    }
}
