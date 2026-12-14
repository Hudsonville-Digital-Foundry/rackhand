import { Head, Link } from '@inertiajs/react';
import { ArrowLeft, Printer } from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';

import { PlateDefs, panelWidth, U_MM } from '@/components/lab/plates';
import RackElevation, { rackTotals } from '@/components/lab/RackElevation';
import { Button, Checkbox, Select } from '@/components/ui';
import { kindLabel, unitRange } from '@/lib/format';
import { cn } from '@/lib/utils';
import { cableColor, portKindLabels, portViews } from '@/lib/wiring';
import type { Cable, Device, Face, Faceplate, Port, Rack, Service, Site } from '@/types';

type Props = {
    site: Site;
    racks: Rack[];
    devices: Device[];
    cables: Cable[];
    ports: Port[];
    services: Service[];
    faceplates: Faceplate[];
    printed_at: string;
};

type Paper = 'letter' | 'A4';

/** Landscape paper in CSS pixels, less a 0.4 inch margin all round. */
const papers: Record<Paper, { label: string; width: number; height: number }> = {
    letter: { label: 'Letter', width: 1056, height: 816 },
    A4: { label: 'A4', width: 1123, height: 794 },
};
const MARGIN = 38;

/**
 * A reference sheet to print and keep with the rack: one landscape page per rack with its front
 * and rear drawn to scale and a list of what's in it, then every device's ports and where each
 * cable goes. Printed in the light theme, whatever the screen uses.
 */
export default function Sheet(props: Props) {
    const { site, racks, devices } = props;
    const [rackId, setRackId] = useState<string>(() => {
        if (typeof window === 'undefined') return 'all';
        const wanted = new URLSearchParams(window.location.search).get('rack');
        return wanted && racks.some((r) => String(r.id) === wanted) ? wanted : 'all';
    });
    const [front, setFront] = useState(true);
    const [rear, setRear] = useState(true);
    const [portMap, setPortMap] = useState(true);
    const [cableList, setCableList] = useState(true);
    const [freePorts, setFreePorts] = useState(false);
    const [paper, setPaper] = useState<Paper>(() =>
        typeof navigator !== 'undefined' && !/^en-(US|CA)$/i.test(navigator.language) ? 'A4' : 'letter',
    );

    useEffect(() => {
        const root = document.documentElement;
        const wasDark = root.classList.contains('dark');
        root.classList.remove('dark');

        return () => {
            root.classList.toggle('dark', wasDark);
        };
    }, []);

    const shown = rackId === 'all' ? racks : racks.filter((r) => String(r.id) === rackId);
    const offRails = rackId === 'all' ? devices.filter((d) => d.position === null || d.rack_id === null) : [];
    const faces: Face[] = [...(front ? ['front' as const] : []), ...(rear ? ['rear' as const] : [])];
    const size = papers[paper];
    const options = { faces, portMap, cableList, freePorts, size };
    const printed = new Date(props.printed_at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });

    return (
        <div className="min-h-dvh bg-muted/60 text-foreground print:bg-card">
            <Head title={`Print ${shown.length === 1 ? shown[0].name : site.name}`} />
            <style>{`
                @page { size: ${paper === 'A4' ? 'A4' : 'letter'} landscape; margin: ${MARGIN}px; }
                html { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
                @media print { body { background: var(--card); } }
            `}</style>
            <PlateDefs />

            <div className="sticky top-0 z-30 border-b bg-background/95 backdrop-blur print:hidden">
                <div className="mx-auto flex max-w-[1200px] flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
                    <Link
                        href={rackId === 'all' ? '/racks' : `/racks/${rackId}`}
                        className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
                    >
                        <ArrowLeft className="size-4" /> Back to racks
                    </Link>
                    <Select
                        aria-label="Which racks"
                        className="w-auto"
                        value={rackId}
                        onChange={(e) => setRackId(e.target.value)}
                    >
                        <option value="all">Every rack at {site.name}</option>
                        {racks.map((r) => (
                            <option key={r.id} value={String(r.id)}>
                                {r.name}
                            </option>
                        ))}
                    </Select>
                    <Toggle checked={front} onChange={setFront}>
                        Front
                    </Toggle>
                    <Toggle checked={rear} onChange={setRear}>
                        Rear
                    </Toggle>
                    <Toggle checked={portMap} onChange={setPortMap}>
                        Ports by device
                    </Toggle>
                    <Toggle checked={cableList} onChange={setCableList}>
                        Cable list
                    </Toggle>
                    <Toggle checked={freePorts} onChange={setFreePorts} disabled={!portMap}>
                        Free ports
                    </Toggle>
                    <Select
                        aria-label="Paper"
                        className="w-auto"
                        value={paper}
                        onChange={(e) => setPaper(e.target.value as Paper)}
                    >
                        {Object.entries(papers).map(([key, p]) => (
                            <option key={key} value={key}>
                                {p.label}, landscape
                            </option>
                        ))}
                    </Select>
                    <Button className="ml-auto" onClick={() => window.print()}>
                        <Printer /> Print
                    </Button>
                </div>
            </div>

            <main className="flex flex-col items-center gap-8 py-8 print:block print:p-0">
                {shown.length === 0 && offRails.length === 0 && (
                    <p className="text-sm text-muted-foreground">There are no racks at {site.name} to print yet.</p>
                )}
                {shown.map((rack) => (
                    <RackPages key={rack.id} {...props} {...options} rack={rack} printed={printed} />
                ))}
                {offRails.length > 0 && (portMap || cableList) && (
                    <Paper size={size}>
                        <SheetHeader site={site} title="Off the rails" printed={printed}>
                            {offRails.length} {offRails.length === 1 ? 'device' : 'devices'} at the site, not in a rack
                        </SheetHeader>
                        <DeviceTable {...props} list={offRails} />
                        {portMap && <PortMap {...props} list={offRails} freePorts={freePorts} />}
                        {cableList && <CableList {...props} list={offRails} />}
                    </Paper>
                )}
            </main>
        </div>
    );
}

type Options = {
    faces: Face[];
    portMap: boolean;
    cableList: boolean;
    freePorts: boolean;
    size: { width: number; height: number };
};

function RackPages(props: Props & Options & { rack: Rack; printed: string }) {
    const { rack, devices, faces, size, site, printed } = props;
    const inRack = mountedTopDown(devices.filter((d) => d.rack_id === rack.id));
    const totals = rackTotals(rack, devices);
    const usable = { width: size.width - 2 * MARGIN, height: size.height - 2 * MARGIN };

    // Fit the drawings to the page: the rack's full height below the header, and every side
    // across, with a device list beside them when there's room for it.
    const perSide = 218;
    const W = panelWidth(rack.width) + 14;
    const H = rack.units * U_MM + 20;
    const tall = (usable.height - 120) / H;
    const across = (legend: number) =>
        faces.length === 0 ? Infinity : (usable.width - legend - faces.length * (perSide + 24)) / (faces.length * W);
    const withLegend = Math.min(tall, across(280), 1.4);
    const legend = faces.length === 0 || withLegend >= Math.min(tall, 1.4) * 0.7;
    const scale = Math.max(0.12, legend ? withLegend : Math.min(tall, across(0), 1.4));

    const details = [
        `${rack.units}U`,
        `${rack.width}-inch`,
        rack.depth_mm ? `${rack.depth_mm} mm deep` : null,
        `${totals.devices} ${totals.devices === 1 ? 'device' : 'devices'}`,
        `${totals.freeFront} of ${rack.units}U free`,
        `${totals.watts} W${totals.plannedWatts > 0 ? ` (+${totals.plannedWatts} W planned)` : ''}`,
    ].filter(Boolean);

    return (
        <>
            <Paper size={size} fixed>
                <SheetHeader site={site} title={rack.name} planned={rack.planned} printed={printed}>
                    {details.join(' · ')}
                </SheetHeader>
                <div className="flex min-h-0 flex-1 items-start gap-6">
                    {faces.map((face) => (
                        <RackElevation
                            key={face}
                            {...props}
                            faceplates={props.faceplates}
                            face={face}
                            scale={scale}
                            printing
                        />
                    ))}
                    {legend && <Legend devices={inRack} services={props.services} rack={rack} />}
                </div>
                {rack.notes && <p className="mt-2 line-clamp-2 text-[11px] text-muted-foreground">{rack.notes}</p>}
            </Paper>
            {(props.portMap || props.cableList || !legend) && inRack.length > 0 && (
                <Paper size={size}>
                    <SheetHeader site={site} title={`${rack.name}: devices and cabling`} printed={printed} />
                    <DeviceTable {...props} list={inRack} />
                    {props.portMap && <PortMap {...props} list={inRack} freePorts={props.freePorts} />}
                    {props.cableList && <CableList {...props} list={inRack} />}
                </Paper>
            )}
        </>
    );
}

/** A sheet of paper on screen; on paper, the page itself. */
function Paper({
    size,
    fixed,
    children,
}: {
    size: { width: number; height: number };
    fixed?: boolean;
    children: ReactNode;
}) {
    return (
        <section
            data-slot="sheet"
            className={cn(
                'flex flex-col bg-card text-[11px] text-card-foreground shadow-lg ring-1 ring-black/5',
                'print:shadow-none print:ring-0',
                fixed ? 'overflow-hidden' : 'min-h-(--sheet-h) print:min-h-0',
                'break-before-page first-of-type:break-before-auto',
                'w-(--sheet-w) p-(--sheet-m) print:w-auto print:p-0',
                fixed && 'h-(--sheet-h) print:h-(--sheet-inner-h)',
            )}
            style={
                {
                    '--sheet-w': `${size.width}px`,
                    '--sheet-h': `${size.height}px`,
                    '--sheet-inner-h': `${size.height - 2 * MARGIN - 2}px`,
                    '--sheet-m': `${MARGIN}px`,
                } as React.CSSProperties
            }
        >
            {children}
        </section>
    );
}

function SheetHeader({
    site,
    title,
    planned,
    printed,
    children,
}: {
    site: Site;
    title: string;
    planned?: boolean;
    printed: string;
    children?: ReactNode;
}) {
    return (
        <header className="mb-4 flex items-end justify-between gap-6 border-b-2 border-foreground pb-2">
            <div className="min-w-0">
                <p className="text-[10px] font-semibold tracking-[0.14em] text-muted-foreground uppercase">
                    {site.name}
                    {site.location && ` · ${site.location}`}
                </p>
                <h1 className="font-heading text-2xl leading-tight font-semibold">
                    {title}
                    {planned && (
                        <span className="ml-2 rounded border border-border px-1.5 py-0.5 align-middle text-[10px] font-medium tracking-wide text-muted-foreground uppercase">
                            Planned
                        </span>
                    )}
                </h1>
                {children && <p className="mt-0.5 text-[11px] text-muted-foreground">{children}</p>}
            </div>
            <p className="shrink-0 text-right text-[10px] leading-snug text-muted-foreground">
                Rackhand
                <br />
                Printed {printed}
            </p>
        </header>
    );
}

/** What's in the rack, top to bottom, beside the drawings. */
function Legend({ devices, services, rack }: { devices: Device[]; services: Service[]; rack: Rack }) {
    return (
        <aside className="ml-auto w-[280px] shrink-0 self-stretch overflow-hidden">
            <h2 className="mb-1.5 text-[10px] font-semibold tracking-[0.14em] text-muted-foreground uppercase">
                In this rack
            </h2>
            {devices.length === 0 && <p className="text-muted-foreground">Nothing mounted in {rack.name} yet.</p>}
            <ol className="divide-y divide-border border-y border-border">
                {devices.map((d) => {
                    const runs = services.filter((s) => s.device_id === d.id);
                    return (
                        <li key={d.id} className="grid grid-cols-[3.25rem_1fr] gap-x-2 py-1 leading-tight">
                            <span className="font-mono text-[10px] text-muted-foreground tabular-nums">
                                {shortUnits(d)}
                            </span>
                            <span className="min-w-0">
                                <span className="font-semibold">{d.name}</span>
                                {d.face === 'rear' && !d.full_depth && (
                                    <span className="text-muted-foreground"> (rear)</span>
                                )}
                                {d.planned && !rack.planned && (
                                    <span className="text-muted-foreground"> · planned</span>
                                )}
                                {(d.address || model(d)) && (
                                    <span className="block truncate text-[10px] text-muted-foreground">
                                        {[d.address, model(d)].filter(Boolean).join(' · ')}
                                    </span>
                                )}
                                {runs.length > 0 && (
                                    <span className="block truncate text-[10px] text-muted-foreground">
                                        {runs.map((s) => s.name).join(', ')}
                                    </span>
                                )}
                            </span>
                        </li>
                    );
                })}
            </ol>
        </aside>
    );
}

function DeviceTable({ list, cables, services }: Props & { list: Device[] }) {
    return (
        <Section>
            <table className="w-full border-collapse">
                <Caption>Devices</Caption>
                <thead className="table-header-group">
                    <tr>
                        <Th className="w-20">Units</Th>
                        <Th>Name</Th>
                        <Th>Make and model</Th>
                        <Th>Address</Th>
                        <Th className="text-right">Power</Th>
                        <Th className="text-right">Ports in use</Th>
                        <Th>Services</Th>
                        <Th>Notes</Th>
                    </tr>
                </thead>
                <tbody>
                    {list.map((d) => {
                        const used = cables.filter((c) => c.from_device_id === d.id || c.to_device_id === d.id).length;
                        const runs = services.filter((s) => s.device_id === d.id);
                        return (
                            <tr key={d.id} className="break-inside-avoid">
                                <Td className="font-mono text-[10px] tabular-nums">
                                    {d.position === null ? 'Off the rails' : shortUnits(d)}
                                </Td>
                                <Td>
                                    <span className="font-semibold">{d.name}</span>
                                    <span className="block text-[10px] text-muted-foreground">
                                        {kindLabel(d.kind)}
                                        {d.position !== null && !d.full_depth && `, ${d.face}`}
                                        {d.planned && ', planned'}
                                    </span>
                                </Td>
                                <Td>{model(d)}</Td>
                                <Td className="font-mono text-[10px]">{d.address ?? ''}</Td>
                                <Td className="text-right tabular-nums">
                                    {d.power_watts !== null ? `${d.power_watts} W` : ''}
                                </Td>
                                <Td className="text-right tabular-nums">
                                    {d.ports > 0 ? `${used} of ${d.ports}` : used > 0 ? used : ''}
                                </Td>
                                <Td>{runs.map((s) => s.name).join(', ')}</Td>
                                <Td className="max-w-[16rem] text-[10px] text-muted-foreground">
                                    <span className="line-clamp-2">{d.notes}</span>
                                </Td>
                            </tr>
                        );
                    })}
                </tbody>
            </table>
        </Section>
    );
}

/** Every device's ports, each with where its cable goes. */
function PortMap(props: Props & { list: Device[]; freePorts: boolean }) {
    const { list, devices, racks, cables, ports, faceplates, freePorts } = props;
    const byId = new Map(devices.map((d) => [d.id, d]));
    const rows = list.flatMap((device) => {
        const plate = faceplates.find((f) => f.key === device.faceplate);
        const views = portViews(device, ports, cables, plate).filter((v) => !v.standIn || v.cable);
        const named = new Set(views.map((v) => v.name));
        const ends = cables.flatMap((c) => {
            const out: { here: string | null; cable: Cable }[] = [];
            if (c.from_device_id === device.id) out.push({ here: c.from_port, cable: c });
            if (c.to_device_id === device.id) out.push({ here: c.to_port, cable: c });
            return out;
        });
        const listed = [
            ...views
                .filter((v) => freePorts || v.cable)
                .map((v) => ({ here: v.name as string | null, kind: v.kind, cable: v.cable })),
            ...ends
                .filter((e) => e.here === null || !named.has(e.here))
                .map((e) => ({ here: e.here, kind: null as string | null, cable: e.cable as Cable | null })),
        ];
        return listed.length === 0 ? [] : [{ device, listed }];
    });

    if (rows.length === 0) return null;

    return (
        <Section>
            <table className="w-full border-collapse">
                <Caption>Ports by device</Caption>
                <thead className="table-header-group">
                    <tr>
                        <Th className="w-28">Port</Th>
                        <Th>Goes to</Th>
                        <Th>Its port</Th>
                        <Th>Where</Th>
                        <Th>Cable</Th>
                        <Th className="text-right">Length</Th>
                        <Th>Label</Th>
                    </tr>
                </thead>
                {rows.map(({ device, listed }) => (
                    <tbody key={device.id} className="break-inside-avoid">
                        <tr>
                            <td colSpan={7} className="border-b border-border bg-muted px-2 py-1">
                                <span className="font-semibold">{device.name}</span>
                                <span className="text-muted-foreground">
                                    {' · '}
                                    {where(device, racks)}
                                    {model(device) && ` · ${model(device)}`}
                                </span>
                            </td>
                        </tr>
                        {listed.map(({ here, kind, cable }, i) => {
                            if (!cable) {
                                return (
                                    <tr key={`${here}-${i}`}>
                                        <Td>
                                            {here}
                                            {kind && <PortKind kind={kind} />}
                                        </Td>
                                        <Td colSpan={6}>
                                            <Muted>Free</Muted>
                                        </Td>
                                    </tr>
                                );
                            }
                            const fromHere = cable.from_device_id === device.id && cable.from_port === here;
                            const farId = fromHere ? cable.to_device_id : cable.from_device_id;
                            const farPort = fromHere ? cable.to_port : cable.from_port;
                            const far = byId.get(farId);
                            return (
                                <tr key={`${cable.id}-${i}`}>
                                    <Td>
                                        {here ?? <Muted>Any</Muted>}
                                        {kind && <PortKind kind={kind} />}
                                    </Td>
                                    <Td className="font-semibold">{far?.name ?? 'Unknown'}</Td>
                                    <Td>{farPort ?? <Muted>Any</Muted>}</Td>
                                    <Td className="text-muted-foreground">{far ? where(far, racks) : ''}</Td>
                                    <Td>
                                        <CableKind cable={cable} />
                                    </Td>
                                    <Td className="text-right tabular-nums">{length(cable)}</Td>
                                    <Td className="font-mono text-[10px]">{cableName(cable)}</Td>
                                </tr>
                            );
                        })}
                    </tbody>
                ))}
            </table>
        </Section>
    );
}

/** Each cable once, for labelling and for moving it to a new rack. */
function CableList({ list, cables, devices, racks }: Props & { list: Device[] }) {
    const ids = new Set(list.map((d) => d.id));
    const byId = new Map(devices.map((d) => [d.id, d]));
    const order = new Map(list.map((d, i) => [d.id, i]));
    const shown = cables
        .filter((c) => ids.has(c.from_device_id) || ids.has(c.to_device_id))
        .sort(
            (a, b) =>
                (order.get(a.from_device_id) ?? order.get(a.to_device_id) ?? 999) -
                    (order.get(b.from_device_id) ?? order.get(b.to_device_id) ?? 999) || a.id - b.id,
        );

    if (shown.length === 0) return null;

    const end = (deviceId: number, port: string | null) => {
        const d = byId.get(deviceId);
        return (
            <>
                <span className="font-semibold">{d?.name ?? 'Unknown'}</span>
                {port && <span> · {port}</span>}
                {d && <span className="block text-[10px] text-muted-foreground">{where(d, racks)}</span>}
            </>
        );
    };

    return (
        <Section>
            <table className="w-full border-collapse">
                <Caption>Cable list</Caption>
                <thead className="table-header-group">
                    <tr>
                        <Th className="w-20">Label</Th>
                        <Th>From</Th>
                        <Th>To</Th>
                        <Th>Cable</Th>
                        <Th className="text-right">Length</Th>
                        <Th className="w-16">Done</Th>
                    </tr>
                </thead>
                <tbody>
                    {shown.map((c) => (
                        <tr key={c.id} className="break-inside-avoid">
                            <Td className="font-mono text-[10px]">{cableName(c)}</Td>
                            <Td>{end(c.from_device_id, c.from_port)}</Td>
                            <Td>{end(c.to_device_id, c.to_port)}</Td>
                            <Td>
                                <CableKind cable={c} />
                                {c.planned && <span className="text-muted-foreground"> · planned</span>}
                            </Td>
                            <Td className="text-right tabular-nums">{length(c)}</Td>
                            <Td>
                                <span className="inline-block size-3.5 rounded-[3px] border border-border" />
                            </Td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </Section>
    );
}

function Section({ children }: { children: ReactNode }) {
    return <section className="mb-5">{children}</section>;
}

/** A table's title, kept with the table when a page breaks. */
function Caption({ children }: { children: ReactNode }) {
    return (
        <caption className="pb-1.5 text-left text-[10px] font-semibold tracking-[0.14em] text-muted-foreground uppercase">
            {children}
        </caption>
    );
}

function Th({ className, children }: { className?: string; children: ReactNode }) {
    return (
        <th
            className={cn(
                'border-b border-foreground px-2 py-1 text-left text-[10px] font-semibold text-muted-foreground',
                className,
            )}
        >
            {children}
        </th>
    );
}

function Td({ className, colSpan, children }: { className?: string; colSpan?: number; children?: ReactNode }) {
    return (
        <td colSpan={colSpan} className={cn('border-b border-border px-2 py-1 align-top', className)}>
            {children}
        </td>
    );
}

function Muted({ children }: { children: ReactNode }) {
    return <span className="text-muted-foreground/70">{children}</span>;
}

function PortKind({ kind }: { kind: string }) {
    return <span className="ml-1.5 text-[9px] text-muted-foreground uppercase">{portKindLabels[kind] ?? kind}</span>;
}

function CableKind({ cable }: { cable: Cable }) {
    return (
        <span className="inline-flex items-center gap-1.5">
            <span
                aria-hidden
                className="inline-block h-2.5 w-4 rounded-sm ring-1 ring-black/25"
                style={{ background: cableColor(cable) }}
            />
            {kindLabel(cable.kind)}
            {cable.color && <span className="text-muted-foreground">, {cable.color}</span>}
        </span>
    );
}

function mountedTopDown(list: Device[]): Device[] {
    return [...list].sort(
        (a, b) =>
            (b.position ?? -1) + b.height - ((a.position ?? -1) + a.height) ||
            Number(a.face === 'rear') - Number(b.face === 'rear') ||
            a.name.localeCompare(b.name),
    );
}

function shortUnits(d: Device): string {
    if (d.position === null) return '';
    return d.height <= 1 ? `U${d.position}` : `U${d.position}-${d.position + d.height - 1}`;
}

function model(d: Device): string | null {
    return [d.make, d.model].filter(Boolean).join(' ') || null;
}

function where(d: Device, racks: Rack[]): string {
    const rack = racks.find((r) => r.id === d.rack_id);
    if (!rack || d.position === null) return 'Off the rails';
    return `${rack.name}, ${unitRange(d.position, d.height)}`;
}

function length(c: Cable): string {
    if (c.length_cm === null) return '';
    return c.length_cm >= 100
        ? `${(c.length_cm / 100).toFixed(c.length_cm % 100 === 0 ? 0 : 1)} m`
        : `${c.length_cm} cm`;
}

function cableName(c: Cable): string {
    return c.label ?? `C${c.id}`;
}

function Toggle({
    checked,
    onChange,
    disabled,
    children,
}: {
    checked: boolean;
    onChange: (value: boolean) => void;
    disabled?: boolean;
    children: ReactNode;
}) {
    return (
        <label className={cn('flex items-center gap-2 text-sm', disabled && 'opacity-50')}>
            <Checkbox checked={checked} disabled={disabled} onChange={(e) => onChange(e.target.checked)} />
            {children}
        </label>
    );
}
