import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { Subject } from 'rxjs';
import { DetailService } from 'app/modules/detail/detail.service';
import { DriveExportDialogComponent } from './drive-export-dialog.component';

describe('DriveExportDialogComponent', () => {
    let response: Subject<Blob>;
    let closed: Subject<void>;
    let exportDrives: jasmine.Spy;
    let ref: { close: jasmine.Spy; beforeClosed: () => Subject<void> };
    let click: jasmine.Spy;

    const create = (count: number) => {
        response = new Subject();
        closed = new Subject();
        exportDrives = jasmine.createSpy('exportDrives').and.returnValue(response);
        ref = { close: jasmine.createSpy('close'), beforeClosed: () => closed };
        const drives = Array.from({ length: count }, (_, i) => ({ id: 'id-' + i, title: 'Drive ' + i }));
        TestBed.configureTestingModule({
            imports: [DriveExportDialogComponent],
            providers: [
                { provide: MAT_DIALOG_DATA, useValue: { drives } },
                { provide: MatDialogRef, useValue: ref },
                { provide: DetailService, useValue: { exportDrives } },
            ],
        });
        click = spyOn(HTMLAnchorElement.prototype, 'click');
        const fixture = TestBed.createComponent(DriveExportDialogComponent);
        fixture.detectChanges();
        return fixture;
    };
    const exportButton = (element: HTMLElement) => Array.from(element.querySelectorAll('button')).find((item) => item.textContent.trim() === 'Export')!;

    it('warns about serial numbers and saves the selected drives for the chosen period', () => {
        const fixture = create(2);
        expect(fixture.nativeElement.textContent).toContain('serial numbers');
        fixture.componentInstance.period.set('year');
        exportButton(fixture.nativeElement).click();
        // The spied anchor click must not swallow the button click above.
        expect(exportDrives).toHaveBeenCalledOnceWith(['id-0', 'id-1'], 'year');
        expect(click).not.toHaveBeenCalled();
        response.next(new Blob(['{}']));
        expect(click).toHaveBeenCalledTimes(1);
        expect(ref.close).toHaveBeenCalledTimes(1);
    });

    it('stays open after a failure and can try again', () => {
        const fixture = create(1);
        fixture.componentInstance.run();
        response.error(new Error('offline'));
        fixture.detectChanges();
        expect(fixture.nativeElement.querySelector('[role=alert]').textContent).toContain('Could not export');
        expect(ref.close).not.toHaveBeenCalled();
        expect(exportButton(fixture.nativeElement).disabled).toBeFalse();
    });

    it('saves nothing once the dialog is closed', () => {
        const fixture = create(1);
        fixture.componentInstance.run();
        closed.next();
        response.next(new Blob(['{}']));
        expect(click).not.toHaveBeenCalled();
    });

    it('refuses more drives than the server accepts', () => {
        const fixture = create(51);
        expect(exportButton(fixture.nativeElement).disabled).toBeTrue();
        fixture.componentInstance.run();
        expect(exportDrives).not.toHaveBeenCalled();
    });
});
