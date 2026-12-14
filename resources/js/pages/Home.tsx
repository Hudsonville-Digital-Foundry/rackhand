import { Link, router } from '@inertiajs/react';
import { RefreshCw, Search } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import ServiceIcon from '@/components/lab/ServiceIcon';
import StatusDot, { statusWord } from '@/components/lab/StatusDot';
import { Button, ButtonLink, Input, Kbd, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { ago } from '@/lib/format';
import { grouped } from '@/lib/services';
import { cn } from '@/lib/utils';
import type { Device, Fact, Notice, Service } from '@/types';

interface Summary {
    services: number;
    up: number;
    down: number;
    devices: number;
    planned: number;
    racks: number;
    sites: number;
}

export default function Home({
    services,
    devices,
    summary,
    checks_enabled,
    notices = [],
    facts = {},
}: {
    services: Service[];
    devices: Device[];
    summary: Summary;
    checks_enabled: boolean;
    notices?: Notice[];
    facts?: Record<string, Fact[]>;
}) {
    const [query, setQuery] = useState('');
    const [checking, setChecking] = useState(false);
    const search = useRef<HTMLInputElement>(null);
    const needle = query.trim().toLowerCase();
    const matches = needle
        ? services.filter((s) =>
              [s.name, s.group_name, s.description, s.url].some((v) => v?.toLowerCase().includes(needle)),
          )
        : services;
    const down = services.filter((s) => s.status === 'down');
    const deviceName = (id: number | null) => devices.find((d) => d.id === id)?.name;

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            const typing = (event.target as HTMLElement).closest('input, textarea, select');
            if (event.key === '/' && !typing) {
                event.preventDefault();
                search.current?.focus();
            }
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    }, []);

    return (
        <AppLayout title="Home" wide>
            <PageHeader
                title="Home"
                description={
                    summary.services === 0
                        ? 'Your lab at a glance, once you add services.'
                        : `${summary.up} of ${summary.services} services up · ${summary.devices} devices in ${summary.racks} ${summary.racks === 1 ? 'rack' : 'racks'}${summary.planned ? ` · ${summary.planned} planned` : ''}`
                }
                actions={
                    checks_enabled && summary.services > 0 ? (
                        <Button
                            variant="outline"
                            disabled={checking}
                            onClick={() =>
                                router.post(
                                    '/service-checks',
                                    {},
                                    {
                                        preserveScroll: true,
                                        onStart: () => setChecking(true),
                                        onFinish: () => setChecking(false),
                                    },
                                )
                            }
                        >
                            <RefreshCw className={cn(checking && 'animate-spin')} /> Check now
                        </Button>
                    ) : undefined
                }
            />

            {down.length > 0 && (
                <div
                    role="alert"
                    className="mb-6 flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm"
                >
                    <StatusDot status="down" />
                    <span className="font-medium text-destructive">
                        {down.length === 1 ? `${down[0].name} is down` : `${down.length} services are down`}
                    </span>
                    {down.length > 1 && (
                        <span className="text-muted-foreground">{down.map((s) => s.name).join(', ')}</span>
                    )}
                </div>
            )}

            {notices.length > 0 && <Notices notices={notices} />}

            {services.length === 0 ? (
                <div className="rounded-lg border border-dashed px-6 py-12 text-center">
                    <p className="font-medium">No services yet</p>
                    <p className="mx-auto mt-1 max-w-md text-sm text-muted-foreground">
                        Add the apps you open every day, or paste your Homepage services.yaml to bring them all over at
                        once.
                    </p>
                    <div className="mt-4 flex justify-center gap-2">
                        <ButtonLink href="/services">Add services</ButtonLink>
                        <ButtonLink href="/racks" variant="outline">
                            Plan a rack
                        </ButtonLink>
                    </div>
                </div>
            ) : (
                <>
                    <label className="relative mb-6 block max-w-md">
                        <span className="sr-only">Search services</span>
                        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            ref={search}
                            value={query}
                            onChange={(e) => setQuery(e.target.value)}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter' && matches[0]?.url)
                                    window.open(matches[0].url, '_blank', 'noreferrer');
                                if (e.key === 'Escape') setQuery('');
                            }}
                            placeholder="Search services"
                            className="pr-10 pl-9"
                        />
                        <Kbd className="absolute top-1/2 right-3 -translate-y-1/2 max-sm:hidden">/</Kbd>
                    </label>

                    <div className="space-y-8">
                        {grouped(matches).map(([group, list]) => (
                            <section key={group} aria-label={group}>
                                <h2 className="mb-3 font-heading text-sm font-semibold tracking-wide text-muted-foreground uppercase">
                                    {group}
                                </h2>
                                <ul className="grid grid-cols-2 gap-2 sm:gap-3 lg:grid-cols-3 2xl:grid-cols-4">
                                    {list.map((service) => (
                                        <li key={service.id}>
                                            <Tile
                                                service={service}
                                                device={deviceName(service.device_id)}
                                                facts={facts[service.id] ?? []}
                                            />
                                        </li>
                                    ))}
                                </ul>
                            </section>
                        ))}
                        {matches.length === 0 && (
                            <p className="text-sm text-muted-foreground">Nothing matches "{query}".</p>
                        )}
                    </div>
                </>
            )}

            {services.length > 0 && (
                <p className="mt-10 text-sm text-muted-foreground">
                    <Link href="/services" className="text-primary hover:underline">
                        Edit services
                    </Link>
                    {' · '}
                    <Link href="/racks" className="text-primary hover:underline">
                        Rack plan
                    </Link>
                </p>
            )}
        </AppLayout>
    );
}

const noticeStyles: Record<Notice['level'], string> = {
    critical: 'border-destructive/30 bg-destructive/10 text-destructive',
    warning: 'border-warning/30 bg-warning/10 text-warning',
    info: 'border-info/30 bg-info/10 text-info',
};

/** What the modules want you to know: an offline node, a firing alert. */
function Notices({ notices }: { notices: Notice[] }) {
    const [all, setAll] = useState(false);
    // Phones show three, so the services stay near the top; bigger screens show six.
    const shown = all ? notices : notices.slice(0, 6);

    return (
        <ul className="mb-6 space-y-2" aria-label="Needs attention">
            {shown.map((notice, i) => {
                const body = (
                    <>
                        <span className="font-medium">{notice.title}</span>
                        {notice.detail && <span className="text-muted-foreground"> {notice.detail}</span>}
                    </>
                );

                return (
                    <li
                        key={`${notice.module}-${i}`}
                        data-slot="notice"
                        data-level={notice.level}
                        className={cn(
                            'rounded-lg border px-4 py-2.5 text-sm',
                            noticeStyles[notice.level],
                            !all && i >= 3 && 'max-sm:hidden',
                        )}
                    >
                        {notice.href ? (
                            <Link href={notice.href} className="block hover:underline">
                                {body}
                            </Link>
                        ) : (
                            body
                        )}
                    </li>
                );
            })}
            {!all && notices.length > 3 && (
                <li className={cn(notices.length <= 6 && 'sm:hidden')}>
                    <button
                        type="button"
                        className="px-1 text-xs text-primary hover:underline"
                        onClick={() => setAll(true)}
                    >
                        Show all {notices.length}
                    </button>
                </li>
            )}
        </ul>
    );
}

const factDot: Record<Fact['level'], string> = {
    ok: 'bg-success',
    warning: 'bg-warning',
    critical: 'bg-destructive',
};

function Tile({ service, device, facts }: { service: Service; device?: string; facts: Fact[] }) {
    const body = (
        <>
            <ServiceIcon icon={service.icon} name={service.name} />
            <span className="w-full min-w-0 flex-1">
                <span className="flex items-center gap-2">
                    <span className="truncate font-medium">{service.name}</span>
                    {service.check_enabled && <StatusDot status={service.status} />}
                </span>
                <span className="block truncate text-xs text-muted-foreground">
                    {service.description ?? device ?? service.url?.replace(/^https?:\/\//, '')}
                </span>
                {facts.map((fact, i) => (
                    <span
                        key={`${fact.module}-${i}`}
                        data-slot="service-fact"
                        data-level={fact.level}
                        className="mt-0.5 flex items-center gap-1.5 text-xs text-muted-foreground"
                    >
                        <span aria-hidden className={cn('size-1.5 shrink-0 rounded-full', factDot[fact.level])} />
                        <span className="truncate">{fact.text}</span>
                    </span>
                ))}
            </span>
            {service.check_enabled && service.latency_ms !== null && service.status === 'up' && (
                <span
                    className="shrink-0 text-xs text-muted-foreground tabular-nums max-sm:hidden"
                    title={`Checked ${ago(service.checked_at)}`}
                >
                    {service.latency_ms} ms
                </span>
            )}
        </>
    );
    const className = cn(
        'flex h-full items-start gap-2 rounded-lg border bg-card p-3 shadow-xs transition-[border-color,box-shadow] max-sm:flex-col sm:items-center sm:gap-3 sm:px-4',
        service.status === 'down' && service.check_enabled && 'border-destructive/50',
    );

    if (!service.url)
        return (
            <div data-slot="service-tile" data-status={service.status} className={className}>
                {body}
            </div>
        );

    return (
        <a
            data-slot="service-tile"
            data-status={service.status}
            href={service.url}
            target="_blank"
            rel="noreferrer"
            className={cn(
                className,
                'hover:border-primary/60 hover:shadow-md focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
            )}
            title={
                service.check_enabled ? `${statusWord(service.status)}, checked ${ago(service.checked_at)}` : undefined
            }
        >
            {body}
        </a>
    );
}
