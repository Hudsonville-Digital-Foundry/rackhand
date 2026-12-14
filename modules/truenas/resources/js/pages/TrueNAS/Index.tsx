import { Link } from '@inertiajs/react';
import { Play, ScanSearch } from 'lucide-react';
import { useState } from 'react';

import Meter from '@/components/lab/Meter';
import { Badge, Button, Cell, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { ago, bytes, uptime } from '@/lib/format';
import { useSend } from '@/lib/send';

interface Scan {
    function: string;
    state: string;
    percentage: number;
    errors: number;
    start_time: string | null;
    end_time: string | null;
}

interface Pool {
    id: number;
    name: string;
    status: string;
    healthy: boolean;
    size: number;
    allocated: number;
    free: number;
    scan: Scan | null;
}

interface Task {
    id: number;
    state: string;
    enabled: boolean;
    last_run: string | null;
    error: string;
}

interface NAS {
    system: { hostname: string; version: string; uptime: number; device_id: number | null };
    pools: Pool[];
    snapshots: (Task & { dataset: string })[];
    replications: (Task & { name: string; last_snapshot: string })[];
    alerts: { level: string; text: string; at: string | null }[];
}

function stateBadge(state: string, enabled = true) {
    if (!enabled) return <Badge variant="secondary">off</Badge>;
    const variant =
        state === 'FINISHED'
            ? 'success'
            : state === 'ERROR'
              ? 'destructive'
              : state === 'RUNNING'
                ? 'info'
                : 'secondary';

    return <Badge variant={variant}>{(state || 'never run').toLowerCase()}</Badge>;
}

function scanText(scan: Scan | null): string {
    if (!scan || !scan.function) return 'Never scrubbed';
    const what = scan.function === 'RESILVER' ? 'Resilver' : 'Scrub';
    if (scan.state === 'SCANNING') return `${what} running, ${Math.floor(scan.percentage)}% done`;
    const errors = scan.errors > 0 ? `, ${scan.errors} errors` : ', no errors';

    return `Last ${what.toLowerCase()} ${ago(scan.end_time)}${scan.state === 'FINISHED' ? errors : ` (${scan.state.toLowerCase()})`}`;
}

const alertVariant: Record<string, 'destructive' | 'warning' | 'info'> = {
    CRITICAL: 'destructive',
    ALERT: 'destructive',
    EMERGENCY: 'destructive',
    ERROR: 'destructive',
    WARNING: 'warning',
};

export default function Index({ nas, problem }: { nas: NAS; problem: string }) {
    const { errors, processing, send } = useSend();
    const [busy, setBusy] = useState('');
    const error = errors.truenas ?? errors.pool ?? errors.replication;

    const scrub = (pool: Pool) => {
        if (!window.confirm(`Scrub ${pool.name} now? It slows the pool while it runs, which can take hours.`)) return;
        setBusy(`pool-${pool.name}`);
        send('post', '/truenas/scrubs', { pool: pool.name });
    };

    return (
        <AppLayout title="TrueNAS" wide>
            <PageHeader
                title="TrueNAS"
                description={
                    problem ? (
                        'Rackhand reads TrueNAS through its API.'
                    ) : (
                        <>
                            {nas.system.hostname} · {nas.system.version} · up {uptime(nas.system.uptime)}
                            {nas.system.device_id && (
                                <>
                                    {' · '}
                                    <Link href="/devices" className="hover:underline">
                                        in the rack plan
                                    </Link>
                                </>
                            )}
                        </>
                    )
                }
            />

            {(problem || error) && (
                <div
                    role="alert"
                    className="mb-6 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
                >
                    {problem
                        ? `Rackhand can't read TrueNAS: ${problem.replace(/\.$/, '')}. Check the address and API key under Modules.`
                        : error}
                </div>
            )}

            {!problem && (
                <div className="space-y-6">
                    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                        {nas.pools.map((pool) => {
                            const scrubbing = pool.scan?.function === 'SCRUB' && pool.scan.state === 'SCANNING';

                            return (
                                <div
                                    key={pool.name}
                                    data-slot="pool"
                                    data-status={pool.healthy ? 'healthy' : 'unhealthy'}
                                    className="rounded-lg border bg-card p-4"
                                >
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="font-medium">{pool.name}</span>
                                        <Badge variant={pool.healthy ? 'success' : 'destructive'}>
                                            {pool.status.toLowerCase()}
                                        </Badge>
                                    </div>
                                    <div className="mt-3">
                                        <Meter
                                            label="Used"
                                            value={pool.size ? pool.allocated / pool.size : 0}
                                            detail={`${bytes(pool.allocated)} of ${bytes(pool.size)}, ${bytes(pool.free)} free`}
                                        />
                                    </div>
                                    <div className="mt-3 flex items-center justify-between gap-2">
                                        <span className="text-xs text-muted-foreground">{scanText(pool.scan)}</span>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            disabled={scrubbing || (processing && busy === `pool-${pool.name}`)}
                                            onClick={() => scrub(pool)}
                                        >
                                            <ScanSearch /> Scrub
                                        </Button>
                                    </div>
                                </div>
                            );
                        })}
                        {nas.pools.length === 0 && <p className="text-sm text-muted-foreground">No pools yet.</p>}
                    </div>

                    {nas.alerts.length > 0 && (
                        <Panel
                            title="TrueNAS alerts"
                            description="What TrueNAS itself is warning about. Dismiss them in TrueNAS."
                        >
                            <ul className="space-y-2">
                                {nas.alerts.map((alert, i) => (
                                    <li key={i} className="flex flex-wrap items-baseline gap-2 text-sm">
                                        <Badge variant={alertVariant[alert.level] ?? 'info'}>
                                            {alert.level.toLowerCase()}
                                        </Badge>
                                        <span className="min-w-0 flex-1">{alert.text}</span>
                                        {alert.at && (
                                            <span className="text-xs text-muted-foreground">{ago(alert.at)}</span>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        </Panel>
                    )}

                    <div className="grid gap-6 xl:grid-cols-2">
                        <Panel title="Replication" description="Copies of datasets sent to another system.">
                            <Table
                                headers={['Task', 'State', 'Last run', '']}
                                hideOnPhones={[3]}
                                empty="No replication tasks."
                            >
                                {nas.replications.map((task) => (
                                    <tr key={task.id}>
                                        <Cell>
                                            <span className="font-medium">{task.name}</span>
                                            {task.error && (
                                                <span className="block text-xs text-destructive">{task.error}</span>
                                            )}
                                        </Cell>
                                        <Cell>{stateBadge(task.state, task.enabled)}</Cell>
                                        <Cell className="text-sm whitespace-nowrap text-muted-foreground">
                                            {ago(task.last_run)}
                                        </Cell>
                                        <Cell className="text-right">
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                disabled={
                                                    task.state === 'RUNNING' ||
                                                    (processing && busy === `rep-${task.id}`)
                                                }
                                                onClick={() => {
                                                    setBusy(`rep-${task.id}`);
                                                    send('post', '/truenas/replications', { replication: task.id });
                                                }}
                                            >
                                                <Play />
                                                <span className="max-md:sr-only">Run now</span>
                                            </Button>
                                        </Cell>
                                    </tr>
                                ))}
                            </Table>
                        </Panel>
                        <Panel title="Snapshots" description="Periodic snapshot tasks and how their last run went.">
                            <Table headers={['Dataset', 'State', 'Last run']} empty="No snapshot tasks.">
                                {nas.snapshots.map((task) => (
                                    <tr key={task.id}>
                                        <Cell>
                                            <span className="font-mono text-xs">{task.dataset}</span>
                                            {task.error && (
                                                <span className="block text-xs text-destructive">{task.error}</span>
                                            )}
                                        </Cell>
                                        <Cell>{stateBadge(task.state, task.enabled)}</Cell>
                                        <Cell className="text-sm whitespace-nowrap text-muted-foreground">
                                            {ago(task.last_run)}
                                        </Cell>
                                    </tr>
                                ))}
                            </Table>
                        </Panel>
                    </div>
                </div>
            )}
        </AppLayout>
    );
}
