import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { Subject, of, throwError } from 'rxjs';
import { DashboardDeviceArchiveDialogService } from 'app/layout/common/dashboard-device-archive-dialog/dashboard-device-archive-dialog.service';
import { DashboardDeviceDeleteDialogService } from 'app/layout/common/dashboard-device-delete-dialog/dashboard-device-delete-dialog.service';
import { DriveBulkAction, DriveBulkDialogComponent } from './drive-bulk-dialog.component';

describe('DriveBulkDialogComponent', () => {
    let archive: jasmine.SpyObj<DashboardDeviceArchiveDialogService>;
    let remove: jasmine.SpyObj<DashboardDeviceDeleteDialogService>;
    let ref: { close: jasmine.Spy; disableClose: boolean };

    const create = (action: DriveBulkAction) => {
        archive = jasmine.createSpyObj('archive', ['archiveDevice', 'unarchiveDevice']);
        remove = jasmine.createSpyObj('remove', ['deleteDevice']);
        ref = { close: jasmine.createSpy('close'), disableClose: false };
        const drives = ['a', 'b', 'c'].map((id) => ({ id, title: 'Drive ' + id }));
        TestBed.configureTestingModule({
            imports: [DriveBulkDialogComponent],
            providers: [
                { provide: MAT_DIALOG_DATA, useValue: { action, drives } },
                { provide: MatDialogRef, useValue: ref },
                { provide: DashboardDeviceArchiveDialogService, useValue: archive },
                { provide: DashboardDeviceDeleteDialogService, useValue: remove },
            ],
        });
        const fixture = TestBed.createComponent(DriveBulkDialogComponent);
        fixture.detectChanges();
        return fixture;
    };
    const button = (element: HTMLElement, text: string) => Array.from(element.querySelectorAll('button')).find((item) => item.textContent.trim() === text)!;

    it('deletes nothing until DELETE is typed', () => {
        const fixture = create('delete');
        remove.deleteDevice.and.returnValue(of({ success: true }));
        expect(fixture.nativeElement.querySelector('ul').textContent).toContain('Drive b');
        expect(button(fixture.nativeElement, 'Delete').disabled).toBeTrue();
        fixture.componentInstance.confirmation.set('delete');
        fixture.componentInstance.run();
        expect(remove.deleteDevice).not.toHaveBeenCalled();
        fixture.componentInstance.confirmation.set('DELETE');
        fixture.detectChanges();
        button(fixture.nativeElement, 'Delete').click();
        expect(remove.deleteDevice.calls.allArgs()).toEqual([['a'], ['b'], ['c']]);
        expect(ref.close).toHaveBeenCalledOnceWith(['a', 'b', 'c']);
    });

    it('works through the drives one at a time and cannot be closed meanwhile', () => {
        const fixture = create('archive');
        const first = new Subject<{ success: boolean }>();
        archive.archiveDevice.and.returnValues(first, of({ success: true }), of({ success: true }));
        button(fixture.nativeElement, 'Archive').click();
        fixture.detectChanges();
        expect(archive.archiveDevice).toHaveBeenCalledOnceWith('a');
        expect(ref.disableClose).toBeTrue();
        expect(button(fixture.nativeElement, 'Cancel').disabled).toBeTrue();
        first.next({ success: true });
        first.complete();
        expect(ref.close).toHaveBeenCalledOnceWith(['a', 'b', 'c']);
    });

    it('sends no further requests once the dialog is gone', () => {
        const fixture = create('delete');
        const first = new Subject<{ success: boolean }>();
        remove.deleteDevice.and.returnValue(first);
        fixture.componentInstance.confirmation.set('DELETE');
        fixture.componentInstance.run();
        fixture.destroy();
        first.next({ success: true });
        first.complete();
        expect(remove.deleteDevice).toHaveBeenCalledOnceWith('a');
        expect(ref.close).not.toHaveBeenCalled();
    });

    it('goes on after a failure, names the drives that failed and reports only the others', () => {
        const fixture = create('unarchive');
        archive.unarchiveDevice.and.returnValues(
            of({ success: true }),
            throwError(() => new Error('offline')),
            of({ success: true })
        );
        fixture.componentInstance.run();
        fixture.detectChanges();
        expect(archive.unarchiveDevice).toHaveBeenCalledTimes(3);
        expect(ref.close).not.toHaveBeenCalled();
        expect(fixture.nativeElement.querySelector('[role=alert]').textContent).toContain('1 of 3');
        expect(fixture.nativeElement.querySelector('h2').textContent).toBe('Not every drive changed');
        expect(fixture.nativeElement.querySelector('ul').textContent.trim()).toBe('Drive b');
        button(fixture.nativeElement, 'Close').click();
        expect(ref.close).toHaveBeenCalledOnceWith(['a', 'c']);
    });
});
