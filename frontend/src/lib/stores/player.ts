import { writable } from 'svelte/store';

export interface PlayerState {
    url: string;
    title: string;
}

export const player = writable<PlayerState | null>(null);

export function playStream(url: string, title: string) {
    player.set({ url, title });
}

export function stopPlayer() {
    player.set(null);
}
