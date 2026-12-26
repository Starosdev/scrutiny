import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { MatButton } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogClose, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormField, MatLabel } from '@angular/material/form-field';
import { MatInput } from '@angular/material/input';
import { catchError, concatMap, from, map, of } from 'rxjs';
import { DashboardDeviceArchiveDialogService } from 'app/layout/common/dashboard-device-archive-dialog/dashboard-device-archive-dialog.service';
import { DashboardDeviceDeleteDialogService } from 'app/layout/common/dashboard-device-delete-dialog/dashboard-device-delete-dialog.service';

export type DriveBulkAction = 'archive' | 'unarchive' | 'delete';
export interface DriveBulkData {
    action: DriveBulkAction;
    drives: { id: string; title: string }[];
}

/** Closes with the IDs of the drives that changed, or undefined when cancelled. */
@Component({
    selector: 'drive-bulk-dialog',
    templateUrl: './drive-bulk-dialog.component.html',
    changeDetection: ChangeDetectionStrategy.OnPush,
    imports: [FormsModule, MatDialogTitle, MatDialogContent, MatDialogActions, MatDialogClose, MatButton, MatFormField, MatLabel, MatInput],
})
export class DriveBulkDialogComponent {
    readonly data = inject<DriveBulkData>(MAT_DIALOG_DATA);
    private readonly dialogRef = inject<MatDialogRef<DriveBulkDialogComponent, string[]>>(MatDialogRef);
    private readonly destroyRef = inject(DestroyRef);
    private readonly archive = inject(DashboardDeviceArchiveDialogService);
    private readonly remove = inject(DashboardDeviceDeleteDialogService);

    readonly verb = { archive: 'Archive', unarchive: 'Unarchive', delete: 'Delete' }[this.data.action];
    readonly confirmation = signal('');
    readonly state = signal<'confirm' | 'running' | 'failed'>('confirm');
    readonly finished = signal(0);
    readonly failed = signal<DriveBulkData['drives']>([]);

    run(): void {
        const { action, drives } = this.data;
        if (this.state() !== 'confirm' || (action === 'delete' && this.confirmation() !== 'DELETE')) return;
        // Closing now would hide which drives already changed.
        this.dialogRef.disableClose = true;
        this.state.set('running');
        // One at a time: deleting a drive also deletes its history, which is slow on a large database.
        from(drives)
            .pipe(
                concatMap((drive) =>
                    this.request(action, drive.id).pipe(
                        map((result) => !!result?.success),
                        catchError(() => of(false)),
                        map((success) => ({ drive, success }))
                    )
                ),
                // Never go on deleting without a dialog that shows it.
                takeUntilDestroyed(this.destroyRef)
            )
            .subscribe({
                next: ({ drive, success }) => {
                    this.finished.update((count) => count + 1);
                    if (!success) this.failed.update((items) => [...items, drive]);
                },
                complete: () => {
                    if (this.finished() < drives.length) return;
                    if (this.failed().length) this.state.set('failed');
                    else this.close();
                },
            });
    }

    close(): void {
        const failed = this.failed();
        this.dialogRef.close(this.data.drives.filter((drive) => !failed.includes(drive)).map((drive) => drive.id));
    }

    private request(action: DriveBulkAction, id: string) {
        if (action === 'delete') return this.remove.deleteDevice(id);
        return action === 'archive' ? this.archive.archiveDevice(id) : this.archive.unarchiveDevice(id);
    }
}
