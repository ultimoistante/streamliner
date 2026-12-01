import type { Channel, ChannelInput, Source, Stream, StreamsResponse } from './types';
import { getToken, clearToken } from './stores/auth';

const BASE = '/api';

async function request<T>(url: string, init?: RequestInit): Promise<T> {
    const token = getToken();
    const headers = new Headers(init?.headers as HeadersInit | undefined);
    if (token) headers.set('Authorization', `Bearer ${token}`);

    const res = await fetch(url, { ...init, headers });

    if (res.status === 401) {
        clearToken();
        throw new Error('Session expired. Please log in again.');
    }
    if (!res.ok) {
        let msg = `HTTP ${res.status}`;
        try {
            const body = await res.json();
            if (body?.error) msg = body.error;
        } catch { }
        throw new Error(msg);
    }
    return res.json() as Promise<T>;
}

// ── Auth ──────────────────────────────────────────────────────────────────────

export interface AuthStatus {
    initialized: boolean;
    authenticated: boolean;
    username?: string;
}

export const auth = {
    // Must send the stored token, otherwise the server always reports "not authenticated".
    status: () => {
        const token = getToken();
        const headers: Record<string, string> = token ? { Authorization: `Bearer ${token}` } : {};
        return fetch(`${BASE}/auth/status`, { headers }).then(r => r.json() as Promise<AuthStatus>);
    },

    setup: (username: string, password: string) =>
        fetch(`${BASE}/auth/setup`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        }).then(async r => {
            const body = await r.json();
            if (!r.ok) throw new Error(body?.error ?? `HTTP ${r.status}`);
            return body as { token: string; username: string };
        }),

    login: (username: string, password: string) =>
        fetch(`${BASE}/auth/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        }).then(async r => {
            const body = await r.json();
            if (!r.ok) throw new Error(body?.error ?? `HTTP ${r.status}`);
            return body as { token: string; username: string };
        }),

    logout: () => request<{ message: string }>(`${BASE}/auth/logout`, { method: 'POST' })
};

// ── Sources ──────────────────────────────────────────────────────────────────

export interface SourceSettings {
    name?: string;
    url?: string;
    user_agent?: string;
    refresh_interval_hours?: number;
    refresh_cron?: string;
}

export const sources = {
    list: () => request<Source[]>(`${BASE}/sources`),

    createFromUrl: (name: string, url: string, settings?: Omit<SourceSettings, 'name' | 'url'>) =>
        request<Source>(`${BASE}/sources`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, url, ...settings })
        }),

    createFromFile: (name: string, file: File) => {
        const fd = new FormData();
        fd.append('file', file);
        if (name) fd.append('name', name);
        return request<Source>(`${BASE}/sources`, { method: 'POST', body: fd });
    },

    update: (id: number, settings: SourceSettings) =>
        request<Source>(`${BASE}/sources/${id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(settings)
        }),

    refresh: (id: number) =>
        request<Source>(`${BASE}/sources/${id}/refresh`, { method: 'POST' }),

    delete: (id: number) =>
        request<{ message: string }>(`${BASE}/sources/${id}`, { method: 'DELETE' })
};

// ── Streams ───────────────────────────────────────────────────────────────────

export interface StreamsParams {
    page?: number;
    limit?: number;
    search?: string;
    group?: string;
    source_id?: number;
}

export const streams = {
    list: (params: StreamsParams = {}) => {
        const q = new URLSearchParams();
        if (params.page) q.set('page', String(params.page));
        if (params.limit) q.set('limit', String(params.limit));
        if (params.search) q.set('search', params.search);
        if (params.group) q.set('group', params.group);
        if (params.source_id) q.set('source_id', String(params.source_id));
        return request<StreamsResponse>(`${BASE}/streams?${q}`);
    },

    listGroups: () => request<string[]>(`${BASE}/streams/groups`)
};

// ── Channels ──────────────────────────────────────────────────────────────────

function coerceChannelInput(input: ChannelInput) {
    return { ...input, number: Number(input.number), sort_order: Number(input.sort_order) };
}

export const channels = {
    list: () => request<Channel[]>(`${BASE}/channels`),

    create: (input: ChannelInput) =>
        request<Channel>(`${BASE}/channels`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(coerceChannelInput(input))
        }),

    update: (id: number, input: ChannelInput) =>
        request<Channel>(`${BASE}/channels/${id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(coerceChannelInput(input))
        }),

    reorder: (items: { id: number; sort_order: number }[]) =>
        request<{ message: string }>(`${BASE}/channels/reorder`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(items)
        }),

    delete: (id: number) =>
        request<{ message: string }>(`${BASE}/channels/${id}`, { method: 'DELETE' })
};
