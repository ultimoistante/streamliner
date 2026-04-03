import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

/** @type {import('@sveltejs/kit').Config} */
const config = {
    preprocess: vitePreprocess(),
    kit: {
        adapter: adapter({
            // Output to dist/ so the Go binary can embed frontend/dist
            pages: 'dist',
            assets: 'dist',
            // SPA fallback: all unmatched routes serve index.html (handled by Go backend too).
            fallback: 'index.html'
        }),
        alias: {
            $lib: 'src/lib'
        }
    }
};

export default config;
