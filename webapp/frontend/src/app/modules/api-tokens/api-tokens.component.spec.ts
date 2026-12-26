import { Clipboard } from '@angular/cdk/clipboard';
import { HttpErrorResponse } from '@angular/common/http';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { AuthService } from 'app/core/auth/auth.service';
import { of, throwError } from 'rxjs';
import { ApiTokensComponent } from './api-tokens.component';
import { ApiToken, ApiTokensService } from './api-tokens.service';

const token = (over: Partial<ApiToken> = {}): ApiToken => ({
    id: 1,
    name: 'nas',
    scope: 'collector',
    created_at: '2026-12-01T10:00:00Z',
    last_used_at: null,
    expires_at: null,
    revoked: false,
    ...over,
});

describe('ApiTokensComponent', () => {
    let service: jasmine.SpyObj<ApiTokensService>;
    let clipboard: jasmine.SpyObj<Clipboard>;
    let fixture: ComponentFixture<ApiTokensComponent>;
    const page = (): HTMLElement => fixture.nativeElement;

    const setup = (authEnabled = true): void => {
        TestBed.configureTestingModule({
            imports: [ApiTokensComponent],
            providers: [
                { provide: ApiTokensService, useValue: service },
                { provide: Clipboard, useValue: clipboard },
                { provide: AuthService, useValue: { authEnabled } },
            ],
        });
        fixture = TestBed.createComponent(ApiTokensComponent);
        fixture.detectChanges();
    };

    beforeEach(() => {
        service = jasmine.createSpyObj('ApiTokensService', ['list', 'create', 'revoke']);
        clipboard = jasmine.createSpyObj('Clipboard', ['copy']);
        service.list.and.returnValue(of({ tokens: [token()] }));
        service.create.and.returnValue(of({ token: 'plain-secret', api_token: token() }));
        service.revoke.and.returnValue(of({}));
    });

    it('shows each token with its state and offers Revoke unless already revoked', () => {
        service.list.and.returnValue(
            of({
                tokens: [token(), token({ id: 2, name: 'old', expires_at: '2020-01-01T00:00:00Z' }), token({ id: 3, name: 'gone', scope: 'full', revoked: true })],
            })
        );
        setup();
        const rows = Array.from(page().querySelectorAll('tbody tr'));
        expect(rows.map((row) => /Active|Expired|Revoked/.exec(row.textContent)[0])).toEqual(['Active', 'Expired', 'Revoked']);
        expect(rows.map((row) => !!row.querySelector('button'))).toEqual([true, true, false]);
        expect(rows[0].textContent).toContain('Collector uploads');
        expect(rows[2].textContent).toContain('full');
    });

    it('creates a token that expires at the end of the chosen local day and shows it until Done', () => {
        setup();
        const component = fixture.componentInstance;
        component.name = ' phone ';
        component.expires = '2030-05-06';
        component.create();
        fixture.detectChanges();

        expect(service.create).toHaveBeenCalledOnceWith({ name: 'phone', scope: 'read', expires_at: new Date(2030, 4, 6, 23, 59, 59).toISOString() });
        expect(page().querySelector<HTMLInputElement>('.secret').value).toBe('plain-secret');
        expect(page().querySelector('form')).toBeNull();
        expect(service.list).toHaveBeenCalledTimes(2);

        component.done();
        fixture.detectChanges();
        expect(page().querySelector('.secret')).toBeNull();
        expect(page().querySelector('form')).not.toBeNull();
    });

    it('leaves the expiry out when none is chosen', () => {
        setup();
        fixture.componentInstance.name = 'phone';
        fixture.componentInstance.create();
        expect(service.create).toHaveBeenCalledOnceWith({ name: 'phone', scope: 'read' });
    });

    it('says when the browser refuses to copy', () => {
        setup();
        fixture.componentInstance.created.set({ name: 'nas', token: 'plain-secret' });
        fixture.detectChanges();
        clipboard.copy.and.returnValue(false);
        fixture.componentInstance.copy();
        fixture.detectChanges();
        expect(clipboard.copy).toHaveBeenCalledOnceWith('plain-secret');
        expect(page().textContent).toContain('Could not copy');
    });

    it('revokes only after confirmation', () => {
        setup();
        const confirm = spyOn(window, 'confirm').and.returnValue(false);
        page().querySelector<HTMLButtonElement>('tbody button').click();
        expect(service.revoke).not.toHaveBeenCalled();

        confirm.and.returnValue(true);
        page().querySelector<HTMLButtonElement>('tbody button').click();
        expect(service.revoke).toHaveBeenCalledOnceWith(1);
        expect(service.list).toHaveBeenCalledTimes(2);
    });

    it('hides the form and explains why while sign-in is off', () => {
        setup(false);
        expect(page().querySelector('form')).toBeNull();
        expect(page().textContent).toContain('Sign-in is off');
    });

    it('shows load errors with a retry and server errors from creating', () => {
        service.list.and.returnValue(throwError(() => new HttpErrorResponse({ status: 403 })));
        setup();
        expect(page().querySelector('[role=alert]').textContent).toContain('needs admin access');

        service.list.and.returnValue(of({ tokens: [] }));
        page().querySelector<HTMLButtonElement>('[role=alert] button').click();
        fixture.detectChanges();
        expect(page().textContent).toContain('No API tokens yet.');

        service.create.and.returnValue(throwError(() => new HttpErrorResponse({ status: 400, error: { error: 'name is too long' } })));
        fixture.componentInstance.name = 'x';
        fixture.componentInstance.create();
        fixture.detectChanges();
        expect(page().querySelector('[role=alert]').textContent).toContain('name is too long');
        expect(fixture.componentInstance.busy()).toBeFalse();
    });
});
