import { cn } from '@/lib/utils';
import type { ServiceStatus } from '@/types';

const colors: Record<ServiceStatus, string> = {
    up: 'bg-success',
    down: 'bg-destructive',
    unknown: 'bg-muted-foreground/40',
};

const words: Record<ServiceStatus, string> = { up: 'Up', down: 'Down', unknown: 'Not checked' };

/** A service's last check as a coloured dot, with the word for screen readers. */
export default function StatusDot({ status, className }: { status: ServiceStatus; className?: string }) {
    return (
        <span className={cn('relative inline-flex size-2.5 shrink-0', className)} title={words[status]}>
            {status === 'down' && (
                <span className="absolute inline-flex size-full animate-ping rounded-full bg-destructive opacity-60" />
            )}
            <span className={cn('relative inline-flex size-2.5 rounded-full', colors[status])} />
            <span className="sr-only">{words[status]}</span>
        </span>
    );
}

export function statusWord(status: ServiceStatus): string {
    return words[status];
}
