import { Link, router, usePage } from '@inertiajs/react';
import { Send } from 'lucide-react';
import { useEffect, useState } from 'react';

import { Badge, Button, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { ago } from '@/lib/format';

interface Device {
    id: number;
    name: string;
    endpoint_hash: string;
    last_sent_at: string | null;
    last_error: string | null;
}

interface Problem {
    key: string;
    module: string;
    level: 'critical' | 'warning';
    title: string;
    detail: string | null;
    href: string | null;
    started_at: string;
}

interface Props {
    devices: Device[];
    open: Problem[];
    public_key: string;
    settings: { warnings: boolean; services: boolean; cleared: boolean };
}

// What this browser can do about notifications.
type Support = 'checking' | 'ready' | 'needs-home-screen' | 'unsupported' | 'blocked';

function isAppleMobile() {
    return (
        /iPhone|iPad|iPod/.test(navigator.userAgent) ||
        (navigator.userAgent.includes('Macintosh') && navigator.maxTouchPoints > 1)
    );
}

function isStandalone() {
    return (
        window.matchMedia('(display-mode: standalone)').matches ||
        (navigator as { standalone?: boolean }).standalone === true
    );
}

function supportOf(): Support {
    const capable = 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;
    if (!capable) return isAppleMobile() && !isStandalone() ? 'needs-home-screen' : 'unsupported';
    if (Notification.permission === 'denied') return 'blocked';

    return 'ready';
}

function deviceName() {
    const ua = navigator.userAgent;
    const platform = /iPhone/.test(ua)
        ? 'iPhone'
        : /iPad/.test(ua) || (ua.includes('Macintosh') && navigator.maxTouchPoints > 1)
          ? 'iPad'
          : /Android/.test(ua)
            ? 'Android'
            : /Macintosh/.test(ua)
              ? 'Mac'
              : /Windows/.test(ua)
                ? 'Windows'
                : 'Computer';
    const browser = /Edg\//.test(ua)
        ? 'Edge'
        : /Firefox\//.test(ua)
          ? 'Firefox'
          : /Chrome\//.test(ua)
            ? 'Chrome'
            : 'Safari';

    return isStandalone() ? `${platform} (installed app)` : `${platform}, ${browser}`;
}

function keyBytes(base64url: string) {
    const padded = (base64url + '='.repeat((4 - (base64url.length % 4)) % 4)).replace(/-/g, '+').replace(/_/g, '/');

    return Uint8Array.from(atob(padded), (c) => c.charCodeAt(0));
}

async function hashOf(endpoint: string) {
    const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(endpoint));

    return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('');
}

async function currentSubscription() {
    const registration = await navigator.serviceWorker.getRegistration('/');

    return registration ? registration.pushManager.getSubscription() : null;
}

function sendSubscription(subscription: PushSubscription, onFinish?: () => void) {
    router.post(
        '/notifications/devices',
        { ...(subscription.toJSON() as Record<string, unknown>), name: deviceName() },
        { preserveScroll: true, onFinish },
    );
}

export default function Index({ devices, open, public_key, settings }: Props) {
    const errors = usePage().props.errors as Record<string, string>;
    const [support, setSupport] = useState<Support>('checking');
    const [thisDevice, setThisDevice] = useState<string | null>(null);
    const [working, setWorking] = useState(false);
    const [problem, setProblem] = useState<string | null>(null);

    useEffect(() => {
        const found = supportOf();
        setSupport(found);
        if (found !== 'ready') return;
        currentSubscription()
            .then(async (subscription) => {
                if (!subscription) return;
                const hash = await hashOf(subscription.endpoint);
                setThisDevice(hash);
                // The browser still has a subscription Rackhand lost, such as after a restore: send it again.
                if (Notification.permission === 'granted' && !devices.some((device) => device.endpoint_hash === hash)) {
                    sendSubscription(subscription);
                }
            })
            .catch(() => {});
    }, [devices]);

    const onHere = thisDevice !== null && devices.some((device) => device.endpoint_hash === thisDevice);

    async function turnOn() {
        setProblem(null);
        setWorking(true);
        try {
            const permission = await Notification.requestPermission();
            if (permission !== 'granted') {
                setSupport(permission === 'denied' ? 'blocked' : 'ready');
                setWorking(false);
                return;
            }
            await navigator.serviceWorker.register('/sw.js', { scope: '/' });
            const registration = await navigator.serviceWorker.ready;
            const subscription =
                (await registration.pushManager.getSubscription()) ??
                (await registration.pushManager.subscribe({
                    userVisibleOnly: true,
                    applicationServerKey: keyBytes(public_key),
                }));
            setThisDevice(await hashOf(subscription.endpoint));
            sendSubscription(subscription, () => setWorking(false));
        } catch (error) {
            setProblem(error instanceof Error ? error.message : 'This browser refused to turn notifications on.');
            setWorking(false);
        }
    }

    async function remove(device: Device) {
        const subscription = await currentSubscription().catch(() => null);
        if (subscription && (await hashOf(subscription.endpoint)) === device.endpoint_hash) {
            await subscription.unsubscribe().catch(() => false);
            setThisDevice(null);
        }
        router.delete(`/notifications/devices/${device.id}`, { preserveScroll: true });
    }

    const sends = [
        'critical problems',
        settings.warnings && 'warnings',
        settings.services && 'services going down',
    ].filter(Boolean);

    return (
        <AppLayout title="Notifications">
            <PageHeader
                title="Notifications"
                description={`Sends ${sends.join(', ')}${settings.cleared ? ', and again when each clears' : ''}. Change what's sent under Modules.`}
            />

            <div className="space-y-6">
                <Panel
                    title="This device"
                    actions={
                        onHere ? (
                            <Badge variant="success">on</Badge>
                        ) : support === 'ready' ? (
                            <Button size="sm" onClick={turnOn} disabled={working}>
                                Turn on notifications
                            </Button>
                        ) : null
                    }
                >
                    {support === 'checking' && <p className="text-sm text-muted-foreground">Checking this browser…</p>}
                    {support === 'ready' && !onHere && (
                        <p className="text-sm text-muted-foreground">
                            Your browser will ask to allow notifications. On an iPhone or iPad, open Rackhand from its
                            Home Screen icon first.
                        </p>
                    )}
                    {support === 'ready' && onHere && (
                        <p className="text-sm text-muted-foreground">
                            This device gets a push when something in the lab needs a look. On an iPhone, change how
                            they show (sound, lock screen, Focus) in Settings, Notifications.
                        </p>
                    )}
                    {support === 'needs-home-screen' && (
                        <ol className="list-decimal space-y-1 pl-5 text-sm text-muted-foreground">
                            <li>Tap the Share button in Safari, then Add to Home Screen.</li>
                            <li>Open Rackhand from the new icon on your Home Screen.</li>
                            <li>Come back to Notifications and tap Turn on notifications.</li>
                        </ol>
                    )}
                    {support === 'unsupported' && (
                        <p className="text-sm text-muted-foreground">
                            This browser can't get notifications from websites.
                        </p>
                    )}
                    {support === 'blocked' && (
                        <p className="text-sm text-muted-foreground">
                            Notifications are blocked for Rackhand in this browser. Allow them in the browser's site
                            settings (on an iPhone: Settings, Notifications, then Rackhand), then come back here.
                        </p>
                    )}
                    {(problem || errors.endpoint) && (
                        <p className="mt-2 text-sm text-destructive">{problem ?? errors.endpoint}</p>
                    )}
                </Panel>

                <Panel
                    title="Your devices"
                    description="Every phone, tablet, and browser you turned notifications on in."
                    actions={
                        devices.length > 0 ? (
                            <Button
                                size="sm"
                                variant="outline"
                                onClick={() => router.post('/notifications/tests', {}, { preserveScroll: true })}
                            >
                                <Send className="size-4" />
                                Send a test
                            </Button>
                        ) : null
                    }
                >
                    {devices.length === 0 ? (
                        <p className="text-sm text-muted-foreground">None yet.</p>
                    ) : (
                        <ul className="divide-y">
                            {devices.map((device) => (
                                <li
                                    key={device.id}
                                    className="flex flex-wrap items-center justify-between gap-3 py-2.5 first:pt-0 last:pb-0"
                                >
                                    <div className="min-w-0">
                                        <p className="text-sm font-medium text-foreground">
                                            {device.name}
                                            {device.endpoint_hash === thisDevice && (
                                                <span className="ml-2 text-xs font-normal text-muted-foreground">
                                                    this device
                                                </span>
                                            )}
                                        </p>
                                        <p className="text-xs text-muted-foreground">
                                            Last notified {device.last_sent_at ? ago(device.last_sent_at) : 'not yet'}
                                            {device.last_error && (
                                                <span className="text-destructive"> · {device.last_error}</span>
                                            )}
                                        </p>
                                    </div>
                                    <Button size="sm" variant="ghost" onClick={() => remove(device)}>
                                        Remove
                                    </Button>
                                </li>
                            ))}
                        </ul>
                    )}
                    {errors.test && <p className="mt-2 text-sm text-destructive">{errors.test}</p>}
                </Panel>

                <Panel
                    title="Sent and not cleared yet"
                    description="Each is sent once when it starts, and once when it clears."
                >
                    {open.length === 0 ? (
                        <p className="text-sm text-muted-foreground">Nothing open. The lab looks fine.</p>
                    ) : (
                        <ul className="divide-y">
                            {open.map((p) => (
                                <li
                                    key={p.key}
                                    className="flex flex-wrap items-center justify-between gap-3 py-2.5 first:pt-0 last:pb-0"
                                >
                                    <div className="min-w-0">
                                        <p className="text-sm font-medium text-foreground">
                                            {p.href ? (
                                                <Link href={p.href} className="hover:underline">
                                                    {p.title}
                                                </Link>
                                            ) : (
                                                p.title
                                            )}
                                        </p>
                                        {p.detail && <p className="text-xs text-muted-foreground">{p.detail}</p>}
                                    </div>
                                    <div className="flex items-center gap-2 text-xs text-muted-foreground">
                                        <Badge variant={p.level === 'critical' ? 'destructive' : 'warning'}>
                                            {p.level}
                                        </Badge>
                                        {ago(p.started_at)}
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}
                </Panel>
            </div>
        </AppLayout>
    );
}
