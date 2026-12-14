import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    Activity,
    Archive,
    Bell,
    Blocks,
    Cable,
    Container,
    Smartphone,
    HardDrive,
    History,
    House,
    LayoutGrid,
    LogOut,
    Menu,
    Network,
    Server,
    Settings,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';

import AppearanceToggle from '@/components/AppearanceToggle';
import Logo from '@/components/Logo';
import { Dialog, Select } from '@/components/ui';
import { live, useLab, type Change } from '@/lib/live';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types';

/** `phone` puts a page in the phone tab bar; everything else is under More. */
type Item = { href: string; label: string; icon: LucideIcon; phone?: boolean };

const navigation: Item[] = [
    { href: '/', label: 'Home', icon: House, phone: true },
    { href: '/racks', label: 'Racks', icon: Server, phone: true },
    { href: '/devices', label: 'Devices', icon: LayoutGrid, phone: true },
    { href: '/cables', label: 'Cables', icon: Cable },
    { href: '/services', label: 'Services', icon: Activity, phone: true },
];

const admin: Item[] = [
    { href: '/modules', label: 'Modules', icon: Blocks },
    { href: '/audit', label: 'Audit log', icon: History },
    { href: '/settings', label: 'Settings', icon: Settings },
];

/** Icons a module can name for its navigation. */
const moduleIcons: Record<string, LucideIcon> = {
    activity: Activity,
    archive: Archive,
    bell: Bell,
    container: Container,
    smartphone: Smartphone,
    'hard-drive': HardDrive,
    network: Network,
    server: Server,
    cable: Cable,
    blocks: Blocks,
};

export default function AppLayout({
    title,
    children,
    wide = false,
}: {
    title: string;
    children: ReactNode;
    /** Pages that draw racks get the full width of the screen. */
    wide?: boolean;
}) {
    const page = usePage<SharedProps>();
    const path = page.url.split('?')[0];
    const { status, name, auth, module_navigation = [] } = page.props;
    const [shown, setShown] = useState(status);
    useLab(Boolean(auth.user));
    const note = useChangeNote(auth.user?.id);

    useEffect(() => {
        setShown(status);
        if (!status) return;
        const timer = setTimeout(() => setShown(null), 5000);

        return () => clearTimeout(timer);
    }, [status, page.url]);

    const isActive = (href: string) => {
        if (href === '/') return path === '/';
        return path === href || path.startsWith(`${href}/`);
    };
    const modules: Item[] = module_navigation.map((item) => ({
        href: item.href,
        label: item.label,
        icon: moduleIcons[item.icon] ?? Blocks,
    }));

    return (
        <div className="min-h-screen bg-background text-foreground lg:grid lg:grid-cols-[15rem_1fr]">
            <Head title={title} />
            <aside className="sticky top-0 hidden h-screen flex-col border-r bg-card lg:flex" data-slot="sidebar">
                <Link href="/" className="flex items-center gap-2 px-5 py-4 font-heading font-semibold">
                    <Logo />
                    <span className="truncate">{name}</span>
                </Link>
                <div className="px-3 pb-3">
                    <SiteSwitcher />
                </div>
                <nav className="flex-1 space-y-4 overflow-y-auto px-3" aria-label="Main">
                    <NavGroup items={navigation} isActive={isActive} />
                    {modules.length > 0 && <NavGroup label="Modules" items={modules} isActive={isActive} />}
                    <NavGroup label="Admin" items={admin} isActive={isActive} />
                </nav>
                <div className="space-y-2 border-t px-3 py-3">
                    <p className="truncate px-2 text-sm text-muted-foreground">{auth.user?.name}</p>
                    <div className="flex items-center justify-between gap-1">
                        <AppearanceToggle />
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="inline-flex items-center gap-1.5 rounded-md px-2 py-1.5 text-sm text-muted-foreground hover:bg-accent hover:text-foreground"
                        >
                            <LogOut className="size-4" />
                            Sign out
                        </button>
                    </div>
                </div>
            </aside>

            <div className="min-w-0">
                <header className="flex items-center gap-3 border-b bg-card px-4 py-3 lg:hidden">
                    <Link href="/" className="flex items-center gap-2 font-heading font-semibold">
                        <Logo />
                        <span className="truncate">{name}</span>
                    </Link>
                    <div className="ml-auto max-w-[45%]">
                        <SiteSwitcher />
                    </div>
                    <div className="flex items-center gap-1 max-sm:hidden">
                        <AppearanceToggle />
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="inline-flex items-center rounded-md p-2 text-muted-foreground hover:bg-accent hover:text-foreground"
                            aria-label="Sign out"
                        >
                            <LogOut className="size-4" />
                        </button>
                    </div>
                </header>
                <nav
                    className="flex gap-1 overflow-x-auto border-b bg-card px-4 max-sm:hidden lg:hidden"
                    aria-label="Main"
                >
                    {[...navigation, ...modules, ...admin].map((item) => (
                        <Link
                            key={item.href}
                            href={item.href}
                            className={cn(
                                '-mb-px border-b-2 px-3 py-2 text-sm whitespace-nowrap',
                                isActive(item.href)
                                    ? 'border-primary font-medium text-foreground'
                                    : 'border-transparent text-muted-foreground hover:text-foreground',
                            )}
                        >
                            {item.label}
                        </Link>
                    ))}
                </nav>
                <main
                    key={path}
                    className={cn(
                        'mx-auto animate-page-in px-4 pt-6 pb-28 sm:px-6 sm:py-8',
                        wide ? 'max-w-[110rem]' : 'max-w-5xl',
                    )}
                >
                    {children}
                </main>
            </div>

            <TabBar
                items={navigation.filter((item) => item.phone)}
                more={[
                    { label: 'Lab', items: navigation.filter((item) => !item.phone) },
                    { label: 'Modules', items: modules },
                    { label: 'Admin', items: admin },
                ]}
                isActive={isActive}
                userName={auth.user?.name}
            />
            {(shown || note) && (
                <div
                    role="status"
                    className="fixed inset-x-4 bottom-[calc(5rem+env(safe-area-inset-bottom))] z-40 mx-auto max-w-md animate-slide-up rounded-xl border bg-card px-4 py-3 text-sm shadow-lg sm:bottom-4"
                >
                    {shown ?? note}
                </div>
            )}
        </div>
    );
}

function NavGroup({ label, items, isActive }: { label?: string; items: Item[]; isActive: (href: string) => boolean }) {
    return (
        <div>
            {label && (
                <p className="px-2 pb-1 text-xs font-medium tracking-wide text-muted-foreground uppercase">{label}</p>
            )}
            <ul className="space-y-0.5">
                {items.map((item) => {
                    const Icon = item.icon;
                    const active = isActive(item.href);

                    return (
                        <li key={item.href}>
                            <Link
                                href={item.href}
                                aria-current={active ? 'page' : undefined}
                                className={cn(
                                    'flex items-center gap-2.5 rounded-md px-2 py-1.5 text-sm transition-colors',
                                    active
                                        ? 'bg-accent font-medium text-foreground'
                                        : 'text-muted-foreground hover:bg-accent hover:text-foreground',
                                )}
                            >
                                <Icon className={cn('size-4', active && 'text-primary')} />
                                {item.label}
                            </Link>
                        </li>
                    );
                })}
            </ul>
        </div>
    );
}

/**
 * The main pages within thumb's reach on a phone, and More for the rest: the other lab pages,
 * every module that's on, admin, appearance and signing out.
 */
function TabBar({
    items,
    more,
    isActive,
    userName,
}: {
    items: Item[];
    more: { label: string; items: Item[] }[];
    isActive: (href: string) => boolean;
    userName?: string;
}) {
    const [open, setOpen] = useState(false);
    const url = usePage().url;
    const groups = more.filter((group) => group.items.length > 0);
    const moreActive = groups.some((group) => group.items.some((item) => isActive(item.href)));

    useEffect(() => setOpen(false), [url]);

    const tab = (label: string, Icon: LucideIcon, active: boolean, inner: (body: ReactNode) => ReactNode) =>
        inner(
            <>
                <span
                    className={cn(
                        'flex h-7 w-12 items-center justify-center rounded-full transition-colors',
                        active && 'bg-primary/10',
                    )}
                >
                    <Icon className="size-5" strokeWidth={active ? 2.25 : 1.75} />
                </span>
                {label}
            </>,
        );
    const tabClass = (active: boolean) =>
        cn(
            'flex w-full flex-col items-center gap-1 pt-2.5 pb-2 text-[11px] transition-colors',
            active ? 'font-medium text-primary' : 'text-muted-foreground',
        );

    return (
        <>
            <nav
                aria-label="Main"
                data-slot="tab-bar"
                className="fixed inset-x-0 bottom-0 z-30 border-t bg-card/95 pb-[env(safe-area-inset-bottom)] backdrop-blur sm:hidden print:hidden"
            >
                <ul className="grid" style={{ gridTemplateColumns: `repeat(${items.length + 1}, minmax(0, 1fr))` }}>
                    {items.map((item) => {
                        const active = isActive(item.href);

                        return (
                            <li key={item.href}>
                                {tab(item.label, item.icon, active, (body) => (
                                    <Link
                                        href={item.href}
                                        aria-current={active ? 'page' : undefined}
                                        className={tabClass(active)}
                                    >
                                        {body}
                                    </Link>
                                ))}
                            </li>
                        );
                    })}
                    <li>
                        {tab('More', Menu, moreActive || open, (body) => (
                            <button
                                type="button"
                                aria-haspopup="dialog"
                                aria-expanded={open}
                                className={tabClass(moreActive || open)}
                                onClick={() => setOpen(true)}
                            >
                                {body}
                            </button>
                        ))}
                    </li>
                </ul>
            </nav>
            <Dialog open={open} onClose={() => setOpen(false)} title="More">
                <div className="space-y-5">
                    {groups.map((group) => (
                        <section key={group.label} aria-label={group.label}>
                            <h3 className="pb-2 text-xs font-medium tracking-wide text-muted-foreground uppercase">
                                {group.label}
                            </h3>
                            <ul className="grid grid-cols-2 gap-2">
                                {group.items.map((item) => {
                                    const Icon = item.icon;
                                    const active = isActive(item.href);

                                    return (
                                        <li key={item.href}>
                                            <Link
                                                href={item.href}
                                                aria-current={active ? 'page' : undefined}
                                                className={cn(
                                                    'flex items-center gap-2.5 rounded-lg border px-3 py-3 text-sm transition-colors',
                                                    active
                                                        ? 'border-primary/40 bg-primary/10 font-medium text-foreground'
                                                        : 'bg-card hover:bg-accent',
                                                )}
                                            >
                                                <Icon
                                                    className={cn(
                                                        'size-4 shrink-0',
                                                        active ? 'text-primary' : 'text-muted-foreground',
                                                    )}
                                                />
                                                <span className="truncate">{item.label}</span>
                                            </Link>
                                        </li>
                                    );
                                })}
                            </ul>
                        </section>
                    ))}
                    <section aria-label="You" className="flex flex-wrap items-center gap-3 border-t pt-4">
                        <AppearanceToggle />
                        {userName && (
                            <span className="min-w-0 flex-1 truncate text-sm text-muted-foreground">{userName}</span>
                        )}
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="inline-flex items-center gap-1.5 rounded-md px-2 py-1.5 text-sm text-muted-foreground hover:bg-accent hover:text-foreground"
                        >
                            <LogOut className="size-4" />
                            Sign out
                        </button>
                    </section>
                </div>
            </Dialog>
        </>
    );
}

/** Picks which site the rack, device and cable pages show, once there's more than one. */
function SiteSwitcher() {
    const { sites = [], current_site } = usePage<SharedProps>().props;
    if (sites.length < 2) return null;

    return (
        <label className="block min-w-0">
            <span className="sr-only">Site</span>
            <Select
                value={current_site}
                onChange={(event) =>
                    router.put('/current-site', { site_id: Number(event.target.value) }, { preserveScroll: true })
                }
                className="h-8 py-0 text-sm"
            >
                {sites.map((site) => (
                    <option key={site.id} value={site.id}>
                        {site.name}
                    </option>
                ))}
            </Select>
        </label>
    );
}

/** A short note when someone else, or Claude, changes the lab while this page is open. */
function useChangeNote(userId: number | undefined): string | null {
    const [note, setNote] = useState<string | null>(null);

    useEffect(() => {
        let timer: ReturnType<typeof setTimeout> | undefined;
        const stop = live.onChange((change: Change) => {
            if (change.by === userId || !change.note) return;
            setNote(`${change.by_name}: ${change.note}`);
            clearTimeout(timer);
            timer = setTimeout(() => setNote(null), 5000);
        });

        return () => {
            stop();
            clearTimeout(timer);
        };
    }, [userId]);

    return note;
}
