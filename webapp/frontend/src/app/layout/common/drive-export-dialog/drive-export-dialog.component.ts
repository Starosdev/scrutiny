import { ChangeDetectionStrategy, Component, DOCUMENT, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatButton } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogClose, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormField, MatLabel } from '@angular/material/form-field';
import { MatInput } from '@angular/material/input';
import { takeUntil } from 'rxjs';
import { DetailService } from 'app/modules/detail/detail.service';

export interface DriveExportData {
    drives: { id: string; title: string }[];
}

@Component({
    selector: 'drive-export-dialog',
    templateUrl: './drive-export-dialog.component.html',
    changeDetection: ChangeDetectionStrategy.OnPush,
    imports: [FormsModule, MatDialogTitle, MatDialogContent, MatDialogActions, MatDialogClose, MatButton, MatFormField, MatLabel, MatInput],
})
export class DriveExportDialogComponent {
    readonly data = inject<DriveExportData>(MAT_DIALOG_DATA);
    private readonly dialogRef = inject<MatDialogRef<DriveExportDialogComponent>>(MatDialogRef);
    private readonly details = inject(DetailService);
    private readonly doc = inject(DOCUMENT);

    // The server refuses more drives in one file.
    readonly limit = 50;
    readonly period = signal('forever');
    readonly state = signal<'ready' | 'running' | 'failed'>('ready');

    run(): void {
        if (this.state() === 'running' || this.data.drives.length > this.limit) return;
        this.state.set('running');
        this.details
            .exportDrives(
                this.data.drives.map((drive) => drive.id),
                this.period()
            )
            // Closing the dialog cancels the download.
            .pipe(takeUntil(this.dialogRef.beforeClosed()))
            .subscribe({
                next: (file) => {
                    this.save(file);
                    this.dialogRef.close();
                },
                error: () => this.state.set('failed'),
            });
    }

    private save(file: Blob): void {
        const url = URL.createObjectURL(file);
        const link = this.doc.createElement('a');
        link.href = url;
        link.download = `scrutiny-export-${new Date().toISOString().slice(0, 10)}.json`;
        link.click();
        // The browser may start reading the file after click() returns.
        setTimeout(() => URL.revokeObjectURL(url), 60_000);
    }
}
