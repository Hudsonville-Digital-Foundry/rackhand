import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';
import type { ComponentType } from 'react';

import { live } from './lib/live';

type PageModule = { default: ComponentType };

// A module keeps its own pages in modules/<id>/resources/js/pages, beside its Go code.
const pages = import.meta.glob<PageModule>(['./pages/**/*.tsx', '../../modules/*/resources/js/pages/**/*.tsx']);

function resolve(name: string) {
    const page =
        pages[`./pages/${name}.tsx`] ??
        Object.entries(pages).find(([path]) => path.endsWith(`/resources/js/pages/${name}.tsx`))?.[1];

    if (!page) {
        throw new Error(`Page not found: ${name}`);
    }

    return page().then((module) => module.default);
}

void createInertiaApp({
    serverHead: true,
    resolve,
    title: (title) => (title && title !== 'Rackhand' ? `${title} · Rackhand` : 'Rackhand'),
    live: { transport: live.transport },
    progress: {
        color: 'var(--primary)',
    },
});

if (import.meta.env.DEV && typeof document !== 'undefined') {
    document.addEventListener('laravel:restarted', (event) => {
        event.preventDefault();
        router.reload();
    });
}

// The service worker makes Rackhand installable, shows its push notifications, and shows an
// offline page when the server can't be reached. Pages always come from the server.
if (!import.meta.env.DEV && typeof navigator !== 'undefined' && 'serviceWorker' in navigator) {
    window.addEventListener('load', () => {
        navigator.serviceWorker.register('/sw.js', { scope: '/' }).catch(() => {});
    });
}
