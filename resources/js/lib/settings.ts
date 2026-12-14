import type { PageTab } from '@/components/ui';

/** The Settings tabs: two switch in place on /settings, and AI connections is its own page. */
export const settingsTabs: PageTab[] = [
    { key: 'lab', label: 'Sites and look', href: '/settings' },
    { key: 'sign-in', label: 'Sign-in', href: '/settings?tab=sign-in' },
    { key: 'connections', label: 'AI connections', href: '/settings/connections' },
];
