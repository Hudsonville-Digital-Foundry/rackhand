import { useLayoutEffect, useRef, useState } from 'react';

import { kindLabel, unitRange } from '@/lib/format';
import { cn } from '@/lib/utils';
import { cableColor, portKindLabels } from '@/lib/wiring';
import type { Cable, Device, Port, Rack } from '@/types';

type Row = { key: string; name: string; kind: string | null; cable: Cable | null; port: Port | null };
type Line = { cable: Cable; d: string; color: string; mid: { x: number; y: number } };

/**
 * The wiring diagram: every device as a card in its rack's column, top down, with its ports, and
 * every cable drawn between the ports it joins in its own color. Planned cables are dashed.
 */
export default function WiringDiagram({
    racks,
    devices,
    ports,
    cables,
    showFree,
    selected,
    onSelect,
    onCable,
    onConnect,
}: {
    racks: Rack[];
    devices: Device[];
    ports: Port[];
    cables: Cable[];
    showFree: boolean;
    selected: number | null;
    onSelect: (device: Device) => void;
    onCable: (cable: Cable) => void;
    onConnect: (device: Device, port: string) => void;
}) {
    const box = useRef<HTMLDivElement>(null);
    const [lines, setLines] = useState<Line[]>([]);
    const [size, setSize] = useState({ w: 0, h: 0 });
    const [hover, setHover] = useState<{ cable?: number; device?: number } | null>(null);

    const columns: { title: string; sub: string; devices: Device[] }[] = racks.map((rack) => ({
        title: rack.name,
        sub: `${rack.units}U${rack.planned ? ', planned' : ''}`,
        devices: devices
            .filter((d) => d.rack_id === rack.id && d.position !== null)
            .sort((a, b) => b.position! - a.position!),
    }));
    const loose = devices.filter(
        (d) => d.position === null && (d.rack_id === null || racks.some((r) => r.id === d.rack_id)),
    );
    if (loose.length > 0) columns.push({ title: 'Off the rails', sub: `${loose.length} devices`, devices: loose });
    const column = new Map<number, number>();
    columns.forEach((c, i) => c.devices.forEach((d) => column.set(d.id, i)));
    const shown = cables.filter((c) => column.has(c.from_device_id) && column.has(c.to_device_id));

    const rowsFor = (device: Device): Row[] => {
        const own = ports.filter((p) => p.device_id === device.id).sort((a, b) => a.position - b.position);
        const ends = shown.filter((c) => c.from_device_id === device.id || c.to_device_id === device.id);
        const portOf = (c: Cable) => (c.from_device_id === device.id ? c.from_port : c.to_port);
        const rows: Row[] = own
            .map((port) => ({
                key: `${device.id}:${port.name}`,
                name: port.name,
                kind: port.kind,
                port,
                cable: ends.find((c) => portOf(c) === port.name) ?? null,
            }))
            .filter((row) => showFree || row.cable);
        ends.filter((c) => !own.some((p) => p.name === portOf(c))).forEach((c) =>
            rows.push({ key: `${device.id}:#${c.id}`, name: portOf(c) ?? 'No port', kind: null, port: null, cable: c }),
        );

        return rows;
    };

    const anchorOf = (cable: Cable, device: number) => {
        const port = cable.from_device_id === device ? cable.from_port : cable.to_port;
        const recorded = ports.some((p) => p.device_id === device && p.name === port);

        return recorded ? `${device}:${port}` : `${device}:#${cable.id}`;
    };

    useLayoutEffect(() => {
        const root = box.current;
        if (!root) return;
        const measure = () => {
            const origin = root.getBoundingClientRect();
            const rectOf = (key: string) => {
                const el = root.querySelector<HTMLElement>(`[data-anchor="${CSS.escape(key)}"]`);
                if (!el) return null;
                const r = el.getBoundingClientRect();
                return {
                    left: r.left - origin.left,
                    right: r.right - origin.left,
                    y: r.top - origin.top + r.height / 2,
                };
            };
            const loops = new Map<number, number>();
            const next: Line[] = [];
            shown.forEach((cable) => {
                const a = rectOf(anchorOf(cable, cable.from_device_id));
                const b = rectOf(anchorOf(cable, cable.to_device_id));
                if (!a || !b) return;
                const ca = column.get(cable.from_device_id)!;
                const cb = column.get(cable.to_device_id)!;
                const color = cableColor(cable);
                if (ca === cb) {
                    const n = (loops.get(ca) ?? 0) + 1;
                    loops.set(ca, n);
                    const x = Math.max(a.right, b.right) + 18 + (n % 8) * 9;
                    next.push({
                        cable,
                        color,
                        d: `M${a.right} ${a.y} C${x} ${a.y}, ${x} ${b.y}, ${b.right} ${b.y}`,
                        mid: { x: x - 2, y: (a.y + b.y) / 2 },
                    });
                    return;
                }
                const [from, to] = ca < cb ? [a, b] : [b, a];
                const x1 = from.right;
                const x2 = to.left;
                const dx = Math.max(40, (x2 - x1) / 2);
                next.push({
                    cable,
                    color,
                    d: `M${x1} ${from.y} C${x1 + dx} ${from.y}, ${x2 - dx} ${to.y}, ${x2} ${to.y}`,
                    mid: { x: (x1 + x2) / 2, y: (from.y + to.y) / 2 },
                });
            });
            setLines(next);
            setSize({ w: root.scrollWidth, h: root.scrollHeight });
        };
        measure();
        const observer = new ResizeObserver(measure);
        observer.observe(root);

        return () => observer.disconnect();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [devices, ports, cables, racks, showFree]);

    const lit = (cable: Cable) =>
        !hover ||
        hover.cable === cable.id ||
        (hover.device !== undefined && (cable.from_device_id === hover.device || cable.to_device_id === hover.device));

    if (columns.every((c) => c.devices.length === 0)) {
        return <p className="p-10 text-sm text-muted-foreground">Add devices to a rack to see their wiring here.</p>;
    }

    return (
        <div ref={box} className="relative inline-flex min-w-full items-start gap-24 p-8" data-slot="wiring">
            <svg className="pointer-events-none absolute inset-0 z-10" width={size.w} height={size.h} aria-hidden>
                {lines.map((line) => (
                    <g key={line.cable.id} opacity={lit(line.cable) ? 1 : 0.15} className="transition-opacity">
                        <path d={line.d} fill="none" stroke="var(--workspace)" strokeWidth={7} strokeLinecap="round" />
                        <path
                            d={line.d}
                            fill="none"
                            stroke="#000"
                            strokeOpacity={0.28}
                            strokeWidth={4.2}
                            strokeLinecap="round"
                        />
                        <path
                            d={line.d}
                            fill="none"
                            stroke={line.color}
                            strokeWidth={line.cable.kind === 'fiber' || line.cable.kind === 'dac' ? 3.2 : 2.4}
                            strokeLinecap="round"
                            strokeDasharray={line.cable.planned ? '7 5' : undefined}
                        />
                        <path
                            d={line.d}
                            fill="none"
                            stroke="transparent"
                            strokeWidth={12}
                            className="pointer-events-auto cursor-pointer"
                            onMouseEnter={() => setHover({ cable: line.cable.id })}
                            onMouseLeave={() => setHover(null)}
                            onClick={() => onCable(line.cable)}
                        >
                            <title>
                                {[
                                    kindLabel(line.cable.kind),
                                    line.cable.color,
                                    line.cable.label,
                                    line.cable.planned ? 'planned' : null,
                                ]
                                    .filter(Boolean)
                                    .join(', ')}
                            </title>
                        </path>
                    </g>
                ))}
            </svg>
            {columns.map((col) => (
                <section key={col.title} className="w-64 shrink-0 space-y-3" aria-label={col.title} data-no-pan>
                    <header className="px-1">
                        <h3 className="font-heading text-sm font-semibold">{col.title}</h3>
                        <p className="text-xs text-muted-foreground">{col.sub}</p>
                    </header>
                    {col.devices.map((device) => {
                        const rows = rowsFor(device);
                        return (
                            <article
                                key={device.id}
                                className={cn(
                                    'relative z-20 overflow-hidden rounded-lg border bg-card shadow-sm transition-shadow',
                                    selected === device.id &&
                                        'border-primary/50 ring-2 ring-primary/35 shadow-[0_0_0_5px] shadow-primary/10',
                                )}
                                onMouseEnter={() => setHover({ device: device.id })}
                                onMouseLeave={() => setHover(null)}
                                data-slot="wiring-device"
                            >
                                <button
                                    type="button"
                                    onClick={() => onSelect(device)}
                                    className="flex w-full items-baseline justify-between gap-2 border-b bg-muted/40 px-3 py-2 text-left hover:bg-accent"
                                >
                                    <span className="truncate text-sm font-medium">{device.name}</span>
                                    <span className="shrink-0 text-[11px] text-muted-foreground">
                                        {device.position !== null
                                            ? unitRange(device.position, device.height)
                                            : kindLabel(device.kind)}
                                        {device.planned && ', planned'}
                                    </span>
                                </button>
                                {rows.length === 0 ? (
                                    <p className="px-3 py-2 text-xs text-muted-foreground">
                                        {device.ports > 0 ? 'Nothing plugged in' : 'No ports recorded'}
                                    </p>
                                ) : (
                                    <ul className="py-1 text-xs">
                                        {rows.map((row) => {
                                            const other = row.cable
                                                ? devices.find(
                                                      (d) =>
                                                          d.id ===
                                                          (row.cable!.from_device_id === device.id
                                                              ? row.cable!.to_device_id
                                                              : row.cable!.from_device_id),
                                                  )
                                                : null;
                                            return (
                                                <li key={row.key}>
                                                    <button
                                                        type="button"
                                                        data-anchor={row.key}
                                                        onClick={() =>
                                                            row.cable ? onCable(row.cable) : onConnect(device, row.name)
                                                        }
                                                        className="flex w-full items-center gap-2 px-3 py-[3px] text-left hover:bg-accent"
                                                    >
                                                        <span
                                                            className={cn(
                                                                'size-2 shrink-0 rounded-full border',
                                                                !row.cable && 'border-muted-foreground/50',
                                                            )}
                                                            style={
                                                                row.cable
                                                                    ? {
                                                                          background: cableColor(row.cable),
                                                                          borderColor: cableColor(row.cable),
                                                                      }
                                                                    : undefined
                                                            }
                                                        />
                                                        <span className="w-14 shrink-0 truncate font-mono">
                                                            {row.name}
                                                        </span>
                                                        <span className="min-w-0 flex-1 truncate text-muted-foreground">
                                                            {other
                                                                ? `${other.name} ${(row.cable!.from_device_id === device.id ? row.cable!.to_port : row.cable!.from_port) ?? ''}`
                                                                : row.kind
                                                                  ? (portKindLabels[row.kind] ?? row.kind)
                                                                  : ''}
                                                        </span>
                                                    </button>
                                                </li>
                                            );
                                        })}
                                    </ul>
                                )}
                            </article>
                        );
                    })}
                </section>
            ))}
        </div>
    );
}
