<script lang="ts">
    import { onMount } from "svelte";
    import { sources as sourcesApi, streams as streamsApi } from "$lib/api";
    import type { Source, Stream } from "$lib/types";
    import { toast } from "$lib/stores/toast";
    import { playStream } from "$lib/stores/player";
    import Button from "$lib/components/ui/button.svelte";
    import Input from "$lib/components/ui/input.svelte";
    import Label from "$lib/components/ui/label.svelte";
    import Badge from "$lib/components/ui/badge.svelte";
    import Dialog from "$lib/components/ui/dialog.svelte";
    import Separator from "$lib/components/ui/separator.svelte";

    let sourceList: Source[] = [];
    let loading = true;

    // ── Add / Edit dialog ─────────────────────────────────────────────────────
    let dialogOpen = false;
    let editingSource: Source | null = null;
    let addTab: "url" | "file" = "url";

    // form fields
    let formName = "";
    let formUrl = "";
    let formUserAgent = "";
    let formRefreshMode: "interval" | "cron" = "interval";
    let formRefreshHours = 0;
    let formRefreshCron = "";
    let fileInput: HTMLInputElement;
    let saving = false;

    const REFRESH_HOUR_OPTIONS = [
        { value: 0, label: "Disabled" },
        { value: 1, label: "Every hour" },
        { value: 2, label: "Every 2 hours" },
        { value: 3, label: "Every 3 hours" },
        { value: 6, label: "Every 6 hours" },
        { value: 8, label: "Every 8 hours" },
        { value: 12, label: "Every 12 hours" },
        { value: 24, label: "Every 24 hours" },
        { value: 36, label: "Every 36 hours" },
        { value: 48, label: "Every 48 hours" },
        { value: 72, label: "Every 72 hours" },
        { value: 168, label: "Every week" },
    ];

    const USER_AGENT_PRESETS = [
        { value: "", label: "(Use Default)" },
        { value: "VLC/3.0.21 LibVLC/3.0.21", label: "VLC" },
        { value: "Kodi/21.0 (X11; Linux x86_64)", label: "Kodi" },
        { value: "TiviMate/4.7.0", label: "TiviMate" },
        { value: "PerfectPlayer/1.5", label: "Perfect Player" },
        {
            value: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
            label: "Chrome",
        },
    ];

    function openAddDialog() {
        editingSource = null;
        addTab = "url";
        formName = "";
        formUrl = "";
        formUserAgent = "";
        formRefreshMode = "interval";
        formRefreshHours = 0;
        formRefreshCron = "";
        dialogOpen = true;
    }

    function openEditDialog(src: Source) {
        editingSource = src;
        formName = src.name;
        formUrl = src.url;
        formUserAgent = src.user_agent ?? "";
        formRefreshHours = src.refresh_interval_hours ?? 0;
        formRefreshCron = src.refresh_cron ?? "";
        formRefreshMode = src.refresh_cron ? "cron" : "interval";
        dialogOpen = true;
    }

    async function saveSource() {
        saving = true;
        try {
            if (editingSource) {
                // Edit mode
                const updated = await sourcesApi.update(editingSource.id, {
                    name: formName || undefined,
                    url: formUrl || undefined,
                    user_agent: formUserAgent,
                    refresh_interval_hours: formRefreshMode === "interval" ? Number(formRefreshHours) : 0,
                    refresh_cron: formRefreshMode === "cron" ? formRefreshCron.trim() : "",
                });
                sourceList = sourceList.map((s) => (s.id === updated.id ? updated : s));
                toast(`Source "${updated.name}" updated`, { variant: "success" });
                dialogOpen = false;
            } else if (addTab === "url") {
                if (!formUrl.trim()) {
                    toast("Please enter a URL", { variant: "destructive" });
                    return;
                }
                const created = await sourcesApi.createFromUrl(formName, formUrl.trim(), {
                    user_agent: formUserAgent,
                    refresh_interval_hours: formRefreshMode === "interval" ? Number(formRefreshHours) : 0,
                    refresh_cron: formRefreshMode === "cron" ? formRefreshCron.trim() : "",
                });
                sourceList = [...sourceList, created];
                toast(`Source "${created.name}" added — ${created.stream_count} streams loaded`, {
                    variant: "success",
                });
                dialogOpen = false;
            } else {
                const file = fileInput?.files?.[0];
                if (!file) {
                    toast("Please select a file", { variant: "destructive" });
                    return;
                }
                const created = await sourcesApi.createFromFile(formName, file);
                sourceList = [...sourceList, created];
                toast(`Source "${created.name}" added — ${created.stream_count} streams loaded`, {
                    variant: "success",
                });
                dialogOpen = false;
            }
        } catch (e: unknown) {
            toast((e as Error).message, { variant: "destructive" });
        } finally {
            saving = false;
        }
    }

    // ── Refresh ───────────────────────────────────────────────────────────────
    let refreshingId: number | null = null;

    async function refreshSource(src: Source) {
        refreshingId = src.id;
        try {
            const updated = await sourcesApi.refresh(src.id);
            sourceList = sourceList.map((s) => (s.id === updated.id ? { ...updated } : s));
            toast(`Refreshed "${updated.name}" — ${updated.stream_count} streams`, {
                variant: "success",
            });
        } catch (e: unknown) {
            toast((e as Error).message, { variant: "destructive" });
        } finally {
            refreshingId = null;
        }
    }

    // ── Delete confirm dialog ─────────────────────────────────────────────────
    let deleteConfirmOpen = false;
    let sourceToDelete: Source | null = null;

    function openDeleteConfirm(src: Source) {
        sourceToDelete = src;
        deleteConfirmOpen = true;
    }

    async function confirmDeleteSource() {
        if (!sourceToDelete) return;
        const src = sourceToDelete;
        deleteConfirmOpen = false;
        sourceToDelete = null;
        try {
            await sourcesApi.delete(src.id);
            sourceList = sourceList.filter((s) => s.id !== src.id);
            toast(`Source "${src.name}" deleted`, { variant: "success" });
        } catch (e: unknown) {
            toast((e as Error).message, { variant: "destructive" });
        }
    }

    async function copySourceUrl(name: string, url: string) {
        await navigator.clipboard.writeText(url);
        toast(`Stream URL of "${name}" copied to clipboard`, { variant: "success" });
    }

    // ── Stream picker (for source preview) ───────────────────────────────────
    let pickerSourceId: number | null = null;
    let pickerStreams: Stream[] = [];
    let pickerLoading = false;

    async function openStreamPicker(src: Source) {
        if (pickerSourceId === src.id) {
            pickerSourceId = null;
            return;
        }
        pickerSourceId = src.id;
        pickerStreams = [];
        pickerLoading = true;
        try {
            const res = await streamsApi.list({ source_id: src.id, limit: 10, page: 1 });
            pickerStreams = res.data;
        } catch {
            toast("Failed to load streams", { variant: "destructive" });
            pickerSourceId = null;
        } finally {
            pickerLoading = false;
        }
    }

    function formatRefreshSchedule(src: Source): string {
        if (src.refresh_cron) return `Cron: ${src.refresh_cron}`;
        if (src.refresh_interval_hours && src.refresh_interval_hours > 0) {
            const h = src.refresh_interval_hours;
            if (h === 1) return "Every hour";
            if (h === 168) return "Every week";
            return `Every ${h}h`;
        }
        return "—";
    }

    function formatDate(iso: string | null): string {
        if (!iso) return "—";
        return new Date(iso).toLocaleString(undefined, {
            month: "short",
            day: "numeric",
            hour: "2-digit",
            minute: "2-digit",
        });
    }

    function onUserAgentPresetChange(e: Event) {
        const v = (e.target as HTMLSelectElement).value;
        if (v !== "__custom__") formUserAgent = v;
    }

    onMount(async () => {
        try {
            sourceList = await sourcesApi.list();
        } finally {
            loading = false;
        }
    });
</script>

<div class="space-y-6">
    <div class="flex items-center justify-between">
        <div>
            <h1 class="text-2xl font-bold tracking-tight">Sources</h1>
            <p class="text-sm text-muted-foreground">Import M3U/M3U8 playlists from URLs or files</p>
        </div>
        <Button on:click={openAddDialog}>
            <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="mr-2"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg>
            Add Source
        </Button>
    </div>

    <Separator />

    {#if loading}
        <div class="flex items-center justify-center py-16 text-muted-foreground">Loading…</div>
    {:else if sourceList.length === 0}
        <div class="flex flex-col items-center justify-center gap-3 rounded-lg border border-dashed py-16 text-center">
            <svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" class="text-muted-foreground"><ellipse cx="12" cy="5" rx="9" ry="3" /><path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3" /><path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5" /></svg>
            <p class="font-medium">No sources yet</p>
            <p class="text-sm text-muted-foreground">Add your first M3U source to import streams.</p>
            <Button variant="outline" on:click={openAddDialog}>Add Source</Button>
        </div>
    {:else}
        <div class="rounded-lg border">
            <table class="w-full text-sm">
                <thead>
                    <tr class="border-b bg-muted/50">
                        <th class="w-36 py-3 pl-4 pr-2 text-left font-medium text-muted-foreground">Name</th>
                        <th class="px-2 py-3 text-left font-medium text-muted-foreground">Source</th>
                        <th class="px-2 py-3 text-left font-medium text-muted-foreground">Streams</th>
                        <th class="px-2 py-3 text-left font-medium text-muted-foreground">Refresh</th>
                        <th class="px-2 py-3 text-left font-medium text-muted-foreground">Last refreshed</th>
                        <th class="py-3 pl-2 pr-4 text-right font-medium text-muted-foreground">Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {#each sourceList as src (src.id)}
                        <tr class="border-b last:border-0 hover:bg-muted/30 transition-colors">
                            <td class="w-36 max-w-[9rem] py-3 pl-4 pr-2 font-medium"><span class="block truncate" title={src.name}>{src.name}</span></td>
                            <td class="px-2 py-3 max-w-xs">
                                {#if src.url}
                                    <span class="text-xs text-muted-foreground truncate block max-w-[260px]">{src.url}</span>
                                {:else}
                                    <Badge variant="outline">Uploaded file</Badge>
                                {/if}
                            </td>
                            <td class="px-2 py-3">
                                <Badge variant="secondary">{src.stream_count}</Badge>
                            </td>
                            <td class="px-2 py-3 text-xs text-muted-foreground whitespace-nowrap">
                                {#if src.url}
                                    {formatRefreshSchedule(src)}
                                    {#if src.next_refresh_at}
                                        <div class="text-xs text-muted-foreground/60">Next: {formatDate(src.next_refresh_at)}</div>
                                    {/if}
                                {:else}
                                    —
                                {/if}
                            </td>
                            <td class="px-2 py-3 text-xs text-muted-foreground">
                                {formatDate(src.last_refreshed_at ?? src.created_at)}
                            </td>
                            <td class="py-3 pl-2 pr-4 text-right">
                                <div class="flex items-center justify-end gap-1">
                                    <div class="relative">
                                        <Button variant="ghost" size="icon" on:click={() => openStreamPicker(src)} title="Preview a stream" class={pickerSourceId === src.id ? "text-blue-500" : ""}>
                                            <svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10" /><polygon points="10 8 16 12 10 16 10 8" /></svg>
                                        </Button>
                                        {#if pickerSourceId === src.id}
                                            <div class="absolute right-0 top-full z-30 mt-1 w-64 rounded-lg border bg-popover shadow-lg">
                                                <p class="border-b px-3 py-2 text-xs font-semibold text-muted-foreground">Pick a stream to preview</p>
                                                {#if pickerLoading}
                                                    <div class="px-3 py-4 text-center text-xs text-muted-foreground">Loading…</div>
                                                {:else if pickerStreams.length === 0}
                                                    <div class="px-3 py-4 text-center text-xs text-muted-foreground">No streams found</div>
                                                {:else}
                                                    {#each pickerStreams as ps}
                                                        <button
                                                            class="flex w-full items-center gap-2 px-3 py-2 text-left text-xs hover:bg-accent"
                                                            on:click={() => {
                                                                pickerSourceId = null;
                                                                playStream(ps.url, ps.name);
                                                            }}
                                                        >
                                                            {#if ps.logo}
                                                                <img src={ps.logo} alt="" class="h-4 w-6 shrink-0 rounded object-contain" />
                                                            {/if}
                                                            <span class="min-w-0 flex-1 truncate">{ps.name}</span>
                                                            {#if ps.group}
                                                                <span class="shrink-0 text-muted-foreground">{ps.group}</span>
                                                            {/if}
                                                        </button>
                                                    {/each}
                                                    <p class="border-t px-3 py-1.5 text-center text-[10px] text-muted-foreground/60">Showing first 10 streams</p>
                                                {/if}
                                            </div>
                                        {/if}
                                    </div>
                                    {#if src.url}
                                        <Button variant="ghost" size="icon" on:click={() => copySourceUrl(src.name, src.url)} title="Copy source URL">
                                            <svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" ry="2" /><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" /></svg>
                                        </Button>
                                        <Button variant="ghost" size="icon" on:click={() => openEditDialog(src)} title="Settings">
                                            <svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
                                                ><circle cx="12" cy="12" r="3" /><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" /></svg
                                            >
                                        </Button>
                                    {/if}
                                    <Button variant="ghost" size="icon" disabled={refreshingId === src.id} on:click={() => refreshSource(src)} title="Refresh now">
                                        <svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class={refreshingId === src.id ? "animate-spin" : ""}><polyline points="23 4 23 10 17 10" /><polyline points="1 20 1 14 7 14" /><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15" /></svg>
                                    </Button>
                                    <Button variant="ghost" size="icon" on:click={() => openDeleteConfirm(src)} title="Delete" class="text-destructive hover:text-destructive">
                                        <svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6" /><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" /><path d="M10 11v6" /><path d="M14 11v6" /><path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2" /></svg>
                                    </Button>
                                </div>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>
    {/if}
</div>

<!-- ── Add / Edit source dialog ───────────────────────────────────────────── -->
<Dialog bind:open={dialogOpen} title={editingSource ? "Source Settings" : "Add Source"} maxWidth="max-w-2xl">
    <!-- Tab switcher (only for add mode) -->
    {#if !editingSource}
        <div class="mb-5 flex rounded-lg border p-1 bg-muted/40 gap-1">
            <button type="button" class="flex-1 rounded-md py-1.5 text-sm font-medium transition-colors {addTab === 'url' ? 'bg-background shadow-sm' : 'text-muted-foreground hover:text-foreground'}" on:click={() => (addTab = "url")}>From URL</button>
            <button type="button" class="flex-1 rounded-md py-1.5 text-sm font-medium transition-colors {addTab === 'file' ? 'bg-background shadow-sm' : 'text-muted-foreground hover:text-foreground'}" on:click={() => (addTab = "file")}>Upload File</button>
        </div>
    {/if}

    <form id="src-form" on:submit|preventDefault={saveSource}>
        {#if !editingSource && addTab === "file"}
            <!-- File upload (simple, single column) -->
            <div class="space-y-4">
                <div class="space-y-1.5">
                    <Label for="src-file">M3U file *</Label>
                    <input id="src-file" type="file" accept=".m3u,.m3u8,audio/x-mpegurl,application/x-mpegurl" bind:this={fileInput} required class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50" />
                </div>
                <div class="space-y-1.5">
                    <Label for="src-file-name">Name (optional)</Label>
                    <Input id="src-file-name" bind:value={formName} placeholder="My IPTV source" />
                </div>
            </div>
        {:else}
            <!-- URL source: two-column layout -->
            <div class="grid grid-cols-2 gap-x-8 gap-y-4">
                <!-- Left column -->
                <div class="space-y-4">
                    <div class="space-y-1.5">
                        <Label for="src-name">Name</Label>
                        <p class="text-xs text-muted-foreground">Friendly name for this source</p>
                        <Input id="src-name" bind:value={formName} placeholder="My IPTV source" />
                    </div>
                    <div class="space-y-1.5">
                        <Label for="src-url"
                            >URL {#if !editingSource}*{/if}</Label
                        >
                        <p class="text-xs text-muted-foreground">Direct URL to the M3U playlist</p>
                        <Input id="src-url" type="url" bind:value={formUrl} placeholder="http://example.com/playlist.m3u" />
                    </div>
                </div>

                <!-- Right column -->
                <div class="space-y-4">
                    <!-- User-Agent -->
                    <div class="space-y-1.5">
                        <Label for="src-ua">User-Agent</Label>
                        <p class="text-xs text-muted-foreground">Header sent when fetching this source</p>
                        <select id="src-ua-preset" class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring" value={USER_AGENT_PRESETS.some((p) => p.value === formUserAgent) ? formUserAgent : "__custom__"} on:change={onUserAgentPresetChange}>
                            {#each USER_AGENT_PRESETS as p}
                                <option value={p.value}>{p.label}</option>
                            {/each}
                            {#if !USER_AGENT_PRESETS.some((p) => p.value === formUserAgent)}
                                <option value="__custom__">Custom</option>
                            {/if}
                        </select>
                        <Input id="src-ua" bind:value={formUserAgent} placeholder="(use default)" class="mt-1.5 text-xs" />
                    </div>

                    <!-- Refresh schedule -->
                    <div class="space-y-1.5">
                        <div class="flex items-center justify-between">
                            <Label>Refresh Schedule</Label>
                            <button
                                type="button"
                                class="text-xs text-primary hover:underline"
                                on:click={() => {
                                    formRefreshMode = formRefreshMode === "interval" ? "cron" : "interval";
                                }}
                            >
                                {#if formRefreshMode === "interval"}Use cron schedule{:else}Use interval{/if}
                            </button>
                        </div>
                        <p class="text-xs text-muted-foreground">How often to automatically re-fetch</p>
                        {#if formRefreshMode === "interval"}
                            <select class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring" bind:value={formRefreshHours}>
                                {#each REFRESH_HOUR_OPTIONS as opt}
                                    <option value={opt.value}>{opt.label}</option>
                                {/each}
                            </select>
                        {:else}
                            <Input bind:value={formRefreshCron} placeholder="0 */6 * * *  (min hour dom month dow)" class="font-mono text-xs" />
                            <p class="text-xs text-muted-foreground/70">Standard 5-field cron: minute hour day month weekday</p>
                        {/if}
                    </div>
                </div>
            </div>
        {/if}
    </form>

    <svelte:fragment slot="footer">
        <Button type="button" variant="outline" on:click={() => (dialogOpen = false)}>Cancel</Button>
        <Button type="submit" form="src-form" disabled={saving}>
            {#if saving}
                <svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="mr-2 animate-spin"><path d="M21 12a9 9 0 1 1-6.219-8.56" /></svg>
                {editingSource ? "Saving…" : "Importing…"}
            {:else}
                {editingSource ? "Save" : "Add source"}
            {/if}
        </Button>
    </svelte:fragment>
</Dialog>

<!-- ── Delete source confirm dialog ──────────────────────────────────────── -->
<Dialog bind:open={deleteConfirmOpen} title="Delete Source">
    {#if sourceToDelete}
        <p class="text-sm text-muted-foreground">
            Are you sure you want to delete <span class="font-semibold text-foreground">{sourceToDelete.name}</span>? This will permanently remove the source and all its streams.
        </p>
    {/if}

    <svelte:fragment slot="footer">
        <Button type="button" variant="outline" on:click={() => (deleteConfirmOpen = false)}>Cancel</Button>
        <Button type="button" variant="destructive" on:click={confirmDeleteSource}>Delete</Button>
    </svelte:fragment>
</Dialog>
