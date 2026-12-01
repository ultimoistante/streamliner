<script lang="ts">
    import { onMount } from "svelte";
    import "../app.css";
    import { page } from "$app/stores";
    import Toaster from "$lib/components/ui/toaster.svelte";
    import Separator from "$lib/components/ui/separator.svelte";
    import VideoPlayer from "$lib/components/ui/video-player.svelte";
    import { auth as authApi } from "$lib/api";
    import { authState, authUsername, saveToken, clearToken, getToken, getRememberedUsername } from "$lib/stores/auth";

    const navItems = [
        { href: "/", label: "Channels", icon: "tv" },
        { href: "/sources", label: "Sources", icon: "database" },
        { href: "/streams", label: "Streams", icon: "list" },
    ];

    let linksOpen = false;
    let backupOpen = false;
    let copied: "m3u" | "m3u8" | null = null;
    let baseUrl = "";
    let isDark = false;

    // ── Backup / Restore ──────────────────────────────────────────────────────
    let restoreFile: FileList | undefined;
    let restoring = false;
    let restoreError = "";
    let restoreSuccess = "";

    async function downloadBackup() {
        const token = getToken();
        const res = await fetch("/api/backup", {
            headers: { Authorization: `Bearer ${token ?? ""}` },
        });
        if (!res.ok) return;
        const blob = await res.blob();
        const cd = res.headers.get("Content-Disposition") ?? "";
        const match = cd.match(/filename="([^"]+)"/);
        const fname = match ? match[1] : "streamliner-backup.zip";
        const url = URL.createObjectURL(blob);
        const a = document.createElement("a");
        a.href = url;
        a.download = fname;
        a.click();
        URL.revokeObjectURL(url);
    }

    async function doRestore() {
        if (!restoreFile || restoreFile.length === 0) return;
        restoreError = "";
        restoreSuccess = "";
        restoring = true;
        try {
            const token = getToken();
            const fd = new FormData();
            fd.append("file", restoreFile[0]);
            const res = await fetch("/api/restore", {
                method: "POST",
                headers: {
                    Authorization: `Bearer ${token ?? ""}`,
                },
                body: fd,
            });
            const body = await res.json();
            if (!res.ok) {
                restoreError = body?.error ?? `HTTP ${res.status}`;
            } else {
                restoreSuccess = `Restored: ${body.sources} sources, ${body.streams} streams, ${body.channels} channels.`;
            }
        } catch (e: unknown) {
            restoreError = (e as Error).message;
        } finally {
            restoring = false;
        }
    }

    // ── Auth form state ───────────────────────────────────────────────────────
    let setupUsername = "";
    let setupPassword = "";
    let setupPasswordConfirm = "";
    let loginUsername = "";
    let loginPassword = "";
    let loginRemember = true;
    let authError = "";
    let authSubmitting = false;

    function applyTheme(dark: boolean) {
        document.documentElement.classList.toggle("dark", dark);
        localStorage.setItem("theme", dark ? "dark" : "light");
    }

    function toggleTheme() {
        isDark = !isDark;
        applyTheme(isDark);
    }

    async function loadServerInfo() {
        try {
            const res = await fetch("/api/server-info", {
                headers: { Authorization: `Bearer ${getToken() ?? ""}` },
            });
            const data = await res.json();
            baseUrl = data.base_url ?? window.location.origin;
        } catch {
            baseUrl = window.location.origin;
        }
    }

    onMount(async () => {
        // Restore persisted theme or fall back to system preference.
        const stored = localStorage.getItem("theme");
        isDark = stored ? stored === "dark" : window.matchMedia("(prefers-color-scheme: dark)").matches;
        applyTheme(isDark);

        // Check auth status.
        try {
            const status = await authApi.status();
            if (!status.initialized) {
                authState.set("setup");
            } else if (status.authenticated) {
                authUsername.set(status.username ?? "");
                authState.set("authenticated");
                await loadServerInfo();
            } else {
                authState.set("login");
            }
        } catch {
            authState.set("login");
        }

        // Pre-fill remembered username.
        loginUsername = getRememberedUsername();
    });

    async function handleSetup() {
        authError = "";
        if (!setupUsername.trim() || !setupPassword) {
            authError = "All fields are required.";
            return;
        }
        if (setupPassword !== setupPasswordConfirm) {
            authError = "Passwords do not match.";
            return;
        }
        authSubmitting = true;
        try {
            const res = await authApi.setup(setupUsername.trim(), setupPassword);
            saveToken(res.token, res.username);
            await loadServerInfo();
        } catch (e: unknown) {
            authError = (e as Error).message;
        } finally {
            authSubmitting = false;
        }
    }

    async function handleLogin() {
        authError = "";
        if (!loginUsername.trim() || !loginPassword) {
            authError = "All fields are required.";
            return;
        }
        authSubmitting = true;
        try {
            const res = await authApi.login(loginUsername.trim(), loginPassword);
            saveToken(res.token, res.username, loginRemember);
            await loadServerInfo();
        } catch (e: unknown) {
            authError = (e as Error).message;
        } finally {
            authSubmitting = false;
        }
    }

    async function handleLogout() {
        try {
            await authApi.logout();
        } catch {
            /* ignore */
        }
        clearToken();
    }

    $: m3uUrl = `${baseUrl}/output/m3u`;
    $: m3u8Url = `${baseUrl}/output/m3u8`;

    async function copyUrl(type: "m3u" | "m3u8") {
        const url = type === "m3u" ? m3uUrl : m3u8Url;
        await navigator.clipboard.writeText(url);
        copied = type;
        setTimeout(() => (copied = null), 2000);
    }
</script>

<!-- ── Auth screens (setup / login) ─────────────────────────────────────── -->
{#if $authState === "loading"}
    <div class="flex h-screen items-center justify-center bg-background">
        <div class="flex flex-col items-center gap-3 text-muted-foreground">
            <svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" class="animate-pulse text-primary"><path d="M22 8.01V16a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h16a2 2 0 0 1 1.995 1.851L22 8.01z" /><path d="M7 15h0M2 9.5h20" /></svg>
            <span class="text-sm">Loading…</span>
        </div>
    </div>
{:else if $authState === "setup" || $authState === "login"}
    <div class="flex h-screen items-center justify-center bg-muted/40 p-4">
        <div class="w-full max-w-sm">
            <!-- Card -->
            <div class="rounded-xl border bg-card shadow-lg">
                <!-- Header -->
                <div class="flex flex-col items-center gap-2 border-b px-8 py-6">
                    <div class="flex items-center gap-2">
                        <svg xmlns="http://www.w3.org/2000/svg" width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-primary"><path d="M22 8.01V16a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h16a2 2 0 0 1 1.995 1.851L22 8.01z" /><path d="M7 15h0M2 9.5h20" /></svg>
                        <span class="text-xl font-semibold tracking-tight">Streamliner</span>
                    </div>
                    <p class="text-sm text-muted-foreground">
                        {#if $authState === "setup"}Set up your account to get started.{:else}Sign in to continue.{/if}
                    </p>
                </div>

                <!-- Form body -->
                <div class="px-8 py-6">
                    {#if $authState === "setup"}
                        <form on:submit|preventDefault={handleSetup} class="space-y-4">
                            <div class="space-y-1.5">
                                <label for="su-user" class="text-sm font-medium">Username</label>
                                <input id="su-user" type="text" bind:value={setupUsername} autocomplete="username" placeholder="Choose a username" required class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring" />
                            </div>
                            <div class="space-y-1.5">
                                <label for="su-pass" class="text-sm font-medium">Password</label>
                                <input id="su-pass" type="password" bind:value={setupPassword} autocomplete="new-password" placeholder="Choose a password" required class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring" />
                            </div>
                            <div class="space-y-1.5">
                                <label for="su-pass2" class="text-sm font-medium">Confirm Password</label>
                                <input id="su-pass2" type="password" bind:value={setupPasswordConfirm} autocomplete="new-password" placeholder="Repeat your password" required class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring" />
                            </div>
                            {#if authError}
                                <p class="rounded-md bg-destructive/10 px-3 py-2 text-xs text-destructive">{authError}</p>
                            {/if}
                            <button type="submit" disabled={authSubmitting} class="inline-flex h-9 w-full items-center justify-center rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground shadow transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50">
                                {authSubmitting ? "Setting up…" : "Create account"}
                            </button>
                        </form>
                    {:else}
                        <form on:submit|preventDefault={handleLogin} class="space-y-4">
                            <div class="space-y-1.5">
                                <label for="li-user" class="text-sm font-medium">Username</label>
                                <input id="li-user" type="text" bind:value={loginUsername} autocomplete="username" placeholder="Your username" required class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring" />
                            </div>
                            <div class="space-y-1.5">
                                <label for="li-pass" class="text-sm font-medium">Password</label>
                                <input id="li-pass" type="password" bind:value={loginPassword} autocomplete="current-password" placeholder="Your password" required class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring" />
                            </div>
                            <label class="flex cursor-pointer items-center gap-2 select-none">
                                <input type="checkbox" bind:checked={loginRemember} class="h-4 w-4 rounded border-input accent-primary" />
                                <span class="text-sm text-muted-foreground">Remember me</span>
                            </label>
                            {#if authError}
                                <p class="rounded-md bg-destructive/10 px-3 py-2 text-xs text-destructive">{authError}</p>
                            {/if}
                            <button type="submit" disabled={authSubmitting} class="inline-flex h-9 w-full items-center justify-center rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground shadow transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50">
                                {authSubmitting ? "Signing in…" : "Sign in"}
                            </button>
                        </form>
                    {/if}
                </div>
            </div>
        </div>
    </div>
{:else}
    <!-- ── Authenticated: full app layout ──────────────────────────────────── -->
    <div class="flex h-screen overflow-hidden bg-background">
        <!-- Sidebar -->
        <aside class="flex w-60 flex-shrink-0 flex-col border-r bg-card">
            <!-- Logo -->
            <div class="flex h-16 items-center gap-2 px-6">
                <svg xmlns="http://www.w3.org/2000/svg" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-primary">
                    <path d="M22 8.01V16a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h16a2 2 0 0 1 1.995 1.851L22 8.01z" />
                    <path d="M7 15h0M2 9.5h20" />
                </svg>
                <span class="text-lg font-semibold tracking-tight">Streamliner</span>
            </div>

            <Separator />

            <nav class="flex flex-col gap-1 p-3 pt-4">
                {#each navItems as item}
                    {@const active = $page.url.pathname === item.href}
                    <a
                        href={item.href}
                        class="flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors
							{active ? 'bg-accent text-accent-foreground' : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'}"
                    >
                        {#if item.icon === "tv"}
                            <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="7" width="20" height="15" rx="2" ry="2" /><polyline points="17 2 12 7 7 2" /></svg>
                        {:else if item.icon === "database"}
                            <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><ellipse cx="12" cy="5" rx="9" ry="3" /><path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3" /><path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5" /></svg>
                        {:else if item.icon === "list"}
                            <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="8" y1="6" x2="21" y2="6" /><line x1="8" y1="12" x2="21" y2="12" /><line x1="8" y1="18" x2="21" y2="18" /><line x1="3" y1="6" x2="3.01" y2="6" /><line x1="3" y1="12" x2="3.01" y2="12" /><line x1="3" y1="18" x2="3.01" y2="18" /></svg>
                        {/if}
                        {item.label}
                    </a>
                {/each}
            </nav>

            <div class="relative mt-auto p-4">
                <Separator class="mb-3" />

                <!-- Theme toggle -->
                <button on:click={toggleTheme} title={isDark ? "Switch to light mode" : "Switch to dark mode"} class="mb-1 flex w-full items-center gap-2 rounded-md px-3 py-2 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground">
                    {#if isDark}
                        <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5" /><line x1="12" y1="1" x2="12" y2="3" /><line x1="12" y1="21" x2="12" y2="23" /><line x1="4.22" y1="4.22" x2="5.64" y2="5.64" /><line x1="18.36" y1="18.36" x2="19.78" y2="19.78" /><line x1="1" y1="12" x2="3" y2="12" /><line x1="21" y1="12" x2="23" y2="12" /><line x1="4.22" y1="19.78" x2="5.64" y2="18.36" /><line x1="18.36" y1="5.64" x2="19.78" y2="4.22" /></svg>
                        Light mode
                    {:else}
                        <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" /></svg>
                        Dark mode
                    {/if}
                </button>

                <!-- Get links button -->
                <button on:click={() => (linksOpen = !linksOpen)} class="flex w-full items-center gap-2 rounded-md px-3 py-2 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground {linksOpen ? 'bg-accent text-accent-foreground' : ''}">
                    <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" /><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" /></svg>
                    Get links…
                    <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="ml-auto transition-transform {linksOpen ? 'rotate-180' : ''}"><polyline points="6 9 12 15 18 9" /></svg>
                </button>

                <!-- Backup / Restore button -->
                <button
                    on:click={() => {
                        backupOpen = !backupOpen;
                        if (backupOpen) {
                            restoreError = "";
                            restoreSuccess = "";
                        }
                    }}
                    class="mb-1 flex w-full items-center gap-2 rounded-md px-3 py-2 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground {backupOpen ? 'bg-accent text-accent-foreground' : ''}"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" /><polyline points="17 8 12 3 7 8" /><line x1="12" y1="3" x2="12" y2="15" /></svg>
                    Backup &amp; Restore
                    <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="ml-auto transition-transform {backupOpen ? 'rotate-180' : ''}"><polyline points="6 9 12 15 18 9" /></svg>
                </button>

                <!-- Popup panel -->
                {#if linksOpen}
                    <!-- svelte-ignore a11y-no-static-element-interactions -->
                    <div class="absolute bottom-full left-3 right-3 mb-1 rounded-lg border bg-popover p-3 shadow-lg" on:keydown={(e) => e.key === "Escape" && (linksOpen = false)}>
                        <p class="mb-2.5 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Output links</p>

                        <!-- M3U row -->
                        <div class="mb-2 space-y-1">
                            <p class="text-xs font-medium">M3U</p>
                            <div class="flex items-center gap-1 rounded-md border bg-muted/50 px-2 py-1.5">
                                <span class="min-w-0 flex-1 truncate font-mono text-[10px] text-muted-foreground">{m3uUrl}</span>
                                <button title="Copy URL" on:click={() => copyUrl("m3u")} class="shrink-0 rounded p-1 transition-colors hover:bg-accent hover:text-foreground {copied === 'm3u' ? 'text-green-500' : 'text-muted-foreground'}">
                                    {#if copied === "m3u"}
                                        <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12" /></svg>
                                    {:else}
                                        <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" ry="2" /><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" /></svg>
                                    {/if}
                                </button>
                                <a href="/output/m3u" download="playlist.m3u" title="Download" class="shrink-0 rounded p-1 text-muted-foreground transition-colors hover:bg-accent hover:text-foreground">
                                    <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" /><polyline points="7 10 12 15 17 10" /><line x1="12" y1="15" x2="12" y2="3" /></svg>
                                </a>
                            </div>
                        </div>

                        <!-- M3U8 row -->
                        <div class="space-y-1">
                            <p class="text-xs font-medium">M3U8</p>
                            <div class="flex items-center gap-1 rounded-md border bg-muted/50 px-2 py-1.5">
                                <span class="min-w-0 flex-1 truncate font-mono text-[10px] text-muted-foreground">{m3u8Url}</span>
                                <button title="Copy URL" on:click={() => copyUrl("m3u8")} class="shrink-0 rounded p-1 transition-colors hover:bg-accent hover:text-foreground {copied === 'm3u8' ? 'text-green-500' : 'text-muted-foreground'}">
                                    {#if copied === "m3u8"}
                                        <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12" /></svg>
                                    {:else}
                                        <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" ry="2" /><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" /></svg>
                                    {/if}
                                </button>
                                <a href="/output/m3u8" download="playlist.m3u8" title="Download" class="shrink-0 rounded p-1 text-muted-foreground transition-colors hover:bg-accent hover:text-foreground">
                                    <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" /><polyline points="7 10 12 15 17 10" /><line x1="12" y1="15" x2="12" y2="3" /></svg>
                                </a>
                            </div>
                        </div>
                    </div>
                {/if}

                <!-- Backup / Restore popup panel -->
                {#if backupOpen}
                    <div class="absolute bottom-full left-3 right-3 mb-1 rounded-lg border bg-popover p-3 shadow-lg">
                        <p class="mb-2.5 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Backup &amp; Restore</p>
                        <p class="mb-3 text-[11px] text-muted-foreground">Backup exports all sources, streams and channels. User credentials are never included.</p>

                        <!-- Download -->
                        <button on:click={downloadBackup} class="mb-3 flex w-full items-center justify-center gap-2 rounded-md bg-primary px-3 py-1.5 text-xs font-medium text-primary-foreground transition-colors hover:bg-primary/90">
                            <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" /><polyline points="7 10 12 15 17 10" /><line x1="12" y1="15" x2="12" y2="3" /></svg>
                            Download backup
                        </button>

                        <!-- Restore -->
                        <div class="space-y-1.5">
                            <p class="text-[11px] font-medium">Restore from backup</p>
                            <p class="text-[10px] text-amber-600 dark:text-amber-400">⚠ This replaces all current data.</p>
                            <input
                                type="file"
                                accept=".zip,application/zip"
                                bind:files={restoreFile}
                                on:change={() => {
                                    restoreError = "";
                                    restoreSuccess = "";
                                }}
                                class="w-full cursor-pointer rounded-md border border-input bg-background px-2 py-1 text-[11px] text-muted-foreground file:mr-2 file:rounded file:border-0 file:bg-muted file:px-2 file:py-0.5 file:text-[11px] file:font-medium"
                            />
                            {#if restoreError}
                                <p class="rounded bg-destructive/10 px-2 py-1 text-[11px] text-destructive">{restoreError}</p>
                            {/if}
                            {#if restoreSuccess}
                                <p class="rounded bg-green-500/10 px-2 py-1 text-[11px] text-green-600 dark:text-green-400">{restoreSuccess}</p>
                            {/if}
                            <button on:click={doRestore} disabled={!restoreFile || restoreFile.length === 0 || restoring} class="flex w-full items-center justify-center gap-2 rounded-md border border-input bg-background px-3 py-1.5 text-xs font-medium transition-colors hover:bg-accent hover:text-accent-foreground disabled:pointer-events-none disabled:opacity-40">
                                <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="1 4 1 10 7 10" /><path d="M3.51 15a9 9 0 1 0 .49-3.22" /></svg>
                                {restoring ? "Restoring…" : "Restore"}
                            </button>
                        </div>
                    </div>
                {/if}

                <!-- Logged-in user + logout -->
                <Separator class="my-3" />
                <div class="flex items-center gap-2 px-1">
                    <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="shrink-0 text-muted-foreground"><circle cx="12" cy="8" r="4" /><path d="M4 20c0-4 3.6-7 8-7s8 3 8 7" /></svg>
                    <span class="min-w-0 flex-1 truncate text-xs text-muted-foreground">{$authUsername}</span>
                    <button on:click={handleLogout} title="Sign out" class="shrink-0 rounded p-1 text-muted-foreground transition-colors hover:bg-accent hover:text-foreground">
                        <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" /><polyline points="16 17 21 12 16 7" /><line x1="21" y1="12" x2="9" y2="12" /></svg>
                    </button>
                </div>
                <div class="mt-2 px-1 text-right text-[10px] text-muted-foreground/60" title="Version (commit · date)">{__APP_VERSION__}</div>
            </div>
        </aside>

        <!-- Main content -->
        <main class="flex flex-1 flex-col overflow-hidden">
            <div class="flex-1 overflow-y-auto p-6">
                <slot />
            </div>
        </main>
    </div>
{/if}

<Toaster />
<VideoPlayer />
