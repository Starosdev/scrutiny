import { APP_BASE_HREF } from '@angular/common';
import { TestBed } from '@angular/core/testing';
import { InterfaceService } from './interface.service';

describe('Interface selection', () => {
    function layout(base: string): InterfaceService {
        TestBed.resetTestingModule();
        TestBed.configureTestingModule({ providers: [{ provide: APP_BASE_HREF, useValue: base }] });
        return TestBed.inject(InterfaceService);
    }

    it('defaults to the register and scopes an explicit Classic choice to one installation', () => {
        const read = spyOn(Storage.prototype, 'getItem').and.callFake((key) => (key === 'scrutiny:interface:/secondary/web' ? 'classic' : null));
        expect(layout('/web').classic).toBeFalse();
        expect(layout('/secondary/web').classic).toBeTrue();
        read.and.returnValue('something else');
        expect(layout('/web').classic).toBeFalse();
    });

    it('works without storage and explains when a switch cannot persist', () => {
        spyOn(Storage.prototype, 'getItem').and.throwError('denied');
        spyOn(Storage.prototype, 'setItem').and.throwError('denied');
        const alert = spyOn(window, 'alert');
        const ui = layout('/web');
        expect(ui.classic).toBeFalse();
        ui.switchInterface();
        expect(alert).toHaveBeenCalled();
    });
});
