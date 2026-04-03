<script lang="ts">
    import { onDestroy } from "svelte";
    import { player, stopPlayer } from "$lib/stores/player";

    let videoEl: HTMLVideoElement;
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    let hls: any = null;
    let error = "";
    let minimized = false;

    $: if ($player) {
        error = "";
        minimized = false;
        // defer one tick so videoEl is in DOM
        setTimeout(() => loadStream($player!.url), 0);
    }

    async function loadStream(url: string) {
        cleanupHls();
        if (!videoEl) return;
        videoEl.src = "";
        error = "";

        const isHls = /\.m3u8($|\?)/.test(url) || url.includes("m3u8") || url.includes("hls");

        // Safari has native HLS support
        if (isHls && !videoEl.canPlayType("application/vnd.apple.mpegurl")) {
            try {
                const Hls = (await import("hls.js")).default;
                if (Hls.isSupported()) {
                    hls = new Hls({ enableWorker: true });
                    hls.loadSource(url);
                    hls.attachMedia(videoEl);
                    hls.on(Hls.Events.MANIFEST_PARSED, () => {
                        videoEl.play().catch(() => {});
                    });
                    hls.on(Hls.Events.ERROR, (_: unknown, data: { fatal: boolean }) => {
                        if (data.fatal) error = "Failed to load stream";
                    });
                    return;
                }
            } catch {
                error = "HLS playback not available";
                return;
            }
        }

        // Fallback: set src directly (works for HLS in Safari, direct HTTP streams)
        videoEl.src = url;
        videoEl.play().catch(() => {});
    }

    function cleanupHls() {
        if (hls) {
            hls.destroy();
            hls = null;
        }
    }

    function close() {
        cleanupHls();
        if (videoEl) {
            videoEl.pause();
            videoEl.src = "";
        }
        stopPlayer();
    }

    onDestroy(cleanupHls);
</script>

{#if $player}
    <div class="fixed bottom-4 right-4 z-50 flex w-[420px] flex-col overflow-hidden rounded-xl border bg-card shadow-2xl" class:h-10={minimized}>
        <!-- Title bar -->
        <div class="flex shrink-0 items-center gap-2 border-b bg-muted/60 px-3 py-2">
            <!-- play indicator dot -->
            {#if !error && !minimized}
                <span class="h-2 w-2 shrink-0 animate-pulse rounded-full bg-red-500"></span>
            {/if}
            <span class="min-w-0 flex-1 truncate text-xs font-medium">{$player.title}</span>
            <!-- Minimize / restore -->
            <button on:click={() => (minimized = !minimized)} title={minimized ? "Restore" : "Minimize"} class="shrink-0 rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground">
                {#if minimized}
                    <!-- chevron up -->
                    <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="18 15 12 9 6 15" /></svg>
                {:else}
                    <!-- chevron down -->
                    <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 12 15 18 9" /></svg>
                {/if}
            </button>
            <!-- Close -->
            <button on:click={close} title="Close" class="shrink-0 rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground">
                <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg>
            </button>
        </div>

        <!-- Video area (hidden when minimized) -->
        {#if !minimized}
            <div class="relative aspect-video bg-black">
                <!-- svelte-ignore a11y-media-has-caption -->
                <video
                    bind:this={videoEl}
                    controls
                    class="h-full w-full"
                    on:error={() => {
                        error = "Cannot play this stream in the browser";
                    }}
                ></video>
                {#if error}
                    <div class="absolute inset-0 flex flex-col items-center justify-center gap-2 bg-black/80 text-center text-xs text-white/70 p-4">
                        <svg xmlns="http://www.w3.org/2000/svg" width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10" /><line x1="12" y1="8" x2="12" y2="12" /><line x1="12" y1="16" x2="12.01" y2="16" /></svg>
                        <p>{error}</p>
                        <p class="text-white/40">This stream format may not be supported by your browser.</p>
                    </div>
                {/if}
            </div>
        {/if}
    </div>
{/if}
