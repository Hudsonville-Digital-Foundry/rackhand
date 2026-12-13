import { Play } from 'lucide-react';
import { useState } from 'react';

import { Badge, Button, Cell, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { ago } from '@/lib/format';
import { useSend } from '@/lib/send';

interface Backup {
    namespace: string;
    name: string;
    tag: string;
    schedule: string;
    suspended: boolean;
    last_success: string | null;
    last_run: string | null;
    last_result: '' | 'succeeded' | 'failed' | 'running';
    overdue: boolean;
}

interface List {
    selector: string;
    max_age_hours: number;
    backups: Backup[];
}

function state(b: Backup) {
    if (b.suspended) return <Badge variant="secondary">suspended</Badge>;
    if (b.last_result === 'failed') return <Badge variant="destructive">failed</Badge>;
    if (b.last_result === 'running') return <Badge variant="info">running</Badge>;
    if (b.overdue) return <Badge variant="warning">overdue</Badge>;
    if (b.last_result === 'succeeded' || b.last_success) return <Badge variant="success">ok</Badge>;

    return <Badge variant="secondary">not run yet</Badge>;
}

export default function Index({ list, problem }: { list: List; problem: string }) {
    const { errors, processing, send } = useSend();
    const [busy, setBusy] = useState('');
    const error = errors.backups ?? errors.name;
    const bad = list.backups.filter((b) => b.last_result === 'failed' || b.overdue).length;

    return (
        <AppLayout title="Backups">
            <PageHeader
                title="Backups"
                description={
                    problem
                        ? 'Rackhand reads backup CronJobs through the Kubernetes module.'
                        : `${list.backups.length} backup jobs · ${bad ? `${bad} need a look` : 'all current'} · overdue after ${list.max_age_hours} hours`
                }
            />

            {(problem || error) && (
                <div
                    role="alert"
                    className="mb-6 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
                >
                    {problem ? `Rackhand can't read the backup jobs: ${problem}.` : error}
                </div>
            )}

            {!problem && (
                <Panel title="Backup jobs" description={`CronJobs labelled ${list.selector}.`}>
                    <Table
                        headers={['Backup', 'State', 'Last success', 'Schedule', '']}
                        hideOnPhones={[4]}
                        empty="No CronJobs match the label selector."
                    >
                        {list.backups.map((b) => (
                            <tr
                                key={`${b.namespace}/${b.name}`}
                                data-slot="backup"
                                data-status={b.last_result || 'none'}
                            >
                                <Cell>
                                    <span className="font-medium">{b.tag}</span>
                                    <span className="block text-xs text-muted-foreground">
                                        {b.namespace}/{b.name}
                                    </span>
                                </Cell>
                                <Cell>{state(b)}</Cell>
                                <Cell className="text-sm whitespace-nowrap text-muted-foreground">
                                    {ago(b.last_success)}
                                </Cell>
                                <Cell className="font-mono text-xs text-muted-foreground">{b.schedule}</Cell>
                                <Cell className="text-right">
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        disabled={b.last_result === 'running' || (processing && busy === b.name)}
                                        onClick={() => {
                                            setBusy(b.name);
                                            send('post', '/backups/runs', { namespace: b.namespace, name: b.name });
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
            )}
        </AppLayout>
    );
}
