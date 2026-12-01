import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import { execSync } from 'node:child_process';

// "<short commit> · <commit date>" (ISO date only), or "dev" outside a git checkout.
function appVersion(): string {
    try {
        const out = execSync('git log -1 --format=%h%n%cs', { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] });
        const [hash, date] = out.trim().split('\n');
        return hash && date ? `${hash} · ${date}` : 'dev';
    } catch {
        return 'dev';
    }
}

export default defineConfig({
    plugins: [sveltekit()],
    define: {
        __APP_VERSION__: JSON.stringify(appVersion())
    },
    server: {
        port: 5173,
        proxy: {
            '/api': {
                target: 'http://localhost:8080',
                changeOrigin: true
            },
            '/output': {
                target: 'http://localhost:8080',
                changeOrigin: true
            }
        }
    }
});
