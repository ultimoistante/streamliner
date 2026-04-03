<script lang="ts">
	import { toasts } from '$lib/stores/toast';
	import { cn } from '$lib/utils';
</script>

<div class="fixed bottom-4 right-4 z-[100] flex flex-col gap-2" aria-live="polite">
	{#each $toasts as t (t.id)}
		<div
			class={cn(
				'flex w-80 items-start gap-3 rounded-lg border p-4 shadow-lg transition-all',
				{
					'bg-card text-card-foreground': t.variant === 'default',
					'bg-green-50 border-green-200 text-green-900': t.variant === 'success',
					'bg-destructive text-destructive-foreground border-destructive':
						t.variant === 'destructive'
				}
			)}
		>
			<div class="flex-1 space-y-1">
				<p class="text-sm font-semibold leading-none">{t.title}</p>
				{#if t.description}
					<p class="text-xs opacity-80">{t.description}</p>
				{/if}
			</div>
			<button
				class="text-current opacity-60 hover:opacity-100"
				on:click={() => toasts.remove(t.id)}
				aria-label="Dismiss"
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					width="14"
					height="14"
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="2"
					stroke-linecap="round"
					stroke-linejoin="round"
				>
					<line x1="18" y1="6" x2="6" y2="18" />
					<line x1="6" y1="6" x2="18" y2="18" />
				</svg>
			</button>
		</div>
	{/each}
</div>
