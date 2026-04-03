<script lang="ts">
    import { onMount } from "svelte";
    import { channels as channelsApi, streams as streamsApi, sources as sourcesApi } from "$lib/api";
    import type { Channel, ChannelInput, Stream, Source } from "$lib/types";
    import { toast } from "$lib/stores/toast";
    import { playStream } from "$lib/stores/player";
    import Button from "$lib/components/ui/button.svelte";
    import Input from "$lib/components/ui/input.svelte";
    import Label from "$lib/components/ui/label.svelte";
    import Badge from "$lib/components/ui/badge.svelte";
    import Dialog from "$lib/components/ui/dialog.svelte";

    // ── Channels (left panel) ─────────────────────────────────────────────────
    let channelList: Channel[] = [];
    let channelsLoading = true;
    let channelSearch = "";

    $: filteredChannels = channelSearch.trim() ? channelList.filter((ch) => ch.name.toLowerCase().includes(channelSearch.trim().toLowerCase())) : channelList;

    // ── Streams (right panel) ─────────────────────────────────────────────────
    let streamList: Stream[] = [];
    let streamGroups: string[] = [];
    let sourceList: Source[] = [];
    let streamsLoading = false;
    let streamSearch = "";
    let streamGroup = "";
    let streamSourceId = 0;
    let streamPage = 1;
    let streamLimit = 50;
    let streamTotal = 0;

    $: streamTotalPages = Math.max(1, Math.ceil(streamTotal / streamLimit));

    async function loadStreams() {
        streamsLoading = true;
        try {
            const res = await streamsApi.list({
                page: streamPage,
                limit: streamLimit,
                search: streamSearch || undefined,
                group: streamGroup || undefined,
                source_id: streamSourceId || undefined,
            });
            streamList = res.data;
            streamTotal = res.total;
        } finally {
            streamsLoading = false;
        }
    }

    let streamSearchTimer: ReturnType<typeof setTimeout>;
    function onStreamSearch() {
        clearTimeout(streamSearchTimer);
        streamPage = 1;
        streamSearchTimer = setTimeout(loadStreams, 300);
    }

    // ── Channel dialog (create / edit) ────────────────────────────────────────
    let dialogOpen = false;
    let editingChannel: Channel | null = null;
    let form: ChannelInput = emptyForm();
    let dialogSelectedStream: Stream | null = null;

    function emptyForm(): ChannelInput {
        return { name: "", number: 0, logo: "", group: "", tvg_id: "", stream_id: null, sort_order: 0 };
    }

    function openCreate() {
        editingChannel = null;
        form = emptyForm();
        dialogSelectedStream = null;
        dialogOpen = true;
    }

    function openEdit(ch: Channel) {
        editingChannel = ch;
        form = {
            name: ch.name,
            number: ch.number,
            logo: ch.logo,
            group: ch.group,
            tvg_id: ch.tvg_id,
            stream_id: ch.stream_id,
            sort_order: ch.sort_order,
        };
        dialogSelectedStream = ch.stream ?? null;
        dialogOpen = true;
    }

    async function saveChannel() {
        try {
            if (editingChannel) {
                const updated = await channelsApi.update(editingChannel.id, form);
                channelList = channelList.map((c) => (c.id === updated.id ? updated : c));
                toast("Channel updated", { variant: "success" });
            } else {
                const created = await channelsApi.create(form);
                channelList = [...channelList, created];
                toast("Channel created", { variant: "success" });
            }
            dialogOpen = false;
        } catch (e: unknown) {
            toast((e as Error).message, { variant: "destructive" });
        }
    }

    let deleteConfirmOpen = false;
    let deletingChannel: Channel | null = null;

    function openDeleteConfirm(ch: Channel) {
        deletingChannel = ch;
        deleteConfirmOpen = true;
    }

    async function confirmDeleteChannel() {
        if (!deletingChannel) return;
        const ch = deletingChannel;
        deleteConfirmOpen = false;
        deletingChannel = null;
        try {
            await channelsApi.delete(ch.id);
            channelList = channelList.filter((c) => c.id !== ch.id);
            toast("Channel deleted", { variant: "success" });
        } catch (e: unknown) {
            toast((e as Error).message, { variant: "destructive" });
        }
    }

    // ── Dialog stream picker ──────────────────────────────────────────────────
    let pickerOpen = false;
    let pickerSearch = "";
    let pickerGroup = "";
    let pickerPage = 1;
    const pickerLimit = 30;
    let pickerTotal = 0;
    let pickerStreams: Stream[] = [];
    let pickerGroups: string[] = [];
    let pickerLoading = false;

    async function openPicker() {
        pickerSearch = "";
        pickerGroup = "";
        pickerPage = 1;
        pickerOpen = true;
        await loadPickerStreams();
        if (pickerGroups.length === 0) pickerGroups = await streamsApi.listGroups();
    }

    async function loadPickerStreams() {
        pickerLoading = true;
        try {
            const res = await streamsApi.list({ page: pickerPage, limit: pickerLimit, search: pickerSearch, group: pickerGroup });
            pickerStreams = res.data;
            pickerTotal = res.total;
        } finally {
            pickerLoading = false;
        }
    }

    let pickerSearchTimer: ReturnType<typeof setTimeout>;
    function onPickerSearch() {
        clearTimeout(pickerSearchTimer);
        pickerPage = 1;
        pickerSearchTimer = setTimeout(loadPickerStreams, 300);
    }

    function pickStream(stream: Stream) {
        dialogSelectedStream = stream;
        form.stream_id = stream.id;
        pickerOpen = false;
    }

    function clearDialogStream() {
        dialogSelectedStream = null;
        form.stream_id = null;
    }

    // ── Drag & Drop ───────────────────────────────────────────────────────────
    // We track drag state in JS variables instead of reading dataTransfer.types
    // in dragover, because browsers don't expose custom MIME types there.
    let dragOverChannelId: number | null = null;
    let dragOverMode: "assign" | "reorder" | null = null;
    let draggingChannelId: number | null = null;
    let draggingStream: Stream | null = null;

    function onStreamDragStart(e: DragEvent, stream: Stream) {
        if (!e.dataTransfer) return;
        draggingStream = stream;
        e.dataTransfer.effectAllowed = "copy";
        e.dataTransfer.setData("text/plain", String(stream.id));
    }

    function onChannelDragStart(e: DragEvent, ch: Channel) {
        if (!e.dataTransfer) return;
        draggingChannelId = ch.id;
        e.dataTransfer.effectAllowed = "move";
        e.dataTransfer.setData("text/plain", String(ch.id));
    }

    function onChannelDragOver(e: DragEvent, chId: number) {
        // Use JS-variable state — not dataTransfer.types — to detect drag type
        if (draggingStream !== null) {
            e.preventDefault();
            if (e.dataTransfer) e.dataTransfer.dropEffect = "copy";
            dragOverChannelId = chId;
            dragOverMode = "assign";
        } else if (draggingChannelId !== null) {
            e.preventDefault();
            if (e.dataTransfer) e.dataTransfer.dropEffect = "move";
            dragOverChannelId = chId;
            dragOverMode = "reorder";
        }
    }

    function onDragEnd() {
        dragOverChannelId = null;
        dragOverMode = null;
        draggingChannelId = null;
        draggingStream = null;
        panelDragOver = false;
    }

    let panelDragOver = false;

    function onPanelDragOver(e: DragEvent) {
        if (draggingStream !== null) {
            e.preventDefault();
            if (e.dataTransfer) e.dataTransfer.dropEffect = "copy";
            panelDragOver = true;
        }
    }

    function onPanelDrop(e: DragEvent) {
        e.preventDefault();
        panelDragOver = false;
        const stream = draggingStream;
        draggingStream = null;
        if (stream) openCreateFromStream(stream);
    }

    // ── Assign confirm dialog ──────────────────────────────────────────────────
    let assignConfirmOpen = false;
    let pendingStream: Stream | null = null;
    let pendingChannel: Channel | null = null;
    let pendingChannelNumber = 0;

    function openAssignConfirm(stream: Stream, ch: Channel) {
        const existing = channelList.find((c) => c.stream_id === stream.id && c.id !== ch.id);
        if (existing) {
            toast(`Stream "${stream.name}" is already assigned to channel "${existing.name}"`, { variant: "destructive" });
            return;
        }
        pendingStream = stream;
        pendingChannel = ch;
        pendingChannelNumber = ch.number;
        assignConfirmOpen = true;
    }

    async function confirmStreamAssign() {
        if (!pendingStream || !pendingChannel) return;
        const s = pendingStream;
        const ch = pendingChannel;
        const num = pendingChannelNumber;
        assignConfirmOpen = false;
        pendingStream = null;
        pendingChannel = null;
        try {
            const updated = await channelsApi.update(ch.id, {
                name: ch.name,
                number: num,
                logo: ch.logo,
                group: ch.group,
                tvg_id: ch.tvg_id,
                stream_id: s.id,
                sort_order: ch.sort_order,
            });
            channelList = channelList.map((c) => (c.id === updated.id ? updated : c));
            toast(`"${s.name}" assigned to "${ch.name}"`, { variant: "success" });
        } catch (err: unknown) {
            toast((err as Error).message, { variant: "destructive" });
        }
    }

    async function onChannelDrop(e: DragEvent, targetCh: Channel) {
        e.preventDefault();
        e.stopPropagation();
        const stream = draggingStream;
        const fromChannelId = draggingChannelId;
        dragOverChannelId = null;
        dragOverMode = null;
        draggingStream = null;
        draggingChannelId = null;

        if (stream) {
            openAssignConfirm(stream, targetCh);
        } else if (fromChannelId !== null) {
            // Reorder channels
            if (fromChannelId === targetCh.id) return;
            const fromIdx = channelList.findIndex((c) => c.id === fromChannelId);
            const toIdx = channelList.findIndex((c) => c.id === targetCh.id);
            if (fromIdx < 0 || toIdx < 0) return;
            const reordered = [...channelList];
            const [moved] = reordered.splice(fromIdx, 1);
            reordered.splice(toIdx, 0, moved);
            channelList = reordered;
            channelsApi.reorder(reordered.map((c, i) => ({ id: c.id, sort_order: i }))).catch(() => {
                toast("Failed to save order", { variant: "destructive" });
            });
        }
    }

    // ── Create channel from stream (button on stream row) ─────────────────────
    let createFromStreamOpen = false;
    let createFromStreamSource: Stream | null = null;
    let createFromStreamForm = { name: "", number: 0, logo: "", group: "", tvg_id: "" };

    function openCreateFromStream(s: Stream) {
        const existing = channelList.find((c) => c.stream_id === s.id);
        if (existing) {
            toast(`Stream "${s.name}" is already added as channel "${existing.name}"`, { variant: "destructive" });
            return;
        }
        createFromStreamSource = s;
        createFromStreamForm = { name: s.name, number: 0, logo: s.logo, group: s.group, tvg_id: s.tvg_id };
        createFromStreamOpen = true;
    }

    async function confirmCreateFromStream() {
        if (!createFromStreamSource) return;
        const s = createFromStreamSource;
        createFromStreamOpen = false;
        createFromStreamSource = null;
        try {
            const created = await channelsApi.create({
                name: createFromStreamForm.name,
                number: createFromStreamForm.number,
                logo: createFromStreamForm.logo,
                group: createFromStreamForm.group,
                tvg_id: createFromStreamForm.tvg_id,
                stream_id: s.id,
                sort_order: channelList.length,
            });
            channelList = [...channelList, created];
            toast(`Channel "${created.name}" created`, { variant: "success" });
        } catch (err: unknown) {
            toast((err as Error).message, { variant: "destructive" });
        }
    }

    // ── Channel picker (launched from assign confirm dialog) ──────────────────
    let chPickerOpen = false;
    let chPickerStream: Stream | null = null;

    function openChannelPicker(stream: Stream) {
        chPickerStream = stream;
        chPickerOpen = true;
    }

    async function pickChannelForStream(ch: Channel) {
        if (!chPickerStream) return;
        const s = chPickerStream;
        chPickerOpen = false;
        chPickerStream = null;
        openAssignConfirm(s, ch);
    }

    function hideImg(e: Event) {
        (e.target as HTMLImageElement).style.display = "none";
    }

    async function copyStreamUrl(name: string, url: string) {
        await navigator.clipboard.writeText(url);
        toast(`Stream URL of "${name}" copied to clipboard`, { variant: "success" });
    }

    // ── Init ──────────────────────────────────────────────────────────────────
    onMount(async () => {
        try {
            const [channels, groups, srcs] = await Promise.all([channelsApi.list(), streamsApi.listGroups(), sourcesApi.list()]);
            channelList = channels;
            streamGroups = groups;
            sourceList = srcs;
        } finally {
            channelsLoading = false;
        }
        await loadStreams();
    });
</script>

<!-- Full-height split layout: cancel parent p-6 with -m-6 -->
<div class="-m-6 flex overflow-hidden" style="height: calc(100% + 3rem)">
    <!-- ── LEFT: Channels ──────────────────────────────────────────────────── -->
    <div class="flex w-[46%] min-w-0 flex-col border-r">
        <!-- Header -->
        <div class="flex shrink-0 items-center gap-2 border-b bg-card px-4 py-3">
            <h2 class="whitespace-nowrap text-sm font-semibold">
                Channels <span class="text-muted-foreground font-normal">({channelList.length})</span>
            </h2>
            <div class="min-w-0 flex-1">
                <Input placeholder="Filter channels…" bind:value={channelSearch} class="h-8 text-xs" />
            </div>
            <Button size="sm" on:click={openCreate} class="shrink-0">
                <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="mr-1"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg>
                New
            </Button>
        </div>

        <!-- Channel list -->
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div class="min-h-0 flex-1 overflow-y-auto transition-colors {panelDragOver ? 'bg-green-500/5 ring-2 ring-inset ring-green-500/40' : ''}" on:dragover={onPanelDragOver} on:dragleave={() => (panelDragOver = false)} on:drop={onPanelDrop}>
            {#if channelsLoading}
                <div class="flex items-center justify-center py-16 text-sm text-muted-foreground">Loading…</div>
            {:else if filteredChannels.length === 0}
                <div class="flex flex-col items-center justify-center gap-3 px-6 py-16 text-center">
                    <svg xmlns="http://www.w3.org/2000/svg" width="36" height="36" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" class="text-muted-foreground"><rect x="2" y="7" width="20" height="15" rx="2" ry="2" /><polyline points="17 2 12 7 7 2" /></svg>
                    <p class="text-sm font-medium">No channels yet</p>
                    <p class="text-xs text-muted-foreground">Manually create a channel, or simply drag a source stream here.</p>
                    <Button variant="outline" size="sm" on:click={openCreate}>New Channel</Button>
                </div>
            {:else}
                {#each filteredChannels as ch (ch.id)}
                    <!-- svelte-ignore a11y-no-static-element-interactions -->
                    <div
                        class="group flex select-none items-center gap-2 border-b px-3 py-2 transition-colors last:border-0
                            {draggingChannelId === ch.id ? 'opacity-40' : 'hover:bg-muted/30'}
                            {dragOverChannelId === ch.id && dragOverMode === 'assign' ? 'bg-primary/10 ring-1 ring-inset ring-primary' : ''}
                            {dragOverChannelId === ch.id && dragOverMode === 'reorder' ? 'bg-accent' : ''}
                            cursor-grab active:cursor-grabbing"
                        draggable="true"
                        on:dragstart={(e) => onChannelDragStart(e, ch)}
                        on:dragend={onDragEnd}
                        on:dragover={(e) => onChannelDragOver(e, ch.id)}
                        on:drop={(e) => onChannelDrop(e, ch)}
                    >
                        <!-- Grip icon -->
                        <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="currentColor" class="shrink-0 text-muted-foreground/30 group-hover:text-muted-foreground/60 transition-colors">
                            <circle cx="9" cy="5" r="1.2" /><circle cx="9" cy="12" r="1.2" /><circle cx="9" cy="19" r="1.2" />
                            <circle cx="15" cy="5" r="1.2" /><circle cx="15" cy="12" r="1.2" /><circle cx="15" cy="19" r="1.2" />
                        </svg>

                        <!-- Number -->
                        <span class="w-6 shrink-0 text-right font-mono text-xs text-muted-foreground">{ch.number || "—"}</span>

                        <!-- Logo -->
                        {#if ch.logo}
                            <img src={ch.logo} alt="" class="h-6 w-9 shrink-0 rounded object-contain" on:error={hideImg} />
                        {:else}
                            <div class="flex h-6 w-9 shrink-0 items-center justify-center rounded bg-muted">
                                <svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="text-muted-foreground/40"><rect x="2" y="7" width="20" height="15" rx="2" /><polyline points="17 2 12 7 7 2" /></svg>
                            </div>
                        {/if}

                        <!-- Name -->
                        <span class="min-w-0 flex-1 truncate text-sm font-medium">{ch.name}</span>

                        <!-- Assigned stream -->
                        {#if ch.stream}
                            <span class="hidden max-w-[110px] truncate text-xs text-muted-foreground sm:block">{ch.stream.name}</span>
                        {:else}
                            <span class="hidden shrink-0 text-xs italic text-muted-foreground/50 sm:block">no stream</span>
                        {/if}

                        <!-- Action buttons (show on hover) -->
                        <div class="flex shrink-0 gap-0.5 opacity-0 transition-opacity group-hover:opacity-100">
                            {#if ch.stream}
                                <button class="rounded p-1 text-blue-500 hover:bg-blue-500/10 hover:text-blue-400" title="Preview stream" on:click|stopPropagation={() => playStream(ch.stream.url, ch.name)}>
                                    <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10" /><polygon points="10 8 16 12 10 16 10 8" /></svg>
                                </button>
                                <button class="rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground" title="Copy stream URL" on:click|stopPropagation={() => copyStreamUrl(ch.name, ch.stream.url)}>
                                    <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" ry="2" /><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" /></svg>
                                </button>
                            {/if}
                            <button class="rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground" title="Edit" on:click|stopPropagation={() => openEdit(ch)}>
                                <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7" /><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z" /></svg>
                            </button>
                            <button class="rounded p-1 text-destructive/60 hover:bg-accent hover:text-destructive" title="Delete" on:click|stopPropagation={() => openDeleteConfirm(ch)}>
                                <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6" /><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" /><path d="M10 11v6" /><path d="M14 11v6" /><path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2" /></svg>
                            </button>
                        </div>
                    </div>
                {/each}
            {/if}
        </div>
    </div>

    <!-- ── RIGHT: Streams ──────────────────────────────────────────────────── -->
    <div class="flex min-w-0 flex-1 flex-col">
        <!-- Header + filters -->
        <div class="shrink-0 space-y-2 border-b bg-card px-4 py-3">
            <div class="flex items-center justify-between">
                <h2 class="text-sm font-semibold">
                    Streams <span class="font-normal text-muted-foreground">({streamTotal.toLocaleString()})</span>
                </h2>
                <span class="text-xs text-muted-foreground">← Drag streams in <i>Channels</i> panel to create channels</span>
            </div>
            <div class="flex gap-2">
                <Input placeholder="Search streams…" bind:value={streamSearch} on:input={onStreamSearch} class="h-8 flex-1 text-xs" />
                <select
                    bind:value={streamGroup}
                    on:change={() => {
                        streamPage = 1;
                        loadStreams();
                    }}
                    class="h-8 rounded-md border border-input bg-background px-2 py-1 text-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                    <option value="">All groups</option>
                    {#each streamGroups as g}<option value={g}>{g}</option>{/each}
                </select>
                <select
                    bind:value={streamSourceId}
                    on:change={() => {
                        streamPage = 1;
                        loadStreams();
                    }}
                    class="h-8 rounded-md border border-input bg-background px-2 py-1 text-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                    <option value={0}>All sources</option>
                    {#each sourceList as src}<option value={src.id}>{src.name}</option>{/each}
                </select>
            </div>
        </div>

        <!-- Stream list -->
        <div class="min-h-0 flex-1 overflow-y-auto">
            {#if streamsLoading}
                <div class="flex items-center justify-center py-16 text-sm text-muted-foreground">Loading…</div>
            {:else if streamList.length === 0}
                <div class="flex flex-col items-center justify-center gap-2 px-6 py-16 text-center">
                    <p class="text-sm font-medium">No streams found</p>
                    <p class="text-xs text-muted-foreground">
                        {#if streamSearch || streamGroup || streamSourceId}
                            Try clearing your filters.
                        {:else}
                            Add a source on the Sources page to import streams.
                        {/if}
                    </p>
                </div>
            {:else}
                {#each streamList as s (s.id)}
                    <!-- svelte-ignore a11y-no-static-element-interactions -->
                    <div class="group flex cursor-grab select-none items-center gap-2 border-b px-3 py-2 transition-colors last:border-0 hover:bg-muted/30 active:cursor-grabbing" draggable="true" on:dragstart={(e) => onStreamDragStart(e, s)} on:dragend={onDragEnd}>
                        <!-- Create channel button -->
                        <button class="shrink-0 rounded p-1 text-green-500 transition-colors hover:bg-green-500/10 hover:text-green-400" title="Create channel from this stream…" on:click|stopPropagation={() => openCreateFromStream(s)}>
                            <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="19" y1="12" x2="5" y2="12" /><polyline points="12 5 5 12 12 19" /></svg>
                        </button>
                        <!-- Copy stream URL button -->
                        {#if s.url}
                            <button class="shrink-0 rounded p-1 text-blue-500 transition-colors hover:bg-blue-500/10 hover:text-blue-400" title="Preview stream" on:click|stopPropagation={() => playStream(s.url, s.name)}>
                                <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10" /><polygon points="10 8 16 12 10 16 10 8" /></svg>
                            </button>
                            <button class="shrink-0 rounded p-1 text-muted-foreground transition-colors hover:bg-accent hover:text-foreground" title="Copy stream URL" on:click|stopPropagation={() => copyStreamUrl(s.name, s.url)}>
                                <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" ry="2" /><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" /></svg>
                            </button>
                        {:else}
                            <div class="w-6 shrink-0" />
                        {/if}
                        {#if s.logo}
                            <img src={s.logo} alt="" class="h-5 w-8 shrink-0 rounded object-contain" on:error={hideImg} />
                        {:else}
                            <div class="h-5 w-8 shrink-0 rounded bg-muted" />
                        {/if}
                        <span class="w-36 shrink-0 truncate text-sm">{s.name}</span>
                        <div class="w-16 shrink-0">
                            {#if s.group}
                                <Badge variant="secondary" class="text-xs">{s.group}</Badge>
                            {/if}
                        </div>
                        <span class="w-20 shrink-0 truncate text-xs text-muted-foreground" title={s.source?.name ?? ""}>{s.source?.name ?? ""}</span>
                        <span class="min-w-0 flex-1 truncate text-xs text-muted-foreground">{s.url ?? ""}</span>
                    </div>
                {/each}
            {/if}
        </div>

        <!-- Pagination -->
        <div class="flex shrink-0 items-center justify-between border-t bg-card px-4 py-2 text-xs text-muted-foreground">
            <span>
                {#if streamTotal > 0}
                    {(streamPage - 1) * streamLimit + 1}–{Math.min(streamPage * streamLimit, streamTotal)} of {streamTotal.toLocaleString()}
                {:else}
                    0 results
                {/if}
            </span>
            <div class="flex items-center gap-2">
                <select
                    class="rounded border bg-background px-1 py-0.5 text-xs"
                    bind:value={streamLimit}
                    on:change={() => {
                        streamPage = 1;
                        loadStreams();
                    }}
                >
                    {#each [50, 100, 150, 200] as n}
                        <option value={n}>{n} / page</option>
                    {/each}
                </select>
                <Button
                    variant="outline"
                    size="sm"
                    class="h-7 w-7 p-0"
                    disabled={streamPage <= 1}
                    on:click={() => {
                        streamPage--;
                        loadStreams();
                    }}
                >
                    <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 18 9 12 15 6" /></svg>
                </Button>
                <span class="px-2">{streamPage} / {streamTotalPages}</span>
                <Button
                    variant="outline"
                    size="sm"
                    class="h-7 w-7 p-0"
                    disabled={streamPage >= streamTotalPages}
                    on:click={() => {
                        streamPage++;
                        loadStreams();
                    }}
                >
                    <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 18 15 12 9 6" /></svg>
                </Button>
            </div>
        </div>
    </div>
</div>

<!-- ── Create channel from stream dialog ────────────────────────────────── -->
{#if createFromStreamOpen}
    <Dialog bind:open={createFromStreamOpen} title="Create Channel from Stream" maxWidth="max-w-md">
        <div class="space-y-4">
            <!-- Source stream info -->
            <div class="rounded-md border bg-muted/30 p-3">
                <p class="mb-1.5 text-xs font-medium uppercase tracking-wide text-muted-foreground">Source Stream</p>
                <div class="flex items-center gap-2">
                    {#if createFromStreamSource?.logo}
                        <img src={createFromStreamSource.logo} alt="" class="h-6 w-9 shrink-0 rounded object-contain" on:error={hideImg} />
                    {/if}
                    <p class="truncate font-medium">{createFromStreamSource?.name}</p>
                </div>
                {#if createFromStreamSource?.source}
                    <p class="mt-1 text-xs text-muted-foreground">Source: {createFromStreamSource.source.name}</p>
                {/if}
            </div>
            <!-- Editable channel fields -->
            <div class="grid grid-cols-3 gap-3">
                <div class="col-span-2 space-y-1.5">
                    <Label for="cfs-name">Channel Name *</Label>
                    <Input id="cfs-name" bind:value={createFromStreamForm.name} required placeholder="Channel name" />
                </div>
                <div class="space-y-1.5">
                    <Label for="cfs-num">Number</Label>
                    <Input id="cfs-num" type="number" bind:value={createFromStreamForm.number} placeholder="0" />
                </div>
            </div>
            <div class="space-y-1.5">
                <Label for="cfs-group">Group</Label>
                <Input id="cfs-group" bind:value={createFromStreamForm.group} placeholder="e.g. News" />
            </div>
        </div>
        <svelte:fragment slot="footer">
            <Button type="button" variant="outline" on:click={() => (createFromStreamOpen = false)}>Cancel</Button>
            <Button type="button" on:click={confirmCreateFromStream}>Create Channel</Button>
        </svelte:fragment>
    </Dialog>
{/if}

<!-- ── Assign confirm dialog (DnD) ─────────────────────────────────────── -->
{#if assignConfirmOpen}
    <Dialog bind:open={assignConfirmOpen} title="Assign Stream to Channel" maxWidth="max-w-md">
        <div class="space-y-4">
            <!-- Stream info -->
            <div class="rounded-md border bg-muted/30 p-3">
                <p class="mb-1.5 text-xs font-medium uppercase tracking-wide text-muted-foreground">Stream</p>
                <p class="truncate font-medium">{pendingStream?.name}</p>
                {#if pendingStream?.group}
                    <p class="mt-0.5 text-xs text-muted-foreground">{pendingStream.group}</p>
                {/if}
                {#if pendingStream?.source}
                    <p class="mt-0.5 text-xs text-muted-foreground">Source: {pendingStream.source.name}</p>
                {/if}
                {#if pendingStream?.url}
                    <p class="mt-1 truncate text-xs text-muted-foreground/70">{pendingStream.url}</p>
                {/if}
            </div>
            <!-- Target channel -->
            <div class="rounded-md border bg-muted/30 p-3">
                <p class="mb-1.5 text-xs font-medium uppercase tracking-wide text-muted-foreground">Target Channel</p>
                <p class="truncate font-medium">{pendingChannel?.name}</p>
                {#if pendingChannel?.stream}
                    <p class="mt-0.5 text-xs text-amber-600 dark:text-amber-400">⚠ Will replace: {pendingChannel.stream.name}</p>
                {/if}
            </div>
            <!-- Channel number -->
            <div class="space-y-1.5">
                <Label for="assign-ch-num">Channel Number</Label>
                <Input id="assign-ch-num" type="number" bind:value={pendingChannelNumber} placeholder="0" />
            </div>
        </div>
        <svelte:fragment slot="footer">
            <Button type="button" variant="outline" on:click={() => (assignConfirmOpen = false)}>Cancel</Button>
            <Button type="button" on:click={confirmStreamAssign}>Assign</Button>
        </svelte:fragment>
    </Dialog>
{/if}

<!-- ── Channel picker (for stream assign button) ─────────────────────────── -->
{#if chPickerOpen}
    <Dialog bind:open={chPickerOpen} title="Assign to channel" maxWidth="max-w-sm">
        <div class="space-y-1">
            <p class="mb-3 text-xs text-muted-foreground">Pick a channel to assign <span class="font-medium text-foreground">{chPickerStream?.name}</span> to:</p>
            {#each channelList as ch (ch.id)}
                <!-- svelte-ignore a11y-no-noninteractive-element-interactions -->
                <div role="button" tabindex="0" class="flex cursor-pointer items-center gap-2 rounded-md border px-3 py-2 text-sm transition-colors hover:bg-accent" on:click={() => pickChannelForStream(ch)} on:keydown={(e) => e.key === "Enter" && pickChannelForStream(ch)}>
                    {#if ch.logo}
                        <img src={ch.logo} alt="" class="h-5 w-8 shrink-0 rounded object-contain" on:error={hideImg} />
                    {:else}
                        <div class="flex h-5 w-8 shrink-0 items-center justify-center rounded bg-muted">
                            <svg xmlns="http://www.w3.org/2000/svg" width="9" height="9" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="text-muted-foreground/40"><rect x="2" y="7" width="20" height="15" rx="2" /><polyline points="17 2 12 7 7 2" /></svg>
                        </div>
                    {/if}
                    <span class="min-w-0 flex-1 truncate font-medium">{ch.name}</span>
                    {#if ch.stream}
                        <span class="shrink-0 text-xs text-muted-foreground">↺ replace</span>
                    {/if}
                </div>
            {:else}
                <p class="py-4 text-center text-sm text-muted-foreground">No channels yet. Create one first.</p>
            {/each}
        </div>
    </Dialog>
{/if}

<!-- ── Channel create / edit dialog ───────────────────────────────────────── -->
<Dialog bind:open={dialogOpen} title={editingChannel ? "Edit Channel" : "New Channel"} maxWidth="max-w-md">
    <form id="ch-form" on:submit|preventDefault={saveChannel} class="space-y-4">
        <div class="grid grid-cols-3 gap-3">
            <div class="col-span-2 space-y-1.5">
                <Label for="ch-name">Name *</Label>
                <Input id="ch-name" bind:value={form.name} required placeholder="Channel name" />
            </div>
            <div class="space-y-1.5">
                <Label for="ch-num">Number</Label>
                <Input id="ch-num" type="number" bind:value={form.number} placeholder="1" />
            </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
                <Label for="ch-group">Group</Label>
                <Input id="ch-group" bind:value={form.group} placeholder="e.g. News" />
            </div>
            <div class="space-y-1.5">
                <Label for="ch-tvgid">TVG ID</Label>
                <Input id="ch-tvgid" bind:value={form.tvg_id} placeholder="optional" />
            </div>
        </div>
        <div class="space-y-1.5">
            <Label for="ch-logo">Logo URL</Label>
            <Input id="ch-logo" bind:value={form.logo} placeholder="https://…" type="url" />
        </div>
        <div class="space-y-1.5">
            <Label>Stream</Label>
            {#if dialogSelectedStream}
                <div class="flex items-center gap-2 rounded-md border bg-muted/40 px-3 py-2">
                    <span class="flex-1 truncate text-sm">{dialogSelectedStream.name}</span>
                    {#if dialogSelectedStream.group}
                        <Badge variant="secondary" class="shrink-0">{dialogSelectedStream.group}</Badge>
                    {/if}
                    <button type="button" on:click={clearDialogStream} class="shrink-0 text-muted-foreground hover:text-foreground" aria-label="Clear stream">
                        <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg>
                    </button>
                </div>
            {:else}
                <Button type="button" variant="outline" class="w-full" on:click={openPicker}>
                    <svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="mr-2"><circle cx="11" cy="11" r="8" /><line x1="21" y1="21" x2="16.65" y2="16.65" /></svg>
                    Pick a stream…
                </Button>
            {/if}
        </div>
    </form>
    <svelte:fragment slot="footer">
        <Button type="button" variant="outline" on:click={() => (dialogOpen = false)}>Cancel</Button>
        <Button type="submit" form="ch-form">{editingChannel ? "Save changes" : "Create channel"}</Button>
    </svelte:fragment>
</Dialog>

<!-- ── Stream picker dialog (used from edit/create dialog) ────────────────── -->
<Dialog bind:open={pickerOpen} title="Pick a Stream" maxWidth="max-w-2xl">
    <div class="space-y-3">
        <div class="flex gap-2">
            <Input placeholder="Search by name…" bind:value={pickerSearch} on:input={onPickerSearch} class="flex-1" />
            <select
                bind:value={pickerGroup}
                on:change={() => {
                    pickerPage = 1;
                    loadPickerStreams();
                }}
                class="h-10 rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
                <option value="">All groups</option>
                {#each pickerGroups as g}<option value={g}>{g}</option>{/each}
            </select>
        </div>
        <div class="rounded-md border" style="max-height: 360px; overflow-y: auto;">
            {#if pickerLoading}
                <div class="flex items-center justify-center py-8 text-sm text-muted-foreground">Loading…</div>
            {:else if pickerStreams.length === 0}
                <div class="flex items-center justify-center py-8 text-sm text-muted-foreground">No streams found</div>
            {:else}
                <table class="w-full text-sm">
                    <tbody>
                        {#each pickerStreams as s (s.id)}
                            <!-- svelte-ignore a11y-no-noninteractive-element-interactions -->
                            <tr class="cursor-pointer border-b transition-colors last:border-0 hover:bg-accent" on:click={() => pickStream(s)} on:keydown={(e) => e.key === "Enter" && pickStream(s)} tabindex="0" role="option" aria-selected={form.stream_id === s.id}>
                                <td class="px-4 py-2.5 font-medium">{s.name}</td>
                                <td class="px-2 py-2.5 text-right">
                                    {#if s.group}<Badge variant="secondary">{s.group}</Badge>{/if}
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            {/if}
        </div>
        <div class="flex items-center justify-between text-xs text-muted-foreground">
            <span>{pickerTotal} stream{pickerTotal === 1 ? "" : "s"} found</span>
            <div class="flex gap-1">
                <Button
                    variant="outline"
                    size="sm"
                    disabled={pickerPage <= 1}
                    on:click={() => {
                        pickerPage--;
                        loadPickerStreams();
                    }}>Prev</Button
                >
                <span class="px-2 py-1">Page {pickerPage} / {Math.max(1, Math.ceil(pickerTotal / pickerLimit))}</span>
                <Button
                    variant="outline"
                    size="sm"
                    disabled={pickerPage * pickerLimit >= pickerTotal}
                    on:click={() => {
                        pickerPage++;
                        loadPickerStreams();
                    }}>Next</Button
                >
            </div>
        </div>
    </div>
</Dialog>
<!-- ── Delete channel confirm dialog ─────────────────────────────────────── -->
{#if deleteConfirmOpen}
    <Dialog bind:open={deleteConfirmOpen} title="Delete Channel" maxWidth="max-w-sm">
        <div class="space-y-3">
            <p class="text-sm">Are you sure you want to delete <span class="font-semibold">{deletingChannel?.name}</span>?</p>
            <p class="text-xs text-muted-foreground">This action cannot be undone.</p>
        </div>
        <svelte:fragment slot="footer">
            <Button type="button" variant="outline" on:click={() => (deleteConfirmOpen = false)}>Cancel</Button>
            <Button type="button" variant="destructive" on:click={confirmDeleteChannel}>Delete</Button>
        </svelte:fragment>
    </Dialog>
{/if}
