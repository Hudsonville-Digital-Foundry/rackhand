import { Link } from '@inertiajs/react';
import { Box, Monitor, Play, Power, RotateCcw, Square } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import { Badge, Button, Cell, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { useSend } from '@/lib/send';
import { cn } from '@/lib/utils';
import type { Device } from '@/types';

interface Node {
    name: string;
    status: string;
    cpu: number;
    cores: number;
    memory: number;
    max_memory: number;
    uptime: number;
    device_id: number | null;
}

interface Guest {
    vmid: number;
    name: string;
    type: 'qemu' | 'lxc';
    node: string;
    status: string;
    cpu: number;
    cores: number;
    memory: number;
    max_memory: number;
    uptime: number;
    template: boolean;
    tags: string;
}

type Action = 'start' | 'shutdown' | 'reboot' | 'stop';

const actionLabels: Record<Action, { label: string; icon: ReactNode; confirm?: string }> = {
    start: { label: 'Start', icon: <Play /> },
    shutdown: {
        label: 'Shut down',
        icon: <Power />,
        confirm: 'Ask {name} to shut down?',
    },
    reboot: { label: 'Reboot', icon: <RotateCcw />, confirm: 'Reboot {name}?' },
    stop: {
        label: 'Stop',
        icon: <Square />,
        confirm: 'Stop {name} right away, like pulling the plug?',
    },
};

function bytes(n: number): string {
    if (n <= 0) return '0 GB';
    const gb = n / 1024 ** 3;

    return gb >= 100 ? `${Math.round(gb)} GB` : `${gb.toFixed(1)} GB`;
}

function uptime(seconds: number): string {
    if (seconds <= 0) return '';
    const days = Math.floor(seconds / 86400);
    if (days > 0) return `${days} d`;
    const hours = Math.floor(seconds / 3600);
    if (hours > 0) return `${hours} h`;

    return `${Math.max(1, Math.floor(seconds / 60))} min`;
}

function Meter({ label, value, detail }: { label: string; value: number; detail: string }) {
    const percent = Math.round(Math.min(1, Math.max(0, value)) * 100);

    return (
        <div>
            <div className="flex justify-between text-xs text-muted-foreground">
                <span>{label}</span>
                <span>{detail}</span>
            </div>
            <div
                className="mt-1 h-1.5 overflow-hidden rounded-full bg-muted"
                role="meter"
                aria-label={label}
                aria-valuenow={percent}
                aria-valuemin={0}
                aria-valuemax={100}
            >
                <div
                    className={cn(
                        'h-full rounded-full',
                        percent >= 90 ? 'bg-destructive' : percent >= 75 ? 'bg-warning' : 'bg-primary',
                    )}
                    style={{ width: `${percent}%` }}
                />
            </div>
        </div>
    );
}

export default function Index({
    cluster,
    problem,
    devices,
}: {
    cluster: { nodes: Node[]; guests: Guest[] };
    problem: string;
    devices: Device[];
    actions: Action[];
}) {
    const { errors, processing, send } = useSend();
    const [busy, setBusy] = useState<number | null>(null);
    const [node, setNode] = useState<string>('');
    const deviceName = (id: number | null) => devices.find((d) => d.id === id)?.name;
    const guests = node ? cluster.guests.filter((g) => g.node === node) : cluster.guests;
    const running = cluster.guests.filter((g) => g.status === 'running').length;
    const error = errors.proxmox ?? errors.vmid ?? errors.action;

    const power = (guest: Guest, action: Action) => {
        const confirm = actionLabels[action].confirm;
        if (confirm && !window.confirm(confirm.replace('{name}', guest.name))) return;
        setBusy(guest.vmid);
        send('post', '/proxmox/power', { vmid: guest.vmid, action }, () => setBusy(null));
    };

    return (
        <AppLayout title="Proxmox" wide>
            <PageHeader
                title="Proxmox"
                description={
                    problem
                        ? 'Rackhand reads your cluster through the Proxmox API.'
                        : `${cluster.nodes.length} ${cluster.nodes.length === 1 ? 'node' : 'nodes'} · ${running} of ${cluster.guests.length} guests running`
                }
            />

            {(problem || error) && (
                <div
                    role="alert"
                    className="mb-6 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
                >
                    {problem
                        ? `Rackhand can't read Proxmox: ${problem}. Check the address and token under Modules.`
                        : error}
                </div>
            )}

            {cluster.nodes.length > 0 && (
                <div className="mb-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                    {cluster.nodes.map((n) => (
                        <div
                            key={n.name}
                            data-slot="node"
                            data-status={n.status}
                            className="rounded-lg border bg-card p-4"
                        >
                            <div className="flex items-center justify-between gap-2">
                                <button
                                    type="button"
                                    className={cn('font-medium hover:underline', node === n.name && 'text-primary')}
                                    onClick={() => setNode(node === n.name ? '' : n.name)}
                                    aria-pressed={node === n.name}
                                    title="Show only this node's guests"
                                >
                                    {n.name}
                                </button>
                                <Badge variant={n.status === 'online' ? 'success' : 'destructive'}>{n.status}</Badge>
                            </div>
                            <p className="mt-0.5 text-xs text-muted-foreground">
                                {n.device_id ? (
                                    <Link href="/devices" className="hover:underline">
                                        {deviceName(n.device_id)} in the rack plan
                                    </Link>
                                ) : (
                                    'Not in the rack plan. Name a device ' + n.name + ' to link it.'
                                )}
                                {n.uptime > 0 && ` · up ${uptime(n.uptime)}`}
                            </p>
                            {n.status === 'online' && (
                                <div className="mt-3 space-y-2">
                                    <Meter
                                        label="CPU"
                                        value={n.cpu}
                                        detail={`${Math.round(n.cpu * 100)}% of ${n.cores} cores`}
                                    />
                                    <Meter
                                        label="Memory"
                                        value={n.max_memory ? n.memory / n.max_memory : 0}
                                        detail={`${bytes(n.memory)} of ${bytes(n.max_memory)}`}
                                    />
                                </div>
                            )}
                        </div>
                    ))}
                </div>
            )}

            {!problem && (
                <Panel
                    title={node ? `Guests on ${node}` : 'Guests'}
                    description="VMs and containers. Shut down asks the guest to stop; Stop cuts it off."
                    actions={
                        node ? (
                            <Button variant="ghost" size="sm" onClick={() => setNode('')}>
                                Show all
                            </Button>
                        ) : undefined
                    }
                >
                    <Table
                        headers={['ID', 'Name', 'Node', 'State', 'Memory', '']}
                        hideOnPhones={[1, 3, 5]}
                        empty="No VMs or containers."
                    >
                        {guests.map((g) => (
                            <tr key={g.vmid} data-slot="guest" data-status={g.status}>
                                <Cell className="font-mono text-xs text-muted-foreground">{g.vmid}</Cell>
                                <Cell>
                                    <span className="inline-flex items-center gap-2 font-medium">
                                        {g.type === 'lxc' ? (
                                            <Box className="size-4 text-muted-foreground" aria-label="Container" />
                                        ) : (
                                            <Monitor className="size-4 text-muted-foreground" aria-label="VM" />
                                        )}
                                        {g.name}
                                    </span>
                                    {g.tags && (
                                        <span className="ml-2 text-xs text-muted-foreground">
                                            {g.tags.split(/[;,]/).join(', ')}
                                        </span>
                                    )}
                                </Cell>
                                <Cell className="text-sm text-muted-foreground">{g.node}</Cell>
                                <Cell>
                                    {g.template ? (
                                        <Badge variant="secondary">template</Badge>
                                    ) : (
                                        <Badge
                                            variant={
                                                g.status === 'running'
                                                    ? 'success'
                                                    : g.status === 'stopped'
                                                      ? 'secondary'
                                                      : 'warning'
                                            }
                                        >
                                            {g.status}
                                        </Badge>
                                    )}
                                    {g.status === 'running' && g.uptime > 0 && (
                                        <span className="ml-2 text-xs text-muted-foreground">{uptime(g.uptime)}</span>
                                    )}
                                </Cell>
                                <Cell className="text-sm whitespace-nowrap text-muted-foreground">
                                    {g.status === 'running'
                                        ? `${bytes(g.memory)} of ${bytes(g.max_memory)}`
                                        : bytes(g.max_memory)}
                                </Cell>
                                <Cell className="text-right whitespace-nowrap">
                                    {!g.template &&
                                        (g.status === 'running'
                                            ? (['shutdown', 'reboot', 'stop'] as Action[])
                                            : (['start'] as Action[])
                                        ).map((action) => (
                                            <Button
                                                key={action}
                                                variant="ghost"
                                                size="sm"
                                                disabled={processing && busy === g.vmid}
                                                onClick={() => power(g, action)}
                                                title={`${actionLabels[action].label} ${g.name}`}
                                            >
                                                {actionLabels[action].icon}
                                                <span className="max-md:sr-only">{actionLabels[action].label}</span>
                                            </Button>
                                        ))}
                                </Cell>
                            </tr>
                        ))}
                    </Table>
                </Panel>
            )}
        </AppLayout>
    );
}
