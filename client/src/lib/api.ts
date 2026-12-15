import type { ApiErrorResponse } from '@/types';

// All API calls go through this app's /api rewrite (see next.config.ts), so the
// session cookie stays first-party and the Go API needs no CORS.
const API_BASE = '/api';

export class ApiError extends Error {
    constructor(message: string, readonly status: number) {
        super(message);
    }
}

/** fetch() against the API. A 401 means the session is gone: go to /login. */
export async function apiFetch(path: string, init?: RequestInit): Promise<Response> {
    const response = await fetch(`${API_BASE}${path}`, init);
    if (response.status === 401 && typeof window !== 'undefined' && window.location.pathname !== '/login') {
        const next = window.location.pathname + window.location.search;
        window.location.assign(`/login?next=${encodeURIComponent(next)}`);
    }
    return response;
}

/** JSON request; throws ApiError with the server's error message on failure. */
export async function apiRequest<T>(path: string, init?: RequestInit): Promise<T> {
    const response = await apiFetch(path, init);
    const payload: unknown = await response.json().catch(() => null);

    if (!response.ok) {
        const errorPayload = payload as Partial<ApiErrorResponse> | null;
        throw new ApiError(errorPayload?.error || `Request failed with status ${response.status}`, response.status);
    }

    return payload as T;
}

/** File download; throws ApiError on failure. */
export async function apiBlob(path: string): Promise<Blob> {
    const response = await apiFetch(path);
    if (!response.ok) {
        throw new ApiError(`Request failed with status ${response.status}`, response.status);
    }
    return await response.blob();
}
