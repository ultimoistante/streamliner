<script lang="ts">
    import { onMount } from "svelte";
    import { streams as streamsApi } from "$lib/api";
    import type { Stream } from "$lib/types";
    import Button from "$lib/components/ui/button.svelte";
    import Input from "$lib/components/ui/input.svelte";
    import Badge from "$lib/components/ui/badge.svelte";
    import Separator from "$lib/components/ui/separator.svelte";

    let streamList: Stream[] = [];
    let groups: string[] = [];
    let loading = true;

    let search = "";
    let selectedGroup = "";
    let page = 1;
    const limit = 50;
    let total = 0;

    function hideImg(e: Event) {
        const img = e.target as HTMLImageElement;
        if (img) img.style.display = "none";
    }

    async function load() {
        loading = true;
        try {
            const res = await streamsApi.list({ page, limit, search, group: selectedGroup });
            streamList = res.data;
            total = res.total;
        } finally {
            loading = false;
        }
    }

    let searchTimer: ReturnType<typeof setTimeout>;
    function onSearch() {
        clearTimeout(searchTimer);
        page = 1;
        searchTimer = setTimeout(load, 300);
    }

    function onGroupChange() {
        page = 1;
        load();
    }

    onMount(async () => {
        groups = await streamsApi.listGroups();
        await load();
    });

    $: totalPages = Math.max(1, Math.ceil(total / limit));
</script>

<div class="space-y-6">
    <div>
        <h1 class="text-2xl font-bold tracking-tight">Streams</h1>
        <p class="text-sm text-muted-foreground">Browse all streams imported from your sources</p>
    </div>

    <Separator />

    <!-- Filters -->
    <div class="flex flex-wrap gap-3">
        <Input placeholder="Search by name…" bind:value={search} on:input={onSearch} class="w-64" />
        <select bind:value={selectedGroup} on:change={onGroupChange} class="h-10 rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring">
            <option value="">All groups</option>
            {#each groups as g}
                <option value={g}>{g}</option>
            {/each}
        </select>
        <div class="ml-auto flex items-center gap-1 text-sm text-muted-foreground">
            <span>{total.toLocaleString()} stream{total === 1 ? "" : "s"}</span>
        </div>
    </div>

    <!-- Table -->
    {#if loading}
        <div class="flex items-center justify-center py-16 text-muted-foreground">Loading…</div>
    {:else if streamList.length === 0}
        <div class="flex flex-col items-center justify-center gap-3 rounded-lg border border-dashed py-16 text-center">
            <p class="font-medium">No streams found</p>
            <p class="text-sm text-muted-foreground">
                {#if search || selectedGroup}
                    Try clearing your filters.
                {:else}
                    Add a source on the Sources page to import streams.
                {/if}
            </p>
        </div>
    {:else}
        <div class="rounded-lg border">
            <table class="w-full text-sm">
                <thead>
                    <tr class="border-b bg-muted/50">
                        <th class="py-3 pl-4 pr-2 text-left font-medium text-muted-foreground">Name</th>
                        <th class="px-2 py-3 text-left font-medium text-muted-foreground">Group</th>
                        <th class="px-2 py-3 text-left font-medium text-muted-foreground">Source</th>
                        <th class="px-2 py-3 text-left font-medium text-muted-foreground min-w-0">URL</th>
                    </tr>
                </thead>
                <tbody>
                    {#each streamList as s (s.id)}
                        <tr class="border-b last:border-0 hover:bg-muted/30 transition-colors">
                            <td class="py-2.5 pl-4 pr-2">
                                <div class="flex items-center gap-2">
                                    {#if s.logo}
                                        <img src={s.logo} alt="" class="h-5 w-8 shrink-0 rounded object-contain" on:error={hideImg} />
                                    {/if}
                                    <span class="font-medium">{s.name}</span>
                                </div>
                            </td>
                            <td class="px-2 py-2.5">
                                {#if s.group}
                                    <Badge variant="secondary">{s.group}</Badge>
                                {:else}
                                    <span class="text-muted-foreground">—</span>
                                {/if}
                            </td>
                            <td class="px-2 py-2.5 text-xs text-muted-foreground">
                                {s.source?.name ?? "—"}
                            </td>
                            <td class="px-2 py-2.5 max-w-[320px]">
                                <span class="block truncate text-xs text-muted-foreground font-mono">{s.url}</span>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>

        <!-- Pagination -->
        <div class="flex items-center justify-between text-sm text-muted-foreground">
            <span>Showing {(page - 1) * limit + 1}–{Math.min(page * limit, total)} of {total.toLocaleString()}</span>
            <div class="flex items-center gap-2">
                <Button
                    variant="outline"
                    size="sm"
                    disabled={page <= 1}
                    on:click={() => {
                        page--;
                        load();
                    }}
                >
                    Previous
                </Button>
                <span>Page {page} / {totalPages}</span>
                <Button
                    variant="outline"
                    size="sm"
                    disabled={page >= totalPages}
                    on:click={() => {
                        page++;
                        load();
                    }}
                >
                    Next
                </Button>
            </div>
        </div>
    {/if}
</div>
