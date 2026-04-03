import { writable } from 'svelte/store';

export type ToastVariant = 'default' | 'success' | 'destructive';

export interface Toast {
    id: string;
    title: string;
    description?: string;
    variant: ToastVariant;
}

function createToastStore() {
    const { subscribe, update } = writable<Toast[]>([]);

    function add(toast: Omit<Toast, 'id'>) {
        const id = Math.random().toString(36).slice(2);
        update((all) => [...all, { ...toast, id }]);
        setTimeout(() => remove(id), 4000);
    }

    function remove(id: string) {
        update((all) => all.filter((t) => t.id !== id));
    }

    return { subscribe, add, remove };
}

export const toasts = createToastStore();

export function toast(
    title: string,
    options: { description?: string; variant?: ToastVariant } = {}
) {
    toasts.add({ title, description: options.description, variant: options.variant ?? 'default' });
}
