import { BellOff, ExternalLink } from 'lucide-react';
import { useState } from 'react';

import { Badge, Button, PageHeader, Panel } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { ago } from '@/lib/format';
import { useSend } from '@/lib/send';
import { cn } from '@/lib/utils';

interface Alert {
    fingerprint: string;
    name: string;
    severity: string;
    summary: string;
    description: string;
    labels: Record<string, string>;
    starts_at: string;
    source: string;
}

const durations = [
    { value: '1h', label: '1 hour' },
    { value: '4h', label: '4 hours' },
    { value: '1d', label: '1 day' },
    { value: '1w', label: '1 week' },
];

const hiddenLabels = new Set(['alertname', 'severity', 'prometheus']);

function severityVariant(severity: string) {
    if (severity === 'critical') return 'destructive';
    if (severity === 'warning') return 'warning';

    return 'info';
}

export default function Index({ alerts, problem }: { alerts: Alert[]; problem: string }) {
    const { errors, processing, send } = useSend();
    const [silencing, setSilencing] = useState<string | null>(null);
    const error = errors.alerts ?? errors.fingerprint ?? errors.duration;
    const critical = alerts.filter((a) => a.severity === 'critical').length;

    return (
        <AppLayout title="Alerts">
            <PageHeader
                title="Alerts"
                description={
                    problem
                        ? 'Rackhand reads what is firing from Alertmanager.'
                        : alerts.length === 0
                          ? 'Nothing is firing.'
                          : `${alerts.length} firing${critical ? `, ${critical} critical` : ''}. Silenced alerts are left out.`
                }
            />

            {(problem || error) && (
                <div
                    role="alert"
                    className="mb-6 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
                >
                    {problem
                        ? `Rackhand can't read Alertmanager: ${problem.replace(/\.$/, '')}. Check the address under Modules.`
                        : error}
                </div>
            )}

            {!problem && alerts.length === 0 && (
                <div className="rounded-lg border border-dashed px-6 py-12 text-center">
                    <p className="font-medium">All quiet</p>
                    <p className="mt-1 text-sm text-muted-foreground">When an alert fires it shows here and on Home.</p>
                </div>
            )}

            <div className="space-y-4">
                {alerts.map((alert) => (
                    <Panel
                        key={alert.fingerprint}
                        className={cn(alert.severity === 'critical' && 'border-destructive/40')}
                    >
                        <div data-slot="alert" data-severity={alert.severity}>
                            <div className="flex flex-wrap items-start justify-between gap-3">
                                <div className="min-w-0 flex-1 basis-64">
                                    <div className="flex flex-wrap items-center gap-2">
                                        <Badge variant={severityVariant(alert.severity)}>
                                            {alert.severity || 'none'}
                                        </Badge>
                                        <span className="font-medium">{alert.name}</span>
                                        <span className="text-xs text-muted-foreground">
                                            since {ago(alert.starts_at)}
                                        </span>
                                    </div>
                                    {alert.summary && <p className="mt-1.5 text-sm">{alert.summary}</p>}
                                    {alert.description && alert.description !== alert.summary && (
                                        <p className="mt-1 text-sm text-muted-foreground">{alert.description}</p>
                                    )}
                                    <div className="mt-2 flex flex-wrap gap-1.5">
                                        {Object.entries(alert.labels)
                                            .filter(([key]) => !hiddenLabels.has(key))
                                            .map(([key, value]) => (
                                                <span
                                                    key={key}
                                                    className="rounded bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground"
                                                >
                                                    {key}={value}
                                                </span>
                                            ))}
                                    </div>
                                </div>
                                {alert.source && (
                                    <a
                                        href={alert.source}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
                                    >
                                        Source <ExternalLink className="size-3" />
                                    </a>
                                )}
                            </div>
                            <div className="mt-3 flex flex-wrap items-center gap-1.5 border-t pt-3">
                                <span className="mr-1 inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                                    <BellOff className="size-3.5" /> Silence for
                                </span>
                                {durations.map((d) => (
                                    <Button
                                        key={d.value}
                                        variant="outline"
                                        size="sm"
                                        disabled={processing && silencing === alert.fingerprint}
                                        onClick={() => {
                                            setSilencing(alert.fingerprint);
                                            send('post', '/alerts/silences', {
                                                fingerprint: alert.fingerprint,
                                                duration: d.value,
                                                comment: '',
                                            });
                                        }}
                                    >
                                        {d.label}
                                    </Button>
                                ))}
                            </div>
                        </div>
                    </Panel>
                ))}
            </div>
        </AppLayout>
    );
}
