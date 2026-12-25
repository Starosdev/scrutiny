import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ApiTokensService } from './api-tokens.service';

describe('ApiTokensService', () => {
    it('uses the token endpoints', () => {
        TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] });
        const service = TestBed.inject(ApiTokensService);
        const http = TestBed.inject(HttpTestingController);

        service.list().subscribe();
        http.expectOne((r) => r.method === 'GET' && r.url.endsWith('/api/settings/tokens')).flush({ tokens: [] });

        service.create({ name: 'nas', scope: 'collector' }).subscribe();
        const create = http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/api/settings/tokens'));
        expect(create.request.body).toEqual({ name: 'nas', scope: 'collector' });
        create.flush({});

        service.revoke(3).subscribe();
        http.expectOne((r) => r.method === 'DELETE' && r.url.endsWith('/api/settings/tokens/3')).flush({});
        http.verify();
    });
});
