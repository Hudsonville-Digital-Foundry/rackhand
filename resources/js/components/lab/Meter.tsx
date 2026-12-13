import { cn } from '@/lib/utils';

/** A thin bar for how full something is, amber from 75% and red from 90%. Value is 0 to 1. */
export default function Meter({ label, value, detail }: { label: string; value: number; detail: string }) {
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
