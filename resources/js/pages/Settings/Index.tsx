import { router, useForm, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useState } from 'react';

import { SiteDialog } from '@/components/lab/forms';
import {
    Button,
    buttonVariants,
    Cell,
    Field,
    Input,
    PageHeader,
    PageTabs,
    Panel,
    Table,
    Textarea,
} from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { settingsTabs } from '@/lib/settings';
import type { AuthUser, SharedProps, Site } from '@/types';

type Tab = 'lab' | 'sign-in';

interface Props {
    logins: AuthUser[];
    user_id: number;
    sso: { name: string; linked: boolean } | null;
    /** Whether this session signed in or confirmed through single sign-on in the last few minutes. */
    sso_confirmed: boolean;
    theme: { title: string; custom_css: string };
    /** Whether the server loads a theme file (RACKHAND_THEME_CSS). */
    theme_file: boolean;
}

export default function Settings({ logins, user_id, sso, sso_confirmed, theme, theme_file }: Props) {
    const { sites = [] } = usePage<SharedProps>().props;
    const [site, setSite] = useState<{ site: Site | null } | null>(null);
    const [tab, setTab] = useState<Tab>(() =>
        typeof window !== 'undefined' && new URLSearchParams(window.location.search).get('tab') === 'sign-in'
            ? 'sign-in'
            : 'lab',
    );
    const switchTab = (next: string) => {
        if (next === 'connections') return;
        setTab(next as Tab);
        window.history.replaceState(window.history.state, '', next === 'lab' ? '/settings' : `/settings?tab=${next}`);
    };

    return (
        <AppLayout title="Settings">
            <PageHeader title="Settings" />
            <PageTabs
                label="Settings"
                tabs={settingsTabs.map((t) => (t.key === 'connections' ? t : { ...t, href: undefined }))}
                value={tab}
                onChange={switchTab}
            />
            <div className="space-y-6">
                {tab === 'lab' && (
                    <>
                        <Panel
                            title="Sites"
                            description="Places with their own racks, such as the main lab and a mini rack somewhere else."
                            actions={
                                <Button size="sm" variant="outline" onClick={() => setSite({ site: null })}>
                                    <Plus /> Add a site
                                </Button>
                            }
                        >
                            <Table headers={['Name', 'Location', '']} hideOnPhones={[2]}>
                                {sites.map((s) => (
                                    <tr key={s.id}>
                                        <Cell className="font-medium">{s.name}</Cell>
                                        <Cell className="text-sm text-muted-foreground">{s.location}</Cell>
                                        <Cell className="text-right">
                                            <Button size="sm" variant="ghost" onClick={() => setSite({ site: s })}>
                                                Edit
                                            </Button>
                                        </Cell>
                                    </tr>
                                ))}
                            </Table>
                        </Panel>

                        <ThemePanel theme={theme} themeFile={theme_file} />
                    </>
                )}

                {tab === 'sign-in' && (
                    <>
                        <Panel title="Who can sign in" description="Everyone here sees and changes the whole lab.">
                            <Table headers={['Name', 'Email', '']} hideOnPhones={[2]}>
                                {logins.map((login) => (
                                    <tr key={login.id}>
                                        <Cell>{login.name}</Cell>
                                        <Cell>{login.email}</Cell>
                                        <Cell className="text-right">
                                            {login.id !== user_id && (
                                                <Button
                                                    size="sm"
                                                    variant="ghost"
                                                    onClick={() =>
                                                        router.delete(`/settings/logins/${login.id}`, {
                                                            preserveScroll: true,
                                                        })
                                                    }
                                                >
                                                    Remove
                                                </Button>
                                            )}
                                        </Cell>
                                    </tr>
                                ))}
                            </Table>
                            <LoginForm />
                        </Panel>

                        <PasswordPanel sso={sso} confirmed={sso_confirmed} />

                        {sso && (
                            <Panel title={sso.name} description={`Sign in to Rackhand with your ${sso.name} account.`}>
                                {sso.linked ? (
                                    <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
                                        <span>Your login is linked.</span>
                                        <Button
                                            size="sm"
                                            variant="outline"
                                            onClick={() => router.delete('/settings/sso', { preserveScroll: true })}
                                        >
                                            Unlink
                                        </Button>
                                    </div>
                                ) : (
                                    <a href="/settings/sso" className={buttonVariants({ size: 'sm' })}>
                                        Link {sso.name}
                                    </a>
                                )}
                            </Panel>
                        )}
                    </>
                )}
            </div>
            <SiteDialog open={site !== null} site={site?.site ?? null} onClose={() => setSite(null)} />
        </AppLayout>
    );
}

function ThemePanel({ theme, themeFile }: { theme: Props['theme']; themeFile: boolean }) {
    const form = useForm({ title: theme.title, custom_css: theme.custom_css });

    return (
        <Panel
            title="Theme"
            description="Give Rackhand your lab's name and look. CSS here loads after the built-in styles, so it can change any colour token, font or image."
        >
            <form
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.put('/settings/theme', { preserveScroll: true });
                }}
            >
                <Field label="Title" hint="Shown in the sidebar and the browser tab." error={form.errors.title}>
                    <Input
                        value={form.data.title}
                        maxLength={60}
                        onChange={(e) => form.setData('title', e.target.value)}
                    />
                </Field>
                <Field
                    label="Custom CSS"
                    hint={
                        themeFile
                            ? 'A theme file from the server loads first; this goes on top of it.'
                            : 'For example :root { --primary: #ee1515; } or a @font-face for your fonts.'
                    }
                    error={form.errors.custom_css}
                >
                    <Textarea
                        value={form.data.custom_css}
                        rows={8}
                        spellCheck={false}
                        className="font-mono text-xs"
                        onChange={(e) => form.setData('custom_css', e.target.value)}
                    />
                </Field>
                <Button type="submit" disabled={form.processing}>
                    Save theme
                </Button>
            </form>
        </Panel>
    );
}

function LoginForm() {
    const form = useForm({ name: '', email: '', password: '' });

    return (
        <form
            className="mt-4 grid items-start gap-3 border-t pt-4 sm:grid-cols-[1fr_1fr_1fr_auto]"
            onSubmit={(event) => {
                event.preventDefault();
                form.post('/settings/logins', { preserveScroll: true, onSuccess: () => form.reset() });
            }}
        >
            <Field label="Name" error={form.errors.name}>
                <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} />
            </Field>
            <Field label="Email" error={form.errors.email}>
                <Input type="email" value={form.data.email} onChange={(e) => form.setData('email', e.target.value)} />
            </Field>
            <Field label="Password" error={form.errors.password}>
                <Input
                    type="password"
                    autoComplete="new-password"
                    value={form.data.password}
                    onChange={(e) => form.setData('password', e.target.value)}
                />
            </Field>
            <Button type="submit" disabled={form.processing} className="sm:field-offset">
                Add
            </Button>
        </form>
    );
}

function PasswordPanel({ sso, confirmed }: { sso: Props['sso']; confirmed: boolean }) {
    const form = useForm({ current_password: '', password: '', password_confirmation: '' });
    const askCurrent = !confirmed;

    return (
        <Panel
            title="Password"
            description="Keep one even with single sign-on: it's how you get in when the lab's sign-in is down. Changing it signs you out on your other devices."
        >
            <form
                className="grid items-start gap-3 sm:grid-cols-[1fr_1fr_1fr_auto]"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.put('/settings/password', { preserveScroll: true, onSuccess: () => form.reset() });
                }}
            >
                {askCurrent && (
                    <Field label="Current password" error={form.errors.current_password}>
                        <Input
                            type="password"
                            autoComplete="current-password"
                            value={form.data.current_password}
                            onChange={(e) => form.setData('current_password', e.target.value)}
                        />
                    </Field>
                )}
                <Field label="New password" error={form.errors.password}>
                    <Input
                        type="password"
                        autoComplete="new-password"
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                    />
                </Field>
                <Field label="Confirm new password" error={form.errors.password_confirmation}>
                    <Input
                        type="password"
                        autoComplete="new-password"
                        value={form.data.password_confirmation}
                        onChange={(e) => form.setData('password_confirmation', e.target.value)}
                    />
                </Field>
                <Button type="submit" disabled={form.processing} className="sm:field-offset">
                    Change
                </Button>
            </form>
            {askCurrent && sso?.linked && (
                <p className="mt-3 text-sm text-muted-foreground">
                    Only sign in with {sso.name}?{' '}
                    <a href="/settings/sso/confirm" className="text-primary hover:underline">
                        Confirm with {sso.name}
                    </a>{' '}
                    and you can set a password without the old one.
                </p>
            )}
            {confirmed && sso && (
                <p className="mt-3 text-sm text-muted-foreground">
                    You signed in with {sso.name} a few minutes ago, so you don't need your current password.
                </p>
            )}
        </Panel>
    );
}
