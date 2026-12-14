import { Minus, Plus } from 'lucide-react';
import { useEffect, useRef, useState, type ReactNode } from 'react';

import { cn } from '@/lib/utils';

export const zooms = [0.4, 0.5, 0.6, 0.75, 0.9, 1, 1.15, 1.35, 1.6];

/** Phones keep their own zoom, starting small enough that a whole rack fits across the screen. */
function zoomKey(): { key: string; start: number } {
    const phone = window.matchMedia('(max-width: 639px)').matches;

    return phone ? { key: 'rackhand.zoom.phone', start: 0.4 } : { key: 'rackhand.zoom', start: 1 };
}

/** The zoom, kept between visits. */
export function useZoom(): [number, (next: number) => void] {
    const [zoom, setZoom] = useState(() => {
        if (typeof window === 'undefined') return 1;
        const { key, start } = zoomKey();
        const saved = Number(window.localStorage.getItem(key));
        return zooms.includes(saved) ? saved : start;
    });
    const set = (next: number) => {
        setZoom(next);
        window.localStorage.setItem(zoomKey().key, String(next));
    };

    return [zoom, set];
}

export function ZoomControl({ zoom, onZoom }: { zoom: number; onZoom: (next: number) => void }) {
    const at = zooms.indexOf(zoom);

    return (
        <div className="inline-flex items-center rounded-md border bg-card p-0.5" role="group" aria-label="Zoom">
            <button
                type="button"
                className="rounded p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground disabled:opacity-40"
                aria-label="Zoom out"
                disabled={at <= 0}
                onClick={() => onZoom(zooms[Math.max(0, at - 1)])}
            >
                <Minus className="size-3.5" />
            </button>
            <button
                type="button"
                className="min-w-12 rounded px-1.5 py-1 text-xs tabular-nums hover:bg-accent"
                onClick={() => onZoom(1)}
                title="Back to 100%"
            >
                {Math.round(zoom * 100)}%
            </button>
            <button
                type="button"
                className="rounded p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground disabled:opacity-40"
                aria-label="Zoom in"
                disabled={at >= zooms.length - 1}
                onClick={() => onZoom(zooms[Math.min(zooms.length - 1, at + 1)])}
            >
                <Plus className="size-3.5" />
            </button>
        </div>
    );
}

/**
 * The drawing area: a calm dotted surface that scrolls both ways. Drag the empty surface to pan,
 * and hold Ctrl or Command while scrolling to zoom.
 */
export function Workspace({
    children,
    zoom,
    onZoom,
    className,
}: {
    children: ReactNode;
    zoom: number;
    onZoom: (next: number) => void;
    className?: string;
}) {
    const ref = useRef<HTMLDivElement>(null);
    const pan = useRef<{ x: number; y: number; left: number; top: number } | null>(null);
    const [panning, setPanning] = useState(false);

    useEffect(() => {
        const el = ref.current;
        if (!el) return;
        const wheel = (event: WheelEvent) => {
            if (!event.ctrlKey && !event.metaKey) return;
            event.preventDefault();
            const at = zooms.indexOf(zoom);
            const next = event.deltaY < 0 ? Math.min(zooms.length - 1, at + 1) : Math.max(0, at - 1);
            if (next !== at) onZoom(zooms[next]);
        };
        el.addEventListener('wheel', wheel, { passive: false });

        return () => el.removeEventListener('wheel', wheel);
    }, [zoom, onZoom]);

    return (
        <div
            ref={ref}
            data-slot="workspace"
            className={cn(
                'relative overflow-auto rounded-xl border bg-workspace',
                panning ? 'cursor-grabbing' : 'cursor-grab',
                className,
            )}
            style={{
                backgroundImage: 'radial-gradient(var(--workspace-dot) 1px, transparent 1px)',
                backgroundSize: '18px 18px',
            }}
            onPointerDown={(event) => {
                const target = event.target as HTMLElement;
                if (
                    event.button !== 0 ||
                    target.closest('button, a, input, select, [role="button"], [draggable="true"], [data-no-pan]')
                )
                    return;
                pan.current = {
                    x: event.clientX,
                    y: event.clientY,
                    left: ref.current!.scrollLeft,
                    top: ref.current!.scrollTop,
                };
                setPanning(true);
                (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
            }}
            onPointerMove={(event) => {
                if (!pan.current) return;
                ref.current!.scrollLeft = pan.current.left - (event.clientX - pan.current.x);
                ref.current!.scrollTop = pan.current.top - (event.clientY - pan.current.y);
            }}
            onPointerUp={() => {
                pan.current = null;
                setPanning(false);
            }}
            onPointerCancel={() => {
                pan.current = null;
                setPanning(false);
            }}
        >
            {children}
        </div>
    );
}
