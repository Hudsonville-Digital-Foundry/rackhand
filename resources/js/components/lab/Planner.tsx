import { Link, router, usePage } from '@inertiajs/react';
import { Cable as CableIcon, Pencil, Plus } from 'lucide-react';
import { useState, type DragEvent } from 'react';

import { Badge, Button, Panel } from '@/components/ui';
import { kindLabel, unitRange } from '@/lib/format';
import { cn } from '@/lib/utils';
import type { Cable, Device, Face, LabOptions, Rack, Service, SharedProps, Site } from '@/types';

import { CableDialog, DeviceDialog, devicePayload, RackDialog, type DevicePlacement } from './forms';
import RackElevation, { rackTotals } from './RackElevation';
import StatusDot from './StatusDot';

export type PlannerProps = {
    site: Site;
    racks: Rack[];
    rack_id: number;
    devices: Device[];
    cables: Cable[];
    services: Service[];
    options: LabOptions;
};

type View = Face | 'both';

/**
 * The rack planner: racks drawn side by side, what's at the site but off the rails, and the
 * device someone picked with its services and cables. Click an empty unit to add a device there,
 * drag a device to another unit or rack to move it.
 */
export default function Planner({
    site,
    racks,
    shown,
    devices,
    cables,
    services,
    options,
    initialView = 'front',
}: PlannerProps & { shown: Rack[]; initialView?: View }) {
    const { sites = [] } = usePage<SharedProps>().props;
    const [view, setView] = useState<View>(initialView);
    const [selectedId, setSelectedId] = useState<number | null>(null);
    const [deviceDialog, setDeviceDialog] = useState<{ device: Device | null; placement?: DevicePlacement } | null>(
        null,
    );
    const [rackDialog, setRackDialog] = useState<{ rack: Rack | null } | null>(null);
    const [cableDialog, setCableDialog] = useState<{ cable: Cable | null; from?: number } | null>(null);
    const [problem, setProblem] = useState<string | null>(null);
    const selected = devices.find((d) => d.id === selectedId) ?? null;
    const offRails = devices.filter(
        (d) => d.position === null && (d.rack_id === null || shown.some((r) => r.id === d.rack_id)),
    );

    const move = (deviceId: number, rack: Rack | null, top: number | null) => {
        const device = devices.find((d) => d.id === deviceId);
        if (!device) return;
        const position = top === null ? null : Math.max(1, top - device.height + 1);
        setProblem(null);
        router.put(`/devices/${device.id}`, devicePayload(device, { rack_id: rack?.id ?? null, position }), {
            preserveScroll: true,
            onError: (errors) => setProblem(Object.values(errors)[0] ?? 'That move didn’t work.'),
        });
    };

    const faces: Face[] = view === 'both' ? ['front', 'rear'] : [view];

    return (
        <div className="space-y-6">
            <div className="flex flex-wrap items-center gap-2">
                <div className="inline-flex rounded-md border bg-card p-0.5" role="group" aria-label="Which side">
                    {(['front', 'rear', 'both'] as View[]).map((v) => (
                        <button
                            key={v}
                            type="button"
                            aria-pressed={view === v}
                            onClick={() => setView(v)}
                            className={cn(
                                'rounded px-3 py-1 text-sm transition-colors',
                                view === v
                                    ? 'bg-primary text-primary-foreground'
                                    : 'text-muted-foreground hover:text-foreground',
                            )}
                        >
                            {{ front: 'Front', rear: 'Rear', both: 'Front and rear' }[v]}
                        </button>
                    ))}
                </div>
                <p className="text-sm text-muted-foreground max-md:hidden">
                    Click an empty unit to add a device there. Drag a device to move it.
                </p>
                <div className="ml-auto flex gap-2">
                    <Button variant="outline" size="sm" onClick={() => setDeviceDialog({ device: null })}>
                        <Plus /> Device
                    </Button>
                    <Button size="sm" onClick={() => setRackDialog({ rack: null })}>
                        <Plus /> Rack
                    </Button>
                </div>
            </div>

            {problem && (
                <p role="alert" className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
                    {problem}
                </p>
            )}

            <div className="grid gap-6 xl:grid-cols-[1fr_22rem]">
                <div className="min-w-0 space-y-6">
                    {shown.length === 0 ? (
                        <Panel>
                            <div className="py-8 text-center">
                                <p className="font-medium">No racks at {site.name} yet</p>
                                <p className="mt-1 text-sm text-muted-foreground">
                                    Add one with its height in units and its width, then fill it in.
                                </p>
                                <Button className="mt-4" onClick={() => setRackDialog({ rack: null })}>
                                    <Plus /> Add a rack
                                </Button>
                            </div>
                        </Panel>
                    ) : (
                        <div className="-mx-4 flex gap-8 overflow-x-auto px-4 pb-2">
                            {shown.map((rack) => {
                                const totals = rackTotals(rack, devices);

                                return (
                                    <section key={rack.id} className="shrink-0" aria-label={rack.name}>
                                        <header className="mb-2 flex items-start justify-between gap-3">
                                            <div>
                                                <h2 className="font-heading font-semibold">
                                                    <Link href={`/racks/${rack.id}`} className="hover:underline">
                                                        {rack.name}
                                                    </Link>
                                                </h2>
                                                <p className="text-xs text-muted-foreground">
                                                    {totals.freeFront} of {rack.units}U free · {totals.watts} W
                                                    {totals.plannedWatts > 0 && ` (+${totals.plannedWatts} W planned)`}
                                                </p>
                                            </div>
                                            <Button
                                                variant="ghost"
                                                size="icon"
                                                aria-label={`Edit ${rack.name}`}
                                                onClick={() => setRackDialog({ rack })}
                                            >
                                                <Pencil />
                                            </Button>
                                        </header>
                                        <div className="flex gap-4">
                                            {faces.map((face) => (
                                                <RackElevation
                                                    key={face}
                                                    rack={rack}
                                                    devices={devices}
                                                    services={services}
                                                    face={face}
                                                    selected={selectedId}
                                                    onSelect={(device) => setSelectedId(device.id)}
                                                    onAdd={(position, f) =>
                                                        setDeviceDialog({
                                                            device: null,
                                                            placement: { rack_id: rack.id, position, face: f },
                                                        })
                                                    }
                                                    onMove={(id, top) => move(id, rack, top)}
                                                />
                                            ))}
                                        </div>
                                    </section>
                                );
                            })}
                        </div>
                    )}

                    <OffRails
                        devices={offRails}
                        racks={racks}
                        selected={selectedId}
                        onSelect={(device) => setSelectedId(device.id)}
                        onDrop={(id) => move(id, null, null)}
                    />
                </div>

                <aside className="space-y-4 xl:sticky xl:top-6 xl:self-start">
                    {selected ? (
                        <DevicePanel
                            device={selected}
                            racks={racks}
                            devices={devices}
                            cables={cables}
                            services={services}
                            onEdit={() => setDeviceDialog({ device: selected })}
                            onCable={(cable) => setCableDialog({ cable, from: selected.id })}
                            onClose={() => setSelectedId(null)}
                        />
                    ) : (
                        <SiteSummary racks={shown} devices={devices} cables={cables} services={services} />
                    )}
                </aside>
            </div>

            <DeviceDialog
                open={deviceDialog !== null}
                device={deviceDialog?.device ?? null}
                placement={deviceDialog?.placement}
                siteId={site.id}
                racks={racks}
                options={options}
                onClose={() => setDeviceDialog(null)}
            />
            <RackDialog
                open={rackDialog !== null}
                rack={rackDialog?.rack ?? null}
                siteId={site.id}
                sites={sites}
                options={options}
                onClose={() => setRackDialog(null)}
            />
            <CableDialog
                open={cableDialog !== null}
                cable={cableDialog?.cable ?? null}
                from={cableDialog?.from}
                devices={devices}
                options={options}
                onClose={() => setCableDialog(null)}
            />
        </div>
    );
}

function OffRails({
    devices,
    racks,
    selected,
    onSelect,
    onDrop,
}: {
    devices: Device[];
    racks: Rack[];
    selected: number | null;
    onSelect: (device: Device) => void;
    onDrop: (deviceId: number) => void;
}) {
    const [over, setOver] = useState(false);
    const drop = (event: DragEvent) => {
        event.preventDefault();
        setOver(false);
        const id = Number(event.dataTransfer.getData('text/x-rackhand-device'));
        if (id) onDrop(id);
    };

    return (
        <Panel
            title="Off the rails"
            description="On a shelf, on the desk, or not placed yet. Drag a device here to take it out of its rack."
        >
            <div
                onDragOver={(event) => {
                    event.preventDefault();
                    setOver(true);
                }}
                onDragLeave={() => setOver(false)}
                onDrop={drop}
                className={cn(
                    'flex min-h-14 flex-wrap gap-2 rounded-md border border-dashed p-2 transition-colors',
                    over && 'border-primary bg-primary/5',
                )}
            >
                {devices.length === 0 && (
                    <p className="self-center px-2 text-sm text-muted-foreground">Everything is racked.</p>
                )}
                {devices.map((device) => {
                    const rack = racks.find((r) => r.id === device.rack_id);

                    return (
                        <button
                            key={device.id}
                            type="button"
                            draggable
                            onDragStart={(event) => {
                                event.dataTransfer.setData('text/x-rackhand-device', String(device.id));
                                event.dataTransfer.effectAllowed = 'move';
                            }}
                            onClick={() => onSelect(device)}
                            className={cn(
                                'flex cursor-grab items-center gap-2 rounded-md border bg-card px-3 py-1.5 text-left text-sm shadow-xs hover:border-primary active:cursor-grabbing',
                                device.planned && 'border-dashed',
                                selected === device.id && 'ring-2 ring-primary',
                            )}
                        >
                            <span className="font-medium">{device.name}</span>
                            <span className="text-xs text-muted-foreground">
                                {rack ? `in ${rack.name}` : kindLabel(device.kind)}
                            </span>
                        </button>
                    );
                })}
            </div>
        </Panel>
    );
}

function DevicePanel({
    device,
    racks,
    devices,
    cables,
    services,
    onEdit,
    onCable,
    onClose,
}: {
    device: Device;
    racks: Rack[];
    devices: Device[];
    cables: Cable[];
    services: Service[];
    onEdit: () => void;
    onCable: (cable: Cable | null) => void;
    onClose: () => void;
}) {
    const rack = racks.find((r) => r.id === device.rack_id);
    const runs = services.filter((s) => s.device_id === device.id);
    const links = cables.filter((c) => c.from_device_id === device.id || c.to_device_id === device.id);
    const name = (id: number) => devices.find((d) => d.id === id)?.name ?? 'Unknown';
    const used = links.length;

    return (
        <Panel
            title={device.name}
            description={[kindLabel(device.kind), device.make, device.model].filter(Boolean).join(' · ')}
            actions={
                <div className="flex gap-1">
                    <Button size="sm" variant="outline" onClick={onEdit}>
                        Edit
                    </Button>
                    <Button size="sm" variant="ghost" onClick={onClose}>
                        Close
                    </Button>
                </div>
            }
        >
            <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                <dt className="text-muted-foreground">Where</dt>
                <dd>
                    {rack ? `${rack.name}, ${unitRange(device.position, device.height)}` : 'Not in a rack'}
                    {rack && device.position !== null && (
                        <span className="block text-xs text-muted-foreground">
                            {device.full_depth ? 'Full depth' : `${device.face === 'front' ? 'Front' : 'Rear'} only`}
                        </span>
                    )}
                </dd>
                <dt className="text-muted-foreground">Power</dt>
                <dd>{device.power_watts === null ? 'Not set' : `${device.power_watts} W`}</dd>
                <dt className="text-muted-foreground">Ports</dt>
                <dd>{device.ports > 0 ? `${used} of ${device.ports} cabled` : used > 0 ? `${used} cabled` : 'None'}</dd>
                {device.address && (
                    <>
                        <dt className="text-muted-foreground">Address</dt>
                        <dd className="font-mono text-xs break-all">{device.address}</dd>
                    </>
                )}
                {device.planned && (
                    <>
                        <dt className="text-muted-foreground">State</dt>
                        <dd>
                            <Badge variant="outline">Planned</Badge>
                        </dd>
                    </>
                )}
            </dl>
            {device.notes && <p className="mt-3 text-sm whitespace-pre-line text-muted-foreground">{device.notes}</p>}

            <h3 className="mt-5 mb-2 text-sm font-semibold">Services on it</h3>
            {runs.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                    None yet. Place a service on it from{' '}
                    <Link href="/services" className="text-primary hover:underline">
                        Services
                    </Link>
                    .
                </p>
            ) : (
                <ul className="space-y-1.5">
                    {runs.map((service) => (
                        <li key={service.id} className="flex items-center gap-2 text-sm">
                            <StatusDot status={service.status} />
                            {service.url ? (
                                <a href={service.url} target="_blank" rel="noreferrer" className="hover:underline">
                                    {service.name}
                                </a>
                            ) : (
                                service.name
                            )}
                        </li>
                    ))}
                </ul>
            )}

            <div className="mt-5 mb-2 flex items-center justify-between">
                <h3 className="text-sm font-semibold">Cables</h3>
                <Button size="sm" variant="ghost" onClick={() => onCable(null)}>
                    <CableIcon /> Add
                </Button>
            </div>
            {links.length === 0 ? (
                <p className="text-sm text-muted-foreground">No cables yet.</p>
            ) : (
                <ul className="divide-y text-sm">
                    {links.map((cable) => {
                        const outgoing = cable.from_device_id === device.id;
                        const here = outgoing ? cable.from_port : cable.to_port;
                        const there = outgoing ? cable.to_port : cable.from_port;
                        const other = name(outgoing ? cable.to_device_id : cable.from_device_id);

                        return (
                            <li key={cable.id}>
                                <button
                                    type="button"
                                    onClick={() => onCable(cable)}
                                    className="flex w-full items-center gap-2 py-1.5 text-left hover:text-primary"
                                >
                                    <span className="font-mono text-xs">{here ?? '?'}</span>
                                    <span aria-hidden className="text-muted-foreground">
                                        to
                                    </span>
                                    <span className="min-w-0 flex-1 truncate">
                                        {other}
                                        {there && <span className="font-mono text-xs"> {there}</span>}
                                    </span>
                                    <span className="text-xs text-muted-foreground">
                                        {kindLabel(cable.kind)}
                                        {cable.planned && ', planned'}
                                    </span>
                                </button>
                            </li>
                        );
                    })}
                </ul>
            )}
        </Panel>
    );
}

function SiteSummary({
    racks,
    devices,
    cables,
    services,
}: {
    racks: Rack[];
    devices: Device[];
    cables: Cable[];
    services: Service[];
}) {
    const totals = racks.map((rack) => ({ rack, ...rackTotals(rack, devices) }));
    const placed = services.filter((s) => s.device_id !== null && devices.some((d) => d.id === s.device_id));
    const byDevice = devices
        .map((device) => ({ device, count: placed.filter((s) => s.device_id === device.id).length }))
        .filter((row) => row.count > 0)
        .sort((a, b) => b.count - a.count);
    const most = byDevice[0]?.count ?? 0;

    return (
        <>
            <Panel title="Power and space">
                {totals.length === 0 ? (
                    <p className="text-sm text-muted-foreground">Add a rack to see its space and power.</p>
                ) : (
                    <ul className="space-y-3 text-sm">
                        {totals.map(({ rack, usedFront, watts, plannedWatts, ports }) => (
                            <li key={rack.id}>
                                <div className="flex justify-between gap-2">
                                    <span className="font-medium">{rack.name}</span>
                                    <span className="text-muted-foreground">
                                        {usedFront}/{rack.units}U
                                    </span>
                                </div>
                                <div
                                    className="mt-1 h-1.5 overflow-hidden rounded-full bg-muted"
                                    role="meter"
                                    aria-valuemin={0}
                                    aria-valuemax={rack.units}
                                    aria-valuenow={usedFront}
                                    aria-label={`${rack.name} units used`}
                                >
                                    <div
                                        className="h-full rounded-full bg-primary"
                                        style={{ width: `${(usedFront / rack.units) * 100}%` }}
                                    />
                                </div>
                                <p className="mt-1 text-xs text-muted-foreground">
                                    {watts} W now{plannedWatts > 0 && `, ${watts + plannedWatts} W with planned`} ·{' '}
                                    {ports} ports
                                </p>
                            </li>
                        ))}
                    </ul>
                )}
            </Panel>
            <Panel title="Service spread" description="How many services each device runs.">
                {byDevice.length === 0 ? (
                    <p className="text-sm text-muted-foreground">
                        Place services on devices from Services to see where they run.
                    </p>
                ) : (
                    <ul className="space-y-2 text-sm">
                        {byDevice.map(({ device, count }) => (
                            <li key={device.id} className="grid grid-cols-[7rem_1fr_1.5rem] items-center gap-2">
                                <span className="truncate">{device.name}</span>
                                <span className="h-1.5 overflow-hidden rounded-full bg-muted">
                                    <span
                                        className="block h-full rounded-full bg-info"
                                        style={{ width: `${(count / most) * 100}%` }}
                                    />
                                </span>
                                <span className="text-right tabular-nums">{count}</span>
                            </li>
                        ))}
                    </ul>
                )}
            </Panel>
            <Panel title="Cabling">
                <p className="text-sm text-muted-foreground">
                    {cables.length} {cables.length === 1 ? 'cable' : 'cables'}, {cables.filter((c) => c.planned).length}{' '}
                    planned.{' '}
                    <Link href="/cables" className="text-primary hover:underline">
                        See every cable
                    </Link>
                </p>
            </Panel>
        </>
    );
}
