import { useRef, useState, type DragEvent } from 'react';

import { unitRange } from '@/lib/format';
import { cn } from '@/lib/utils';
import { portViews, type PortView } from '@/lib/wiring';
import type { Cable, Device, Face, Faceplate, Port, Rack, Service } from '@/types';

import { panelWidth, PlateArt, U_MM } from './plates';
import StatusDot from './StatusDot';

/** The device being dragged, shared by every rack and the off-the-rails tray. */
export const dragging: {
    current: { id: number; height: number; grab: number; face: Face; full_depth: boolean } | null;
} = {
    current: null,
};

type Props = {
    rack: Rack;
    devices: Device[];
    ports: Port[];
    cables: Cable[];
    services: Service[];
    faceplates: Faceplate[];
    face: Face;
    /** Pixels per millimeter. */
    scale: number;
    selected?: number | null;
    selectedPort?: string | null;
    onSelect?: (device: Device) => void;
    /** Someone clicked an empty unit, to put something there. */
    onAdd?: (position: number, face: Face) => void;
    /** Someone dropped a device: it should end with its top unit there. */
    onMove?: (deviceId: number, top: number) => void;
    onPort?: (device: Device, port: PortView) => void;
    /** Drawn for paper: no buttons in the empty units. */
    printing?: boolean;
};

/**
 * A rack drawn to scale, unit by unit from the top, U1 at the bottom the way the rails are labelled.
 * From the front you see what's mounted on the front and anything full depth; from the rear, what's
 * on the rear and the back of anything full depth. Names sit beside the rack, clear of the faceplates.
 */
export default function RackElevation(props: Props) {
    const { rack, devices, face, scale, selected, onSelect, onAdd, onMove } = props;
    const body = useRef<HTMLDivElement>(null);
    const [preview, setPreview] = useState<{ top: number; height: number; ok: boolean } | null>(null);
    const unit = U_MM * scale;
    const W = panelWidth(rack.width);
    const E = W > 300 ? 16 : 10;
    const mounted = devices.filter((d) => d.rack_id === rack.id && d.position !== null);
    const seen = mounted.filter((d) => d.face === face || d.full_depth);
    const taken = new Set<number>();
    seen.forEach((d) => {
        for (let u = d.position!; u < d.position! + d.height; u++) taken.add(u);
    });
    const free = Array.from({ length: rack.units }, (_, i) => rack.units - i).filter((u) => !taken.has(u));
    const y = (top: number) => (rack.units - top) * unit;

    const unitAt = (clientY: number) => {
        const box = body.current!.getBoundingClientRect();
        const fromTop = Math.floor((clientY - box.top) / unit);

        return rack.units - Math.min(rack.units - 1, Math.max(0, fromTop));
    };

    const fitsAt = (top: number) => {
        const drag = dragging.current!;
        const bottom = top - drag.height + 1;
        if (bottom < 1 || top > rack.units) return false;

        return !mounted.some((other) => {
            if (other.id === drag.id) return false;
            const sameSpace = drag.full_depth || other.full_depth || drag.face === other.face;
            return sameSpace && bottom <= other.position! + other.height - 1 && other.position! <= top;
        });
    };

    const over = (event: DragEvent) => {
        if (!onMove || !dragging.current) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = 'move';
        const top = Math.min(rack.units, unitAt(event.clientY) + dragging.current.grab);
        setPreview({ top, height: dragging.current.height, ok: fitsAt(top) });
    };

    const drop = (event: DragEvent) => {
        event.preventDefault();
        setPreview(null);
        if (!onMove || !dragging.current) return;
        const top = Math.min(rack.units, unitAt(event.clientY) + dragging.current.grab);
        onMove(dragging.current.id, top);
        dragging.current = null;
    };

    return (
        <figure className="shrink-0 select-none" data-slot="rack" data-face={face}>
            <div className="flex items-stretch">
                <Numbers units={rack.units} unit={unit} offset={10 * scale} />
                <div
                    className="rounded-[6px] bg-rack shadow-lg shadow-black/15 ring-1 ring-black/10 dark:ring-white/10"
                    style={{
                        paddingTop: 10 * scale,
                        paddingBottom: 10 * scale,
                        paddingLeft: 7 * scale,
                        paddingRight: 7 * scale,
                    }}
                >
                    <div
                        ref={body}
                        className="relative bg-rack-slot"
                        style={{ width: W * scale, height: rack.units * unit }}
                        onDragOver={over}
                        onDragLeave={(event) => {
                            if (!event.currentTarget.contains(event.relatedTarget as Node)) setPreview(null);
                        }}
                        onDrop={drop}
                    >
                        <Rails W={W} E={E} units={rack.units} />
                        {!props.printing &&
                            free.map((u) => (
                                <button
                                    key={`empty-${u}`}
                                    type="button"
                                    aria-label={`Add a device at U${u}`}
                                    style={{ top: y(u), height: unit, left: E * scale, right: E * scale }}
                                    className="group absolute flex items-center justify-center text-xs text-rack-foreground/0 transition-colors hover:bg-primary/10 hover:text-rack-foreground/90 focus-visible:bg-primary/15 focus-visible:text-rack-foreground focus-visible:outline-none"
                                    onClick={() => onAdd?.(u, face)}
                                >
                                    <span className="rounded-full border border-dashed border-current px-2.5 py-0.5">
                                        Add at U{u}
                                    </span>
                                </button>
                            ))}
                        {seen.map((device) => (
                            <Mounted
                                key={device.id}
                                {...props}
                                device={device}
                                W={W}
                                top={device.position! + device.height - 1}
                                y={y}
                                unitAt={unitAt}
                            />
                        ))}
                        {preview && (
                            <div
                                aria-hidden
                                className={cn(
                                    'pointer-events-none absolute inset-x-0 z-20 rounded-[3px] border-2 border-dashed',
                                    preview.ok
                                        ? 'border-success bg-success/15'
                                        : 'border-destructive bg-destructive/15',
                                )}
                                style={{ top: y(preview.top), height: preview.height * unit }}
                            />
                        )}
                    </div>
                </div>
                <Labels {...props} seen={seen} unit={unit} y={y} selected={selected} onSelect={onSelect} />
            </div>
            <figcaption className="mt-2 pl-7 text-xs text-muted-foreground">
                {face === 'front' ? 'Front' : 'Rear'} · {rack.units}U · {rack.width}-inch
                {rack.planned && <span className="ml-2 font-medium text-primary">Planned</span>}
            </figcaption>
        </figure>
    );
}

function Mounted({
    device,
    W,
    top,
    y,
    unitAt,
    ...props
}: Props & {
    device: Device;
    W: number;
    top: number;
    y: (top: number) => number;
    unitAt: (clientY: number) => number;
}) {
    const { face, scale, selected, selectedPort, onSelect, onMove, onPort } = props;
    const back = device.face !== face;
    const plate = props.faceplates.find((f) => f.key === device.faceplate);
    const views = portViews(device, props.ports, props.cables, plate);
    const isSelected = selected === device.id;

    return (
        <div
            role="button"
            tabIndex={0}
            aria-label={`${device.name}, ${unitRange(device.position, device.height)}`}
            aria-pressed={isSelected}
            draggable={Boolean(onMove)}
            onDragStart={(event) => {
                dragging.current = {
                    id: device.id,
                    height: device.height,
                    grab: top - unitAt(event.clientY),
                    face: device.face,
                    full_depth: device.full_depth,
                };
                event.dataTransfer.setData('text/x-rackhand-device', String(device.id));
                event.dataTransfer.effectAllowed = 'move';
            }}
            onDragEnd={() => (dragging.current = null)}
            onClick={() => onSelect?.(device)}
            onKeyDown={(event) => {
                if (event.key === 'Enter' || event.key === ' ') {
                    event.preventDefault();
                    onSelect?.(device);
                }
            }}
            style={{ top: y(top), height: device.height * U_MM * scale, width: W * scale }}
            className={cn(
                'absolute left-0 z-10 outline-none drop-shadow-[0_1px_1.5px_rgba(0,0,0,0.35)] transition-[filter,opacity]',
                'hover:brightness-[1.04] focus-visible:ring-2 focus-visible:ring-primary',
                onMove && 'cursor-grab active:cursor-grabbing',
                device.planned && 'opacity-60',
            )}
            data-slot="device"
            data-kind={device.kind}
            data-faceplate={device.faceplate ?? undefined}
            data-planned={device.planned || undefined}
        >
            <PlateArt
                plate={device.faceplate}
                kind={device.kind}
                side={back ? 'rear' : 'front'}
                W={W}
                units={device.height}
                ports={views}
                scale={scale}
                selectedPort={isSelected ? selectedPort : null}
                onPort={onPort ? (port) => onPort(device, port) : undefined}
            />
            {device.planned && (
                <div
                    aria-hidden
                    className="pointer-events-none absolute inset-0 rounded-[3px] border-2 border-dashed border-primary/70"
                />
            )}
            {isSelected && (
                <div
                    aria-hidden
                    className="pointer-events-none absolute -inset-[3px] rounded-[5px] ring-2 ring-primary"
                />
            )}
        </div>
    );
}

/** The rails with three square holes per unit, and a faint line between units. */
function Rails({ W, E, units }: { W: number; E: number; units: number }) {
    const H = units * U_MM;
    const holes = (x: number) =>
        Array.from({ length: units * 3 }, (_, i) => {
            const u = Math.floor(i / 3);
            const offsets = [6.35, 22.225, 38.1];
            return (
                <rect
                    key={`${x}-${i}`}
                    x={x + E / 2 - 2.3}
                    y={u * U_MM + offsets[i % 3] - 2.3}
                    width={4.6}
                    height={4.6}
                    rx={0.5}
                    fill="#000"
                    fillOpacity={0.45}
                />
            );
        });

    return (
        <svg
            viewBox={`0 0 ${W} ${H}`}
            preserveAspectRatio="none"
            className="absolute inset-0 h-full w-full"
            aria-hidden
        >
            {Array.from({ length: units - 1 }, (_, i) => (
                <rect
                    key={i}
                    x={E}
                    y={(i + 1) * U_MM - 0.25}
                    width={W - 2 * E}
                    height={0.5}
                    style={{ fill: 'var(--rack-foreground)' }}
                    opacity={0.06}
                />
            ))}
            <rect x={0} y={0} width={E} height={H} style={{ fill: 'var(--rack)' }} />
            <rect x={W - E} y={0} width={E} height={H} style={{ fill: 'var(--rack)' }} />
            <rect x={0} y={0} width={E} height={H} fill="url(#rh-sheen)" opacity={0.5} />
            <rect x={W - E} y={0} width={E} height={H} fill="url(#rh-sheen)" opacity={0.5} />
            {holes(0)}
            {holes(W - E)}
        </svg>
    );
}

function Numbers({ units, unit, offset }: { units: number; unit: number; offset: number }) {
    return (
        <div
            className="mr-1.5 flex w-6 flex-col text-right text-[10px] leading-none text-muted-foreground tabular-nums"
            style={{ paddingTop: offset }}
        >
            {Array.from({ length: units }, (_, i) => units - i).map((u) => (
                <span key={u} className="flex items-center justify-end" style={{ height: unit }}>
                    {u}
                </span>
            ))}
        </div>
    );
}

/** Names beside the rack, one per device, lined up with it. */
function Labels({
    rack,
    seen,
    unit,
    y,
    face,
    services,
    selected,
    onSelect,
    scale,
}: Props & { seen: Device[]; unit: number; y: (top: number) => number }) {
    return (
        <div className="relative ml-3 w-44" style={{ marginTop: 10 * scale }}>
            {seen.map((device) => {
                const top = device.position! + device.height - 1;
                const back = device.face !== face;
                const runs = services.filter((s) => s.device_id === device.id);
                const down = runs.some((s) => s.status === 'down');

                return (
                    <button
                        key={device.id}
                        type="button"
                        onClick={() => onSelect?.(device)}
                        className={cn(
                            'absolute inset-x-0 flex min-w-0 flex-col justify-center rounded-md border-l-2 border-transparent pl-2 text-left leading-tight transition-colors hover:bg-accent',
                            selected === device.id && 'border-primary bg-primary/10',
                        )}
                        style={{ top: y(top) + 1, height: device.height * unit - 2 }}
                    >
                        <span className={cn('truncate text-[13px] font-medium', back && 'text-muted-foreground')}>
                            {device.name}
                            {back && <span className="font-normal"> (back)</span>}
                        </span>
                        {unit >= 30 && (
                            <span className="flex items-center gap-1.5 truncate text-[11px] text-muted-foreground">
                                {unitRange(device.position, device.height)}
                                {runs.length > 0 && (
                                    <span className="inline-flex items-center gap-1">
                                        · {down && <StatusDot status="down" className="size-1.5" />}
                                        {runs.length} {runs.length === 1 ? 'service' : 'services'}
                                    </span>
                                )}
                                {device.planned && !rack.planned && <span className="text-primary">· Planned</span>}
                            </span>
                        )}
                    </button>
                );
            })}
        </div>
    );
}

/** Units taken and free, power and ports, for a rack's summary. */
export function rackTotals(rack: Rack, devices: Device[]) {
    const inRack = devices.filter((d) => d.rack_id === rack.id);
    const mounted = inRack.filter((d) => d.position !== null);
    const front = new Set<number>();
    const rear = new Set<number>();
    mounted.forEach((d) => {
        for (let u = d.position!; u < d.position! + d.height; u++) {
            if (d.full_depth || d.face === 'front') front.add(u);
            if (d.full_depth || d.face === 'rear') rear.add(u);
        }
    });
    const watts = (list: Device[]) => list.reduce((sum, d) => sum + (d.power_watts ?? 0), 0);

    return {
        devices: inRack.length,
        usedFront: front.size,
        freeFront: rack.units - front.size,
        usedRear: rear.size,
        watts: watts(inRack.filter((d) => !d.planned)),
        plannedWatts: watts(inRack.filter((d) => d.planned)),
        ports: inRack.reduce((sum, d) => sum + d.ports, 0),
    };
}
