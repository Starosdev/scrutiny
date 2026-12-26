import { Clipboard } from '@angular/cdk/clipboard';
import { DatePipe, formatDate } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, effect, ElementRef, inject, signal, viewChild } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { AuthService } from 'app/core/auth/auth.service';
import { ApiToken, ApiTokenScope, ApiTokensService } from './api-tokens.service';

@Component({
    selector: 'api-tokens',
    templateUrl: './api-tokens.component.html',
    styleUrl: './api-tokens.component.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
    imports: [DatePipe, FormsModule],
})
export class ApiTokensComponent {
    private readonly service = inject(ApiTokensService);
    private readonly clipboard = inject(Clipboard);
    private readonly heading = viewChild.required<ElementRef<HTMLElement>>('heading');
    private readonly tokenField = viewChild<ElementRef<HTMLInputElement>>('tokenField');

    readonly authEnabled = inject(AuthService).authEnabled;
    readonly scopes: [ApiTokenScope, string][] = [
        ['read', 'Read only'],
        ['collector', 'Collector uploads'],
        ['admin', 'Full access'],
    ];
    readonly today = formatDate(new Date(), 'yyyy-MM-dd', 'en-US');

    readonly tokens = signal<ApiToken[] | null>(null);
    readonly loadError = signal('');
    readonly actionError = signal('');
    readonly busy = signal(false);
    // The only copy of a new token. It is gone once the user leaves the page.
    readonly created = signal<{ name: string; token: string } | null>(null);
    readonly copyResult = signal('');

    name = '';
    scope: ApiTokenScope = 'read';
    expires = '';

    constructor() {
        // Keyboard and screen reader users land on the new token when it replaces the form.
        effect(() => this.tokenField()?.nativeElement.focus());
        this.load();
    }

    load(): void {
        this.loadError.set('');
        this.service.list().subscribe({
            next: ({ tokens }) => this.tokens.set(tokens),
            error: (error: HttpErrorResponse) => this.loadError.set(this.message(error, 'Could not load API tokens.')),
        });
    }

    create(): void {
        const name = this.name.trim();
        if (!name || this.busy()) return;
        this.busy.set(true);
        this.actionError.set('');
        // The token works through the end of the chosen day in the browser's time zone.
        const expires = this.expires ? { expires_at: new Date(this.expires + 'T23:59:59').toISOString() } : {};
        this.service.create({ name, scope: this.scope, ...expires }).subscribe({
            next: ({ token }) => {
                this.busy.set(false);
                this.copyResult.set('');
                this.created.set({ name, token });
                this.name = '';
                this.scope = 'read';
                this.expires = '';
                this.load();
            },
            error: (error: HttpErrorResponse) => this.fail(error, 'Could not create the token.'),
        });
    }

    done(): void {
        this.created.set(null);
        this.heading().nativeElement.focus();
    }

    copy(): void {
        const copied = this.clipboard.copy(this.created().token);
        this.copyResult.set(copied ? 'Copied' : 'Could not copy. Select the token and copy it yourself.');
        if (!copied) this.tokenField().nativeElement.select();
    }

    revoke(token: ApiToken): void {
        if (this.busy() || !window.confirm(`Revoke "${token.name}"? Anything that uses this token stops working at once. This cannot be undone.`)) return;
        this.busy.set(true);
        this.actionError.set('');
        this.service.revoke(token.id).subscribe({
            next: () => {
                this.busy.set(false);
                this.heading().nativeElement.focus();
                this.load();
            },
            error: (error: HttpErrorResponse) => this.fail(error, 'Could not revoke the token.'),
        });
    }

    scopeLabel(scope: string): string {
        return this.scopes.find(([value]) => value === scope)?.[1] ?? scope;
    }

    status(token: ApiToken): 'Active' | 'Expired' | 'Revoked' {
        if (token.revoked) return 'Revoked';
        return token.expires_at && Date.parse(token.expires_at) <= Date.now() ? 'Expired' : 'Active';
    }

    private fail(error: HttpErrorResponse, fallback: string): void {
        this.busy.set(false);
        this.actionError.set(this.message(error, fallback));
    }

    private message(error: HttpErrorResponse, fallback: string): string {
        if (error.status === 403) return 'Managing API tokens needs admin access.';
        return error.error?.error || fallback;
    }
}
