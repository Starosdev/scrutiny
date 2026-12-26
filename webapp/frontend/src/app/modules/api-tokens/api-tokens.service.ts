import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { getBasePath } from 'app/app.routing';
import { Observable } from 'rxjs';

export type ApiTokenScope = 'read' | 'collector' | 'admin';

// maps to apiTokenResponse in webapp/backend/pkg/web/handler/api_tokens.go
export interface ApiToken {
    id: number;
    name: string;
    scope: string;
    created_at: string;
    last_used_at: string | null;
    expires_at: string | null;
    revoked: boolean;
}

export interface CreateApiTokenRequest {
    name: string;
    scope: ApiTokenScope;
    expires_at?: string;
}

@Injectable({ providedIn: 'root' })
export class ApiTokensService {
    private readonly http = inject(HttpClient);
    private readonly baseUrl = getBasePath() + '/api/settings/tokens';

    list(): Observable<{ tokens: ApiToken[] }> {
        return this.http.get<{ tokens: ApiToken[] }>(this.baseUrl);
    }

    create(request: CreateApiTokenRequest): Observable<{ token: string; api_token: ApiToken }> {
        return this.http.post<{ token: string; api_token: ApiToken }>(this.baseUrl, request);
    }

    revoke(id: number): Observable<unknown> {
        return this.http.delete(this.baseUrl + '/' + id);
    }
}
