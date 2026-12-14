import { Link, router, usePage } from '@inertiajs/react';
import { Cable as CableIcon, Pencil, Plus, Printer } from 'lucide-react';
import { useRef, useState, type DragEvent } from 'react';

import { Badge, Button, buttonVariants, Checkbox, Panel } from '@/components/ui';
import { kindLabel, unitRange } from '@/lib/format';
import { cn } from '@/lib/utils';
import { cableColor, portKindLabels, portViews, type PortView } from '@/lib/wiring';
import type { Cable, Device, Face, LabOptions, Port, Rack, Service, SharedProps, Site } from '@/types';

import { CableDialog, DeviceDialog, devicePayload, PortDialog, RackDialog, type DevicePlacement } from './forms';
import { panelWidth, PlateArt, PlateDefs, U_MM } from './plates';
import RackElevation, { dragging, rackTotals } from './RackElevation';
import StatusDot from './StatusDot';
import WiringDiagram from './WiringDiagram';
import { useZoom, Workspace, ZoomControl } from './Workspace';

export type PlannerProps = {
    site: Site;
    racks: Rack[];
    rack_id: number;
    devices: Device[];
    cables: Cable[];
    ports: Port[];
    services: Service[];
    options: LabOptions;
};

type Sides = Face | 'both';
type View = 'racks' | 'wiring';

/**
 * The rack planner: racks drawn to scale on a surface that scrolls and zooms, the wiring between
 * them, what's at the site but off the rails, and the device someone picked with its ports,
 * services and cables. Click an empty unit to add a device, drag a device to move it, click a port
 * to cable it.
 */
export default function Planner({
    site,
    racks,
    shown,
    devices,
    cables,
    ports,
    services,
    options,
    initialSides = 'front',
}: PlannerProps & { shown: Rack[]; initialSides?: Sides }) {
    const { sites = [] } = usePage<SharedProps>().props;
    const [view, setView] = useState<View>(() =>
        typeof window !== 'undefined' && new URLSearchParams(window.location.search).get('view') === 'wiring'
            ? 'wiring'
            : 'racks',
    );
    const [sides, setSides] = useState<Sides>(initialSides);
    const [zoom, setZoom] = useZoom();
    const [showFree, setShowFree] = useState(false);
    const [selectedId, setSelectedId] = useState<number | null>(null);
    const [selectedPort, setSelectedPort] = useState<string | null>(null);
    const [deviceDialog, setDeviceDialog] = useState<{ device: Device | null; placement?: DevicePlacement } | null>(
        null,
    );
    const [rackDialog, setRackDialog] = useState<{ rack: Rack | null } | null>(null);
    const [cableDialog, setCableDialog] = useState<{ cable: Cable | null; from?: number; port?: string } | null>(null);
    const [portDialog, setPortDialog] = useState<{ port: Port | null; device: Device } | null>(null);
    const [problem, setProblem] = useState<string | null>(null);
    const selected = devices.find((d) => d.id === selectedId) ?? null;
    const offRails = devices.filter(
        (d) => d.position === null && (d.rack_id === null || shown.some((r) => r.id === d.rack_id)),
    );

    const select = (device: Device | null, port: string | null = null) => {
        setSelectedId(device?.id ?? null);
        setSelectedPort(port);
    };
    // Below xl the device panel sits under the drawing, so bring it into view when a device is
    // picked, and the drawing back when the panel closes.
    const aside = useRef<HTMLElement>(null);
    const drawing = useRef<HTMLDivElement>(null);
    const stacked = () => typeof window !== 'undefined' && window.matchMedia('(max-width: 1279px)').matches;
    const pick = (device: Device | null, fromPanel = false) => {
        select(device);
        if (!stacked() || (!device && !fromPanel)) return;
        requestAnimationFrame(() =>
            (device ? aside : drawing).current?.scrollIntoView({ behavior: 'smooth', block: 'start' }),
        );
    };

    const move = (deviceId: number, rack: Rack | null, top: number | null) => {
        const device = devices.find((d) => d.id === deviceId);
        if (!device) return;
        const position = top === null ? null : Math.max(1, top - device.height + 1);
        setProblem(null);
        router.put(`/devices/${device.id}`, devicePayload(device, { rack_id: rack?.id ?? null, position }), {
            preserveScroll: true,
            preserveState: true,
            onError: (errors) => setProblem(Object.values(errors)[0] ?? 'That move didn’t work.'),
        });
    };

    const openPort = (device: Device, port: string) => {
        select(device, port);
        const cable = cables.find(
            (c) =>
                (c.from_device_id === device.id && c.from_port === port) ||
                (c.to_device_id === device.id && c.to_port === port),
        );
        setCableDialog(cable ? { cable } : { cable: null, from: device.id, port });
    };

    const faces: Face[] = sides === 'both' ? ['front', 'rear'] : [sides];

    return (
        <div className="space-y-4">
            <PlateDefs />
            <div className="flex flex-wrap items-center gap-2">
                <Segmented
                    label="What to show"
                    value={view}
                    onChange={setView}
                    options={[
                        ['racks', 'Racks'],
                        ['wiring', 'Wiring'],
                    ]}
                />
                {view === 'racks' ? (
                    <Segmented
                        label="Which side"
                        value={sides}
                        onChange={setSides}
                        options={[
                            ['front', 'Front'],
                            ['rear', 'Rear'],
                            ['both', 'Both'],
                        ]}
                    />
                ) : (
                    <label className="flex items-center gap-2 rounded-md border bg-card px-3 py-1.5 text-sm">
                        <Checkbox checked={showFree} onChange={(e) => setShowFree(e.target.checked)} />
                        Show free ports
                    </label>
                )}
                {view === 'racks' && <ZoomControl zoom={zoom} onZoom={setZoom} />}
                <p className="text-sm text-muted-foreground max-lg:hidden">
                    {view === 'racks'
                        ? 'Click an empty unit to add, drag to move, click a port to cable it.'
                        : 'Click a cable to edit it, or a free port to connect it.'}
                </p>
                <div className="ml-auto flex gap-2">
                    {shown.length > 0 && (
                        <Link
                            className={buttonVariants({ variant: 'outline', size: 'sm' })}
                            href={shown.length === 1 ? `/racks/sheet?rack=${shown[0].id}` : '/racks/sheet'}
                        >
                            <Printer /> Print
                        </Link>
                    )}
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

            <div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_24rem]">
                <div ref={drawing} className="min-w-0 scroll-mt-4 space-y-4">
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
                        <Workspace zoom={zoom} onZoom={setZoom} className="h-[calc(100dvh-15rem)] min-h-[30rem]">
                            {view === 'racks' ? (
                                <div className="inline-flex min-w-full items-start gap-10 p-4 sm:gap-16 sm:p-8">
                                    {shown.map((rack) => {
                                        const totals = rackTotals(rack, devices);
                                        return (
                                            <section key={rack.id} className="shrink-0" aria-label={rack.name}>
                                                <header
                                                    className="mb-3 flex items-start justify-between gap-3 pl-7"
                                                    data-no-pan
                                                >
                                                    <div>
                                                        <h2 className="font-heading text-base font-semibold">
                                                            <Link
                                                                href={`/racks/${rack.id}`}
                                                                className="hover:underline"
                                                            >
                                                                {rack.name}
                                                            </Link>
                                                        </h2>
                                                        <p className="text-xs text-muted-foreground">
                                                            {totals.freeFront} of {rack.units}U free · {totals.watts} W
                                                            {totals.plannedWatts > 0 &&
                                                                ` (+${totals.plannedWatts} W planned)`}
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
                                                <div className="flex gap-10">
                                                    {faces.map((face) => (
                                                        <RackElevation
                                                            key={face}
                                                            rack={rack}
                                                            devices={devices}
                                                            ports={ports}
                                                            cables={cables}
                                                            services={services}
                                                            faceplates={options.faceplates}
                                                            face={face}
                                                            scale={zoom}
                                                            selected={selectedId}
                                                            selectedPort={selectedPort}
                                                            onSelect={(device) => pick(device)}
                                                            onAdd={(position, f) =>
                                                                setDeviceDialog({
                                                                    device: null,
                                                                    placement: { rack_id: rack.id, position, face: f },
                                                                })
                                                            }
                                                            onMove={(id, top) => move(id, rack, top)}
                                                            onPort={(device, port) => openPort(device, port.name)}
                                                        />
                                                    ))}
                                                </div>
                                            </section>
                                        );
                                    })}
                                </div>
                            ) : (
                                <WiringDiagram
                                    racks={shown}
                                    devices={devices}
                                    ports={ports}
                                    cables={cables}
                                    showFree={showFree}
                                    selected={selectedId}
                                    onSelect={(device) => pick(device)}
                                    onCable={(cable) => setCableDialog({ cable })}
                                    onConnect={(device, port) => openPort(device, port)}
                                />
                            )}
                        </Workspace>
                    )}

                    <OffRails
                        devices={offRails}
                        racks={racks}
                        selected={selectedId}
                        onSelect={(device) => pick(device)}
                        onDrop={(id) => move(id, null, null)}
                    />
                </div>

                <aside
                    ref={aside}
                    className="scroll-mt-4 space-y-4 xl:sticky xl:top-6 xl:max-h-[calc(100dvh-3rem)] xl:self-start xl:overflow-y-auto"
                >
                    {selected ? (
                        <DevicePanel
                            key={selected.id}
                            device={selected}
                            racks={racks}
                            devices={devices}
                            ports={ports}
                            cables={cables}
                            services={services}
                            options={options}
                            selectedPort={selectedPort}
                            onEdit={() => setDeviceDialog({ device: selected })}
                            onPortEdit={(port) => setPortDialog({ port, device: selected })}
                            onAddPorts={() => setPortDialog({ port: null, device: selected })}
                            onOpenPort={(name) => openPort(selected, name)}
                            onCable={(cable) => setCableDialog(cable ? { cable } : { cable: null, from: selected.id })}
                            onClose={() => pick(null, true)}
                        />
                    ) : (
                        <SiteSummary
                            racks={shown}
                            devices={devices}
                            cables={cables}
                            ports={ports}
                            services={services}
                        />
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
                fromPort={cableDialog?.port}
                devices={devices}
                ports={ports}
                cables={cables}
                options={options}
                onClose={() => setCableDialog(null)}
            />
            {portDialog && (
                <PortDialog
                    open
                    port={portDialog.port}
                    device={portDialog.device}
                    options={options}
                    onClose={() => setPortDialog(null)}
                />
            )}
        </div>
    );
}

function Segmented<T extends string>({
    label,
    value,
    options,
    onChange,
}: {
    label: string;
    value: T;
    options: [T, string][];
    onChange: (value: T) => void;
}) {
    return (
        <div className="inline-flex rounded-md border bg-card p-0.5" role="group" aria-label={label}>
            {options.map(([v, text]) => (
                <button
                    key={v}
                    type="button"
                    aria-pressed={value === v}
                    onClick={() => onChange(v)}
                    className={cn(
                        'rounded px-3 py-1 text-sm transition-colors',
                        value === v
                            ? 'bg-primary text-primary-foreground'
                            : 'text-muted-foreground hover:text-foreground',
                    )}
                >
                    {text}
                </button>
            ))}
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
        const id = dragging.current?.id ?? Number(event.dataTransfer.getData('text/x-rackhand-device'));
        dragging.current = null;
        if (id) onDrop(id);
    };

    return (
        <Panel
            title="Off the rails"
            description="On a shelf, on the desk, or not placed yet. Drag a device here to take it out of its rack, or onto a rack to mount it."
        >
            <div
                onDragOver={(event) => {
                    event.preventDefault();
                    setOver(true);
                }}
                onDragLeave={() => setOver(false)}
                onDrop={drop}
                className={cn(
                    'flex min-h-14 flex-wrap gap-2 rounded-md border bg-muted/30 p-2 transition-colors',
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
                                dragging.current = {
                                    id: device.id,
                                    height: device.height,
                                    grab: device.height - 1,
                                    face: device.face,
                                    full_depth: device.full_depth,
                                };
                                event.dataTransfer.setData('text/x-rackhand-device', String(device.id));
                                event.dataTransfer.effectAllowed = 'move';
                            }}
                            onDragEnd={() => (dragging.current = null)}
                            onClick={() => onSelect(device)}
                            className={cn(
                                'flex cursor-grab items-center gap-2 rounded-md border bg-card px-3 py-1.5 text-left text-sm shadow-xs hover:border-primary active:cursor-grabbing',
                                device.planned && 'opacity-70',
                                selected === device.id &&
                                    'border-primary/50 ring-2 ring-primary/35 shadow-[0_0_0_5px] shadow-primary/10',
                            )}
                        >
                            <span className="font-medium">{device.name}</span>
                            <span className="text-xs text-muted-foreground">
                                {rack ? `in ${rack.name}` : kindLabel(device.kind)} · {device.height}U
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
    ports,
    cables,
    services,
    options,
    selectedPort,
    onEdit,
    onPortEdit,
    onAddPorts,
    onOpenPort,
    onCable,
    onClose,
}: {
    device: Device;
    racks: Rack[];
    devices: Device[];
    ports: Port[];
    cables: Cable[];
    services: Service[];
    options: LabOptions;
    selectedPort: string | null;
    onEdit: () => void;
    onPortEdit: (port: Port) => void;
    onAddPorts: () => void;
    onOpenPort: (name: string) => void;
    onCable: (cable: Cable | null) => void;
    onClose: () => void;
}) {
    const own = ports.filter((p) => p.device_id === device.id).sort((a, b) => a.position - b.position);
    const [tab, setTab] = useState<'ports' | 'details'>('ports');
    const rack = racks.find((r) => r.id === device.rack_id);
    const runs = services.filter((s) => s.device_id === device.id);
    const links = cables.filter((c) => c.from_device_id === device.id || c.to_device_id === device.id);
    const plate = options.faceplates.find((f) => f.key === device.faceplate);
    const views = portViews(device, ports, cables, plate);
    const missing = plate ? plate.ports.filter((p) => !own.some((o) => o.name === p.name)).length : 0;
    const W = panelWidth(rack?.width ?? '19');
    const previewScale = 336 / W;

    return (
        <Panel
            title={device.name}
            description={[plate?.label ?? kindLabel(device.kind), device.make, device.model]
                .filter(Boolean)
                .join(' · ')}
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
            <div className="space-y-1.5 rounded-lg bg-workspace p-2">
                {(['front', 'rear'] as const).map((side) =>
                    side === 'rear' && !device.full_depth && !views.some((v) => v.face === 'rear') ? null : (
                        <div key={side}>
                            <p className="mb-0.5 text-[10px] tracking-wide text-muted-foreground uppercase">{side}</p>
                            <div style={{ height: device.height * U_MM * previewScale }}>
                                <PlateArt
                                    plate={device.faceplate}
                                    kind={device.kind}
                                    side={side}
                                    W={W}
                                    units={device.height}
                                    scale={previewScale}
                                    ports={views}
                                    selectedPort={selectedPort}
                                    onPort={(port: PortView) => onOpenPort(port.name)}
                                />
                            </div>
                        </div>
                    ),
                )}
            </div>

            <div className="mt-4 flex gap-4 border-b text-sm" role="tablist">
                {(['ports', 'details'] as const).map((t) => (
                    <button
                        key={t}
                        type="button"
                        role="tab"
                        aria-selected={tab === t}
                        onClick={() => setTab(t)}
                        className={cn(
                            '-mb-px border-b-2 px-1 pb-2',
                            tab === t
                                ? 'border-primary font-medium text-foreground'
                                : 'border-transparent text-muted-foreground hover:text-foreground',
                        )}
                    >
                        {t === 'ports' ? `Ports (${own.length || device.ports})` : 'Details'}
                    </button>
                ))}
            </div>

            {tab === 'ports' ? (
                <div className="mt-3 space-y-3">
                    <div className="flex flex-wrap gap-2">
                        <Button size="sm" variant="outline" onClick={onAddPorts}>
                            <Plus /> Add ports
                        </Button>
                        {plate && missing > 0 && (
                            <Button
                                size="sm"
                                variant="outline"
                                onClick={() =>
                                    router.post(
                                        `/devices/${device.id}/faceplate-ports`,
                                        {},
                                        { preserveScroll: true, preserveState: true },
                                    )
                                }
                            >
                                Add the faceplate's {missing} ports
                            </Button>
                        )}
                        <Button size="sm" variant="ghost" onClick={() => onCable(null)}>
                            <CableIcon /> Cable
                        </Button>
                    </div>
                    {own.length === 0 ? (
                        <p className="text-sm text-muted-foreground">
                            No ports recorded. Add them to pick ports when cabling and to see them in the wiring
                            diagram.
                            {links.length > 0 &&
                                ` ${links.length} ${links.length === 1 ? 'cable names' : 'cables name'} ports on it already.`}
                        </p>
                    ) : (
                        (['front', 'rear'] as const).map((side) => {
                            const list = own.filter((p) => p.face === side);
                            if (list.length === 0) return null;
                            return (
                                <div key={side}>
                                    <h3 className="mb-1 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
                                        {side}
                                    </h3>
                                    <ul className="divide-y rounded-md border text-sm">
                                        {list.map((port) => (
                                            <PortRow
                                                key={port.id}
                                                port={port}
                                                device={device}
                                                devices={devices}
                                                cables={cables}
                                                picked={selectedPort === port.name}
                                                onOpen={() => onOpenPort(port.name)}
                                                onEdit={() => onPortEdit(port)}
                                            />
                                        ))}
                                    </ul>
                                </div>
                            );
                        })
                    )}
                </div>
            ) : (
                <Details device={device} rack={rack} runs={runs} links={links.length} />
            )}
        </Panel>
    );
}

function PortRow({
    port,
    device,
    devices,
    cables,
    picked,
    onOpen,
    onEdit,
}: {
    port: Port;
    device: Device;
    devices: Device[];
    cables: Cable[];
    picked: boolean;
    onOpen: () => void;
    onEdit: () => void;
}) {
    const cable = cables.find(
        (c) =>
            (c.from_device_id === device.id && c.from_port === port.name) ||
            (c.to_device_id === device.id && c.to_port === port.name),
    );
    const outgoing = cable?.from_device_id === device.id;
    const other = cable && devices.find((d) => d.id === (outgoing ? cable.to_device_id : cable.from_device_id));
    const otherPort = cable && (outgoing ? cable.to_port : cable.from_port);

    return (
        <li className={cn('flex items-center gap-2 px-2.5 py-1.5', picked && 'bg-primary/10')}>
            <span
                aria-hidden
                className={cn('size-2.5 shrink-0 rounded-full border', !cable && 'border-muted-foreground/40')}
                style={cable ? { backgroundColor: cableColor(cable), borderColor: cableColor(cable) } : undefined}
            />
            <button
                type="button"
                onClick={onEdit}
                className="w-16 shrink-0 truncate text-left font-mono text-xs hover:text-primary"
                title="Edit port"
            >
                {port.name}
            </button>
            <button type="button" onClick={onOpen} className="min-w-0 flex-1 truncate text-left hover:text-primary">
                {other ? (
                    <>
                        {other.name}
                        {otherPort && <span className="font-mono text-xs"> {otherPort}</span>}
                        <span className="text-xs text-muted-foreground">
                            {' '}
                            · {kindLabel(cable!.kind)}
                            {cable!.planned && ', planned'}
                        </span>
                    </>
                ) : (
                    <span className="text-muted-foreground">
                        {portKindLabels[port.kind] ?? port.kind}
                        {port.speed && ` ${port.speed}`}
                        {port.poe && ' PoE'} · free
                    </span>
                )}
            </button>
            <button type="button" onClick={onOpen} className="shrink-0 text-xs text-primary hover:underline">
                {cable ? 'Edit' : 'Connect'}
            </button>
        </li>
    );
}

function Details({
    device,
    rack,
    runs,
    links,
}: {
    device: Device;
    rack: Rack | undefined;
    runs: Service[];
    links: number;
}) {
    return (
        <div className="mt-3">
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
                <dt className="text-muted-foreground">Cables</dt>
                <dd>{links}</dd>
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
        </div>
    );
}

function SiteSummary({
    racks,
    devices,
    cables,
    ports,
    services,
}: {
    racks: Rack[];
    devices: Device[];
    cables: Cable[];
    ports: Port[];
    services: Service[];
}) {
    const totals = racks.map((rack) => ({ rack, ...rackTotals(rack, devices) }));
    const placed = services.filter((s) => s.device_id !== null && devices.some((d) => d.id === s.device_id));
    const byDevice = devices
        .map((device) => ({ device, count: placed.filter((s) => s.device_id === device.id).length }))
        .filter((row) => row.count > 0)
        .sort((a, b) => b.count - a.count);
    const most = byDevice[0]?.count ?? 0;
    const byKind = Object.entries(
        cables.reduce<Record<string, number>>((all, c) => ({ ...all, [c.kind]: (all[c.kind] ?? 0) + 1 }), {}),
    );

    return (
        <>
            <Panel title="Power and space">
                {totals.length === 0 ? (
                    <p className="text-sm text-muted-foreground">Add a rack to see its space and power.</p>
                ) : (
                    <ul className="space-y-3 text-sm">
                        {totals.map(({ rack, usedFront, watts, plannedWatts }) => (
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
                                    {watts} W now{plannedWatts > 0 && `, ${watts + plannedWatts} W with planned`}
                                </p>
                            </li>
                        ))}
                    </ul>
                )}
            </Panel>
            <Panel title="Wiring">
                <p className="text-sm text-muted-foreground">
                    {cables.length} {cables.length === 1 ? 'cable' : 'cables'} ({cables.filter((c) => c.planned).length}{' '}
                    planned) across {ports.length} recorded ports.{' '}
                    <Link href="/cables" className="text-primary hover:underline">
                        See every cable
                    </Link>
                </p>
                {byKind.length > 0 && (
                    <ul className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-xs">
                        {byKind.map(([kind, count]) => (
                            <li key={kind} className="flex items-center gap-1.5">
                                <span
                                    aria-hidden
                                    className="h-0.5 w-4 rounded-full"
                                    style={{ background: cableColor({ kind, color: null }) }}
                                />
                                {kindLabel(kind)} {count}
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
        </>
    );
}
