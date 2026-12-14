import { useState, type DragEvent } from 'react';

import { kindLabel, unitRange } from '@/lib/format';
import { cn } from '@/lib/utils';
import type { Device, Face, Rack, Service } from '@/types';

import Faceplate from './Faceplate';
import StatusDot from './StatusDot';

/** Rows in rem for one rack unit. A real unit is 44.45 mm; this keeps a 42U rack on one screen. */
const UNIT = 1.375;

/** A 10-inch rack is drawn a little over half as wide as a 19-inch one, as it is. */
const widths = { '19': 'w-[19rem]', '10': 'w-[11rem]' } as const;

type Props = {
    rack: Rack;
    devices: Device[];
    services: Service[];
    face: Face;
    selected?: number | null;
    onSelect?: (device: Device) => void;
    /** Someone clicked an empty unit, to put something there. */
    onAdd?: (position: number, face: Face) => void;
    /** Someone dropped a device on a unit: it should end with its top unit there. */
    onMove?: (deviceId: number, top: number) => void;
};

/**
 * A rack drawn unit by unit from the top, U1 at the bottom, the way it's labelled on the rails.
 * From the front you see what's mounted on the front and anything full depth; from the rear, what's
 * on the rear and the back of anything full depth.
 */
export default function RackElevation({ rack, devices, services, face, selected, onSelect, onAdd, onMove }: Props) {
    const [over, setOver] = useState<number | null>(null);
    const mounted = devices.filter((d) => d.rack_id === rack.id && d.position !== null);
    const seen = mounted.filter((d) => d.face === face || d.full_depth);
    const taken = new Set<number>();
    seen.forEach((d) => {
        for (let u = d.position!; u < d.position! + d.height; u++) taken.add(u);
    });
    const units = Array.from({ length: rack.units }, (_, i) => rack.units - i);
    const row = (top: number) => rack.units - top + 1;

    const drop = (event: DragEvent, unit: number) => {
        event.preventDefault();
        setOver(null);
        const id = Number(event.dataTransfer.getData('text/x-rackhand-device'));
        if (id && onMove) onMove(id, unit);
    };

    return (
        <figure className="shrink-0" data-slot="rack">
            <div
                className={cn(
                    'relative grid grid-cols-[1.75rem_1fr_1.75rem] rounded-md border-2 border-rack bg-rack p-1 text-rack-foreground',
                )}
            >
                <Rail units={units} />
                <div
                    className={cn('relative grid bg-rack-slot', widths[rack.width])}
                    style={{ gridTemplateRows: `repeat(${rack.units}, ${UNIT}rem)` }}
                >
                    {units
                        .filter((u) => !taken.has(u))
                        .map((u) => (
                            <button
                                key={`empty-${u}`}
                                type="button"
                                aria-label={`Add a device at U${u}`}
                                style={{ gridRow: `${row(u)} / span 1`, gridColumn: 1 }}
                                className={cn(
                                    'group border-b border-rack/60 text-left text-[10px] text-rack-foreground/0 transition-colors hover:bg-primary/15 hover:text-rack-foreground/80 focus-visible:bg-primary/15 focus-visible:outline-none',
                                    over === u && 'bg-primary/30',
                                )}
                                onClick={() => onAdd?.(u, face)}
                                onDragOver={(event) => {
                                    if (!onMove) return;
                                    event.preventDefault();
                                    setOver(u);
                                }}
                                onDragLeave={() => setOver((current) => (current === u ? null : current))}
                                onDrop={(event) => drop(event, u)}
                            >
                                <span className="pl-2">+ Add at U{u}</span>
                            </button>
                        ))}
                    {seen.map((device) => {
                        const top = device.position! + device.height - 1;
                        const back = device.face !== face;
                        const count = services.filter((s) => s.device_id === device.id).length;
                        const down = services.some((s) => s.device_id === device.id && s.status === 'down');

                        return (
                            <button
                                key={device.id}
                                type="button"
                                draggable={Boolean(onMove)}
                                onDragStart={(event) => {
                                    event.dataTransfer.setData('text/x-rackhand-device', String(device.id));
                                    event.dataTransfer.effectAllowed = 'move';
                                }}
                                onDragOver={(event) => {
                                    if (!onMove) return;
                                    event.preventDefault();
                                }}
                                onDrop={(event) => {
                                    const unit = unitAt(event, top, device.height);
                                    drop(event, unit);
                                }}
                                onClick={() => onSelect?.(device)}
                                style={{ gridRow: `${row(top)} / span ${device.height}`, gridColumn: 1 }}
                                title={`${device.name}, ${unitRange(device.position, device.height)}`}
                                className={cn(
                                    '@container relative z-10 m-px flex min-h-0 overflow-hidden rounded-[3px] text-left text-device-foreground shadow-sm shadow-rack-slot/60 transition-[box-shadow,transform] hover:ring-2 hover:ring-primary/60 focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none',
                                    back && 'opacity-70',
                                    device.planned && !rack.planned && 'opacity-75',
                                    selected === device.id && 'ring-2 ring-primary',
                                    onMove && 'cursor-grab active:cursor-grabbing',
                                )}
                                data-slot="device"
                                data-kind={device.kind}
                                data-planned={device.planned || undefined}
                            >
                                <Faceplate device={device} back={back}>
                                    <KindStripe kind={device.kind} />
                                    <span className="flex min-w-0 shrink flex-col leading-tight @[12rem]:max-w-[45%]">
                                        <span className="truncate text-xs font-medium">
                                            {back ? `Back of ${device.name}` : device.name}
                                        </span>
                                        {!back && device.height > 1 && (
                                            <span className="truncate text-[10px] opacity-70">
                                                {[device.make, device.model].filter(Boolean).join(' ') ||
                                                    kindLabel(device.kind)}
                                            </span>
                                        )}
                                    </span>
                                    {device.planned && !rack.planned && !back && (
                                        <span className="shrink-0 rounded-full bg-primary/25 px-1.5 text-[9px] font-medium">
                                            Planned
                                        </span>
                                    )}
                                    {!back && count > 0 && (
                                        <span className="flex shrink-0 items-center gap-1 rounded-full bg-background/70 px-1.5 text-[10px] text-foreground">
                                            {down && <StatusDot status="down" className="size-1.5" />}
                                            {count}
                                        </span>
                                    )}
                                </Faceplate>
                            </button>
                        );
                    })}
                </div>
                <Rail units={units} />
            </div>
            <figcaption className="mt-2 flex items-baseline justify-between gap-2 text-xs text-muted-foreground">
                <span>
                    {face === 'front' ? 'Front' : 'Rear'} · {rack.units}U · {rack.width}-inch
                </span>
                {rack.planned && <span className="font-medium text-primary">Planned</span>}
            </figcaption>
        </figure>
    );
}

function Rail({ units }: { units: number[] }) {
    return (
        <div
            className="grid text-[9px] leading-none tabular-nums"
            style={{ gridTemplateRows: `repeat(${units.length}, ${UNIT}rem)` }}
        >
            {units.map((u) => (
                <span key={u} className="flex items-center justify-center opacity-70">
                    {u}
                </span>
            ))}
        </div>
    );
}

/** A thin coloured edge by kind, so switches, servers and power read apart at a glance. */
function KindStripe({ kind }: { kind: string }) {
    const color =
        {
            switch: 'bg-info',
            router: 'bg-info',
            firewall: 'bg-destructive',
            'access-point': 'bg-info',
            'patch-panel': 'bg-muted-foreground',
            kvm: 'bg-info',
            shelf: 'bg-muted-foreground',
            server: 'bg-primary',
            'mini-pc': 'bg-primary',
            sbc: 'bg-primary',
            storage: 'bg-success',
            ups: 'bg-warning',
            pdu: 'bg-warning',
        }[kind] ?? 'bg-muted-foreground';

    return <span aria-hidden className={cn('h-3/5 max-h-4 w-[3px] shrink-0 rounded-full', color)} />;
}

/** The unit under the pointer when something is dropped on a device, counted from its top. */
function unitAt(event: DragEvent, top: number, height: number): number {
    const box = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const fromTop = Math.floor(((event.clientY - box.top) / box.height) * height);

    return top - Math.min(height - 1, Math.max(0, fromTop));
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
