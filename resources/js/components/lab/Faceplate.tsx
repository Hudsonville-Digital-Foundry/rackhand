import type { CSSProperties, ReactNode } from 'react';

import { cn } from '@/lib/utils';
import type { Device } from '@/types';

/**
 * The front (or back) of a device drawn roughly as it looks on the rails: ears with screws, then
 * drive bays for servers and storage, ports for switches and patch panels, a display and grille for
 * a UPS, a tray for a shelf. Close enough to picture the plan; no logos, and only theme tokens.
 */
export default function Faceplate({ device, back, children }: { device: Device; back: boolean; children: ReactNode }) {
    if (device.kind === 'shelf' && !back) {
        return (
            <div className="relative flex h-full w-full items-stretch" data-plate="shelf">
                <Ear height={device.height} />
                <div className="relative flex min-w-0 flex-1 items-end">
                    <div className="absolute inset-x-0 bottom-0 h-1.5 rounded-b-[2px] border-t border-device-foreground/15 bg-device" />
                    <div className="absolute right-2 bottom-1.5 hidden h-3/5 w-2/5 items-end justify-end rounded-t-[3px] border-t border-device-foreground/10 bg-device-edge p-1 @[12rem]:flex">
                        <span className="size-[3px] rounded-full bg-success/80" />
                    </div>
                    <div className="relative mb-1.5 flex w-full min-w-0 items-center gap-1.5 self-stretch px-1.5">
                        {children}
                    </div>
                </div>
                <Ear height={device.height} />
            </div>
        );
    }

    return (
        <div
            className="flex h-full w-full items-stretch rounded-[2px] border-t border-device-foreground/10 bg-device"
            data-plate={back ? 'rear' : device.kind}
        >
            <Ear height={device.height} />
            <div className="flex min-w-0 flex-1 items-center gap-1.5 px-1.5">
                {children}
                <div className="hidden h-full min-w-0 flex-1 items-center justify-end py-[3px] @[12rem]:flex">
                    {back ? <Rear device={device} /> : <Front device={device} />}
                </div>
            </div>
            <Ear height={device.height} />
        </div>
    );
}

/** A rack ear: a narrow strip at each end with a screw per unit. */
function Ear({ height }: { height: number }) {
    return (
        <span aria-hidden className="flex w-[7px] shrink-0 flex-col items-center justify-around bg-device-edge">
            {Array.from({ length: height }, (_, i) => (
                <span key={i} className="size-[3px] rounded-full bg-device-detail" />
            ))}
        </span>
    );
}

function Front({ device }: { device: Device }) {
    const h = device.height;

    switch (device.kind) {
        case 'server':
        case 'mini-pc':
            return (
                <>
                    <Vents className="mr-1.5 w-4" />
                    <Bays columns={h >= 2 ? 8 : 4} rows={h >= 4 ? 2 : 1} slim />
                    <Led />
                </>
            );
        case 'storage':
            return (
                <>
                    <Bays columns={4} rows={Math.max(1, h >= 3 ? h - 1 : h)} />
                    <Led />
                </>
            );
        case 'switch':
        case 'patch-panel':
            return (
                <Ports count={device.ports || 24} rows={h >= 2 ? 4 : 2} uplinks={device.kind === 'switch' ? 2 : 0} />
            );
        case 'router':
        case 'firewall':
            return (
                <>
                    <Ports count={device.ports || 8} rows={1} uplinks={2} />
                    <Led />
                </>
            );
        case 'ups':
            return (
                <>
                    <Vents className="mr-2 flex-1" />
                    <span className="mr-1.5 h-full max-h-4 w-7 shrink-0 rounded-[2px] border border-device-detail bg-info/35" />
                    <span className="flex shrink-0 gap-[3px]">
                        <Dot />
                        <Dot />
                        <Dot />
                    </span>
                </>
            );
        case 'pdu':
            return <Outlets count={Math.max(8, device.ports)} />;
        case 'kvm':
            return device.full_depth ? <Handle /> : <Ports count={device.ports || 8} rows={1} uplinks={0} />;
        case 'cable-manager':
            return <Brush />;
        case 'blank':
            return <Vents className="flex-1 opacity-60" />;
        default:
            return (
                <>
                    <Vents className="w-10" />
                    <Led />
                </>
            );
    }
}

/** The back of a full-depth device: a grille and, for servers and storage, a pair of power supplies. */
function Rear({ device }: { device: Device }) {
    const psus = ['server', 'storage', 'mini-pc'].includes(device.kind);

    return (
        <>
            <Vents className="flex-1" />
            {psus && (
                <span className="ml-1.5 flex h-full max-h-6 shrink-0 gap-[3px]">
                    <span className="w-6 rounded-[2px] bg-device-detail" />
                    <span className="w-6 rounded-[2px] bg-device-detail" />
                </span>
            )}
        </>
    );
}

/** Vertical slots, like the grille on a UPS or the blank part of a server's face. */
function Vents({ className }: { className?: string }) {
    const style: CSSProperties = {
        backgroundImage: 'repeating-linear-gradient(90deg, var(--device-detail) 0 2px, transparent 2px 5px)',
    };

    return (
        <span aria-hidden className={cn('h-full max-h-8 min-w-0 rounded-[1px] opacity-80', className)} style={style} />
    );
}

/** A row or grid of drive bays, each with its activity light. Slim bays are 2.5-inch, on their side. */
function Bays({ columns, rows, slim }: { columns: number; rows: number; slim?: boolean }) {
    return (
        <span
            aria-hidden
            className={cn('grid h-full min-w-0 gap-[2px]', slim ? 'w-[45%]' : 'w-[62%]')}
            style={{
                gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))`,
                gridTemplateRows: `repeat(${rows}, minmax(0, 1fr))`,
            }}
        >
            {Array.from({ length: columns * rows }, (_, i) => (
                <span
                    key={i}
                    className={cn(
                        'relative rounded-[1px] border border-device-edge bg-device-detail',
                        !slim && 'border-t-2 border-t-device-edge',
                    )}
                >
                    <span className="absolute right-[2px] bottom-[2px] size-[2px] rounded-full bg-success/80" />
                </span>
            ))}
        </span>
    );
}

/** Network ports in rows, with a pair of wider uplink cages at the end when the device has them. */
function Ports({ count, rows, uplinks }: { count: number; rows: number; uplinks: number }) {
    const columns = Math.min(24, Math.ceil(count / rows));

    return (
        <span aria-hidden className="flex h-full min-w-0 items-center gap-1.5">
            <span
                className="grid h-full min-w-0 gap-[2px]"
                style={{
                    gridTemplateColumns: `repeat(${columns}, minmax(0, 5px))`,
                    gridTemplateRows: `repeat(${Math.min(rows, 2)}, minmax(0, 1fr))`,
                    gridAutoFlow: 'column',
                }}
            >
                {Array.from({ length: columns * Math.min(rows, 2) }, (_, i) => (
                    <span key={i} className="rounded-[1px] border-t border-t-success/60 bg-device-detail" />
                ))}
            </span>
            {uplinks > 0 && (
                <span className="flex h-full shrink-0 flex-col justify-center gap-[2px]">
                    {Array.from({ length: uplinks }, (_, i) => (
                        <span key={i} className="h-1 w-2.5 rounded-[1px] bg-device-detail" />
                    ))}
                </span>
            )}
        </span>
    );
}

function Outlets({ count }: { count: number }) {
    return (
        <span aria-hidden className="flex h-full min-w-0 items-center gap-[3px]">
            {Array.from({ length: Math.min(12, count) }, (_, i) => (
                <span key={i} className="h-full max-h-3 w-2 rounded-[2px] bg-device-detail" />
            ))}
        </span>
    );
}

/** The pull handle of a slide-out console. */
function Handle() {
    return (
        <span aria-hidden className="flex h-full w-3/5 items-center">
            <span className="h-1.5 w-full rounded-full border border-device-detail bg-device-edge" />
        </span>
    );
}

/** A brush panel: a slot with bristles across it. */
function Brush() {
    const style: CSSProperties = {
        backgroundImage: 'repeating-linear-gradient(90deg, var(--device-edge) 0 1px, transparent 1px 3px)',
    };

    return (
        <span aria-hidden className="flex h-full w-full items-center">
            <span className="h-2 w-full rounded-full bg-device-detail" style={style} />
        </span>
    );
}

function Led() {
    return <span aria-hidden className="ml-1.5 size-[4px] shrink-0 rounded-full bg-success" />;
}

function Dot() {
    return <span aria-hidden className="size-[5px] rounded-full border border-device-detail bg-device-edge" />;
}
