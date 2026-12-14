import { Link } from '@inertiajs/react';
import { RotateCcw, Zap } from 'lucide-react';
import { useState } from 'react';

import { Badge, Button, Cell, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { uptime } from '@/lib/format';
import { useSend } from '@/lib/send';
import { cn } from '@/lib/utils';

interface Port {
    idx: number;
    state: string;
    connector: string;
    speedMbps?: number;
    maxSpeedMbps: number;
    poe?: { enabled: boolean; state: string; standard: string } | null;
}

interface Device {
    id: string;
    name: string;
    model: string;
    ip: string;
    state: string;
    firmware: string;
    firmware_updatable: boolean;
    features: string[];
    uptime: number;
    cpu: number | null;
    memory: number | null;
    ports: Port[];
    clients: number;
    device_id: number | null;
    device_name: string;
}

interface CableCheck {
    cable_id: number;
    label: string;
    switch: string;
    port: number;
    state: 'up' | 'down' | 'missing' | 'unset';
    speed: number;
}

interface Network {
    site: string;
    devices: Device[];
    wired: number;
    wireless: number;
    cables: CableCheck[];
}

function speed(mbps?: number): string {
    if (!mbps) return '';
    return mbps >= 1000 ? `${mbps / 1000} G` : `${mbps} M`;
}

const checkWords: Record<CableCheck['state'], string> = {
    up: 'Linked',
    down: 'No link',
    missing: 'No such port',
    unset: 'No port on the cable',
};

function PortGrid({ device, onCycle }: { device: Device; onCycle: (port: Port) => void }) {
    return (
        <div className="mt-3 flex flex-wrap gap-1" aria-label={`${device.name} ports`}>
            {device.ports.map((port) => {
                const up = port.state === 'UP';
                const powered = port.poe?.enabled && port.poe.state === 'UP';

                return (
                    <button
                        key={port.idx}
                        type="button"
                        data-slot="port"
                        data-state={port.state}
                        disabled={!port.poe?.enabled}
                        onClick={() => onCycle(port)}
                        title={`Port ${port.idx}: ${up ? `up at ${speed(port.speedMbps)}bps` : 'down'}${port.poe?.enabled ? `, PoE ${port.poe.state.toLowerCase()}. Click to power-cycle.` : ''}`}
                        className={cn(
                            'relative flex size-7 items-center justify-center rounded border font-mono text-[10px] tabular-nums',
                            up ? 'border-success/40 bg-success/15 text-success' : 'bg-muted text-muted-foreground',
                            port.poe?.enabled && 'cursor-pointer hover:ring-2 hover:ring-ring/50',
                        )}
                    >
                        {port.idx}
                        {powered && <Zap className="absolute -top-1 -right-1 size-2.5 fill-warning text-warning" />}
                    </button>
                );
            })}
        </div>
    );
}

export default function Index({ network, problem }: { network: Network; problem: string }) {
    const { errors, processing, send } = useSend();
    const [busy, setBusy] = useState('');
    const error = errors.unifi ?? errors.device ?? errors.port;
    const online = network.devices.filter((d) => d.state === 'ONLINE').length;

    const restart = (device: Device) => {
        if (!window.confirm(`Restart ${device.name}? Everything connected through it drops off for a minute or two.`))
            return;
        setBusy(device.id);
        send('post', '/unifi/restarts', { device: device.id });
    };
    const cycle = (device: Device, port: Port) => {
        if (!window.confirm(`Power-cycle port ${port.idx} on ${device.name}? Whatever it powers restarts.`)) return;
        setBusy(device.id);
        send('post', '/unifi/power-cycles', { device: device.id, port: port.idx });
    };

    return (
        <AppLayout title="UniFi" wide>
            <PageHeader
                title="UniFi"
                description={
                    problem
                        ? 'Rackhand reads UniFi through its Integration API.'
                        : `${network.site} · ${online} of ${network.devices.length} devices online · ${network.wired} wired and ${network.wireless} wireless clients`
                }
            />

            {(problem || error) && (
                <div
                    role="alert"
                    className="mb-6 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
                >
                    {problem
                        ? `Rackhand can't read UniFi: ${problem.replace(/\.$/, '')}. Check the address and API key under Modules.`
                        : error}
                </div>
            )}

            {!problem && (
                <div className="space-y-6">
                    <div className="grid gap-4 lg:grid-cols-2">
                        {network.devices.map((device) => (
                            <div
                                key={device.id}
                                data-slot="network-device"
                                data-status={device.state}
                                className="rounded-lg border bg-card p-4"
                            >
                                <div className="flex flex-wrap items-start justify-between gap-2">
                                    <div className="min-w-0">
                                        <p className="font-medium">{device.name}</p>
                                        <p className="text-xs text-muted-foreground">
                                            {device.model} · {device.ip}
                                            {device.uptime > 0 && ` · up ${uptime(device.uptime)}`}
                                            {device.clients > 0 &&
                                                ` · ${device.clients} ${device.clients === 1 ? 'client' : 'clients'}`}
                                        </p>
                                        <p className="text-xs text-muted-foreground">
                                            {device.device_id ? (
                                                <Link href="/devices" className="hover:underline">
                                                    {device.device_name === device.name
                                                        ? 'In the rack plan'
                                                        : `In the rack plan as ${device.device_name}`}
                                                </Link>
                                            ) : (
                                                'Not in the rack plan'
                                            )}
                                            {device.cpu !== null && ` · CPU ${Math.round(device.cpu)}%`}
                                            {device.memory !== null && ` · memory ${Math.round(device.memory)}%`}
                                        </p>
                                    </div>
                                    <div className="flex items-center gap-1.5">
                                        {device.firmware_updatable && <Badge variant="info">update</Badge>}
                                        <Badge
                                            variant={
                                                device.state === 'ONLINE'
                                                    ? 'success'
                                                    : device.state === 'OFFLINE'
                                                      ? 'destructive'
                                                      : 'warning'
                                            }
                                        >
                                            {device.state.replace(/_/g, ' ').toLowerCase()}
                                        </Badge>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            disabled={device.state !== 'ONLINE' || (processing && busy === device.id)}
                                            onClick={() => restart(device)}
                                            title={`Restart ${device.name}`}
                                        >
                                            <RotateCcw />
                                            <span className="sr-only">Restart</span>
                                        </Button>
                                    </div>
                                </div>
                                {device.ports.length > 0 && (
                                    <PortGrid device={device} onCycle={(port) => cycle(device, port)} />
                                )}
                            </div>
                        ))}
                        {network.devices.length === 0 && (
                            <p className="text-sm text-muted-foreground">No adopted devices.</p>
                        )}
                    </div>

                    <Panel
                        title="Cables"
                        description="Cables in the rack plan that plug into a UniFi switch, checked against that port. A switch links to the rack plan by its name or address."
                    >
                        <Table
                            headers={['Cable', 'Switch port', 'UniFi sees']}
                            empty="No cables plug into a UniFi switch in the rack plan yet."
                        >
                            {network.cables.map((check, i) => (
                                <tr key={`${check.cable_id}-${i}`} data-slot="cable-check" data-state={check.state}>
                                    <Cell className="font-medium">{check.label}</Cell>
                                    <Cell className="text-sm text-muted-foreground">
                                        {check.switch}
                                        {check.port > 0 && ` port ${check.port}`}
                                    </Cell>
                                    <Cell>
                                        <Badge
                                            variant={
                                                check.state === 'up'
                                                    ? 'success'
                                                    : check.state === 'down'
                                                      ? 'destructive'
                                                      : 'warning'
                                            }
                                        >
                                            {checkWords[check.state]}
                                            {check.state === 'up' && check.speed > 0 && ` at ${speed(check.speed)}bps`}
                                        </Badge>
                                    </Cell>
                                </tr>
                            ))}
                        </Table>
                    </Panel>
                </div>
            )}
        </AppLayout>
    );
}
