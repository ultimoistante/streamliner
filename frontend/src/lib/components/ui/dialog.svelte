<script lang="ts">
	import { cn } from '$lib/utils';
	import { createEventDispatcher } from 'svelte';

	export let open = false;
	export let title = '';
	export let description = '';
	/** Max width class, e.g. "max-w-lg" */
	export let maxWidth = 'max-w-lg';

	const dispatch = createEventDispatcher<{ close: void }>();

	function close() {
		open = false;
		dispatch('close');
	}

	function onBackdropClick(e: MouseEvent) {
		if (e.target === e.currentTarget) close();
	}

	function onKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') close();
	}
</script>

<svelte:window on:keydown={onKeydown} />

{#if open}
	<!-- Backdrop -->
	<!-- svelte-ignore a11y-click-events-have-key-events a11y-no-static-element-interactions -->
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4"
		on:click={onBackdropClick}
	>
		<!-- Panel -->
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="dialog-title"
			class={cn(
				'relative w-full rounded-lg border bg-card text-card-foreground shadow-lg',
				maxWidth
			)}
		>
			<!-- Header -->
			<div class="flex flex-col space-y-1.5 p-6 pb-4">
				{#if title}
					<h2 id="dialog-title" class="text-lg font-semibold leading-none tracking-tight">
						{title}
					</h2>
				{/if}
				{#if description}
					<p class="text-sm text-muted-foreground">{description}</p>
				{/if}
				<slot name="header" />
			</div>

			<!-- Body -->
			<div class="px-6 pb-4">
				<slot />
			</div>

			<!-- Footer -->
			{#if $$slots.footer}
				<div class="flex items-center justify-end gap-2 px-6 pb-6 pt-2">
					<slot name="footer" />
				</div>
			{/if}

			<!-- Close button -->
			<button
				class="absolute right-4 top-4 rounded-sm opacity-70 ring-offset-background transition-opacity hover:opacity-100 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
				on:click={close}
				aria-label="Close"
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					width="16"
					height="16"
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
	</div>
{/if}
