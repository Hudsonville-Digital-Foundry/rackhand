import { Link } from '@inertiajs/react';
import { RefreshCw, RotateCcw } from 'lucide-react';
import { useState } from 'react';

import { Badge, Button, Cell, Checkbox, Input, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { ago } from '@/lib/format';
import { useSend } from '@/lib/send';

interface Node {
    name: string;
    ready: boolean;
    schedulable: boolean;
    roles: string[];
    address: string;
    kubelet: string;
    talos: string;
    os: string;
    pressure: string[];
    device_id: number | null;
}

interface Workload {
    kind: string;
    namespace: string;
    name: string;
    desired: number;
    ready: number;
    updated: number;
}

interface Flux {
    kind: string;
    namespace: string;
    name: string;
    ready: boolean;
    suspended: boolean;
    reason: string;
    message: string;
    revision: string;
    since: string;
}

interface Cluster {
    version: string;
    nodes: Node[];
    workloads: Workload[];
    flux: Flux[];
    has_flux: boolean;
}

const healthy = (w: Workload) => w.ready >= w.desired;

function shortRevision(revision: string): string {
    const [ref, sha] = revision.split('@sha1:');
    return sha ? `${ref.replace(/^refs\/heads\//, '')}@${sha.slice(0, 7)}` : revision;
}

function fluxBadge(f: Flux) {
    if (f.suspended) return <Badge variant="secondary">suspended</Badge>;
    if (f.ready) return <Badge variant="success">ready</Badge>;
    if (f.reason === 'Progressing' || f.reason === 'DependencyNotReady')
        return <Badge variant="info">{f.reason === 'Progressing' ? 'applying' : 'waiting'}</Badge>;

    return <Badge variant="destructive">failed</Badge>;
}

export default function Index({ cluster, problem }: { cluster: Cluster; problem: string }) {
    const { errors, processing, send } = useSend();
    const [busy, setBusy] = useState('');
    const [query, setQuery] = useState('');
    const [onlyProblems, setOnlyProblems] = useState(true);
    const error = errors.kubernetes ?? errors.name ?? errors.kind;
    const needle = query.trim().toLowerCase();
    const matches = (namespace: string, name: string) =>
        !needle || `${namespace}/${name}`.toLowerCase().includes(needle);
    const talos = [...new Set(cluster.nodes.map((n) => n.talos).filter(Boolean))];
    const flux = cluster.flux
        .filter((f) => matches(f.namespace, f.name) && (!onlyProblems || !f.ready))
        .sort((a, b) => Number(a.ready) - Number(b.ready));
    const workloads = cluster.workloads.filter((w) => matches(w.namespace, w.name) && (!onlyProblems || !healthy(w)));
    const unhealthy = cluster.workloads.filter((w) => !healthy(w)).length;
    const failing = cluster.flux.filter((f) => !f.ready && !f.suspended).length;

    const act = (url: string, kind: string, namespace: string, name: string, confirm?: string) => {
        if (confirm && !window.confirm(confirm)) return;
        setBusy(`${kind}/${namespace}/${name}`);
        send('post', url, { kind, namespace, name });
    };
    const isBusy = (kind: string, namespace: string, name: string) =>
        processing && busy === `${kind}/${namespace}/${name}`;

    return (
        <AppLayout title="Kubernetes" wide>
            <PageHeader
                title="Kubernetes"
                description={
                    problem
                        ? 'Rackhand reads the cluster through the Kubernetes API.'
                        : `${cluster.version} · ${cluster.nodes.length} nodes${talos.length ? ` · Talos ${talos.join(' and ')}` : ''} · ${cluster.workloads.length - unhealthy} of ${cluster.workloads.length} workloads ready${cluster.has_flux ? ` · ${failing ? `${failing} Flux failing` : 'Flux all applied'}` : ''}`
                }
            />

            {(problem || error) && (
                <div
                    role="alert"
                    className="mb-6 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
                >
                    {problem
                        ? `Rackhand can't read Kubernetes: ${problem.replace(/\.$/, '')}. Check the module under Modules.`
                        : error}
                </div>
            )}

            {!problem && (
                <div className="space-y-6">
                    {talos.length > 1 && (
                        <div className="rounded-lg border border-warning/30 bg-warning/10 px-4 py-3 text-sm text-warning">
                            Nodes run different Talos versions ({talos.join(', ')}). An upgrade may be half done.
                        </div>
                    )}

                    <Panel title="Nodes">
                        <Table
                            headers={['Node', 'Roles', 'State', 'Talos', 'Kubernetes', 'Address']}
                            hideOnPhones={[2, 5, 6]}
                        >
                            {cluster.nodes.map((n) => (
                                <tr key={n.name} data-slot="node" data-status={n.ready ? 'ready' : 'not-ready'}>
                                    <Cell>
                                        <span className="font-medium">{n.name}</span>
                                        {n.device_id && (
                                            <Link
                                                href="/devices"
                                                className="ml-2 text-xs text-muted-foreground hover:underline"
                                            >
                                                rack plan
                                            </Link>
                                        )}
                                    </Cell>
                                    <Cell className="text-sm text-muted-foreground">
                                        {n.roles.join(', ') || 'worker'}
                                    </Cell>
                                    <Cell>
                                        <Badge variant={n.ready ? 'success' : 'destructive'}>
                                            {n.ready ? 'ready' : 'not ready'}
                                        </Badge>
                                        {!n.schedulable && (
                                            <Badge variant="warning" className="ml-1.5">
                                                cordoned
                                            </Badge>
                                        )}
                                        {n.pressure.map((p) => (
                                            <Badge key={p} variant="warning" className="ml-1.5">
                                                {p.toLowerCase()} pressure
                                            </Badge>
                                        ))}
                                    </Cell>
                                    <Cell className="font-mono text-xs">
                                        {n.talos || <span className="text-muted-foreground">{n.os}</span>}
                                    </Cell>
                                    <Cell className="font-mono text-xs">{n.kubelet}</Cell>
                                    <Cell className="font-mono text-xs text-muted-foreground">{n.address}</Cell>
                                </tr>
                            ))}
                        </Table>
                    </Panel>

                    <div className="flex flex-wrap items-center gap-4">
                        <Input
                            value={query}
                            onChange={(e) => setQuery(e.target.value)}
                            placeholder="Filter by namespace or name"
                            className="max-w-sm"
                            aria-label="Filter Flux and workloads"
                        />
                        <label className="flex items-center gap-2 text-sm">
                            <Checkbox checked={onlyProblems} onChange={(e) => setOnlyProblems(e.target.checked)} />
                            Only what isn't ready
                        </label>
                    </div>

                    {cluster.has_flux && (
                        <Panel
                            title="Flux"
                            description="Kustomizations and HelmReleases. Reconcile applies what's in Git now instead of at the next interval."
                        >
                            <Table
                                headers={['Name', 'State', 'Revision', '']}
                                hideOnPhones={[3]}
                                empty={onlyProblems ? 'Everything Flux manages is applied.' : 'Nothing matches.'}
                            >
                                {flux.map((f) => (
                                    <tr
                                        key={`${f.kind}/${f.namespace}/${f.name}`}
                                        data-slot="flux"
                                        data-status={f.ready ? 'ready' : 'not-ready'}
                                    >
                                        <Cell>
                                            <span className="text-xs text-muted-foreground">{f.kind} </span>
                                            <span className="font-medium">
                                                {f.namespace}/{f.name}
                                            </span>
                                            {!f.ready && f.message && (
                                                <span className="mt-0.5 block text-xs text-muted-foreground">
                                                    {f.message}
                                                </span>
                                            )}
                                        </Cell>
                                        <Cell className="whitespace-nowrap">
                                            {fluxBadge(f)}
                                            {f.since && (
                                                <span className="ml-2 text-xs text-muted-foreground">
                                                    {ago(f.since)}
                                                </span>
                                            )}
                                        </Cell>
                                        <Cell className="font-mono text-xs text-muted-foreground">
                                            {shortRevision(f.revision)}
                                        </Cell>
                                        <Cell className="text-right">
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                disabled={f.suspended || isBusy(f.kind, f.namespace, f.name)}
                                                onClick={() =>
                                                    act('/kubernetes/reconciles', f.kind, f.namespace, f.name)
                                                }
                                            >
                                                <RefreshCw />
                                                <span className="max-md:sr-only">Reconcile</span>
                                            </Button>
                                        </Cell>
                                    </tr>
                                ))}
                            </Table>
                        </Panel>
                    )}

                    <Panel
                        title="Workloads"
                        description="Deployments, StatefulSets and DaemonSets with their ready pods."
                    >
                        <Table
                            headers={['Name', 'Kind', 'Ready', '']}
                            hideOnPhones={[2]}
                            empty={onlyProblems ? 'Every workload has all its pods ready.' : 'Nothing matches.'}
                        >
                            {workloads.map((w) => (
                                <tr
                                    key={`${w.kind}/${w.namespace}/${w.name}`}
                                    data-slot="workload"
                                    data-status={healthy(w) ? 'ready' : 'not-ready'}
                                >
                                    <Cell className="font-medium">
                                        {w.namespace}/{w.name}
                                    </Cell>
                                    <Cell className="text-sm text-muted-foreground">{w.kind}</Cell>
                                    <Cell>
                                        <Badge
                                            variant={healthy(w) ? 'success' : w.ready === 0 ? 'destructive' : 'warning'}
                                        >
                                            {w.ready} of {w.desired}
                                        </Badge>
                                    </Cell>
                                    <Cell className="text-right">
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            disabled={isBusy(w.kind, w.namespace, w.name)}
                                            onClick={() =>
                                                act(
                                                    '/kubernetes/restarts',
                                                    w.kind,
                                                    w.namespace,
                                                    w.name,
                                                    `Restart ${w.namespace}/${w.name}? Its pods are replaced one at a time.`,
                                                )
                                            }
                                        >
                                            <RotateCcw />
                                            <span className="max-md:sr-only">Restart</span>
                                        </Button>
                                    </Cell>
                                </tr>
                            ))}
                        </Table>
                    </Panel>
                </div>
            )}
        </AppLayout>
    );
}
