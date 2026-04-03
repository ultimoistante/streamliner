import { writable } from 'svelte/store';

export type AuthState = 'loading' | 'setup' | 'login' | 'authenticated';

export const authState = writable<AuthState>('loading');
export const authUsername = writable<string>('');

/** Returns the current session token from whichever storage holds it. */
export function getToken(): string | null {
    if (typeof localStorage === 'undefined') return null;
    return localStorage.getItem('auth_token') ?? sessionStorage.getItem('auth_token');
}

/**
 * Persists the token.
 * remember=true  → localStorage  (survives browser restarts)
 * remember=false → sessionStorage (cleared when the tab/browser closes)
 */
export function saveToken(token: string, username: string, remember = true) {
    if (remember) {
        localStorage.setItem('auth_token', token);
        localStorage.setItem('remembered_username', username);
        sessionStorage.removeItem('auth_token');
    } else {
        sessionStorage.setItem('auth_token', token);
        localStorage.removeItem('auth_token');
        // Keep remembered_username untouched so the field is still pre-filled next time.
    }
    authUsername.set(username);
    authState.set('authenticated');
}

export function clearToken() {
    localStorage.removeItem('auth_token');
    sessionStorage.removeItem('auth_token');
    authUsername.set('');
    authState.set('login');
}

/** Returns the last username that was logged in with "remember me" checked. */
export function getRememberedUsername(): string {
    if (typeof localStorage === 'undefined') return '';
    return localStorage.getItem('remembered_username') ?? '';
}
