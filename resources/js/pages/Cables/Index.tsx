import { Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useState } from 'react';

import { CableDialog } from '@/components/lab/forms';
import { Badge, Button, Cell, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { kindLabel } from '@/lib/format';
import { cableColor } from '@/lib/wiring';
import type { Cable, Device, Port, Site } from '@/types';

export default function Index({
    site,
    devices,
    cables,
    ports,
    options,
}: {
    site: Site;
    devices: Device[];
    cables: Cable[];
    ports: Port[];
    options: { cable_kinds: string[] };
}) {
    const [editing, setEditing] = useState<{ cable: Cable | null } | null>(null);
    const name = (id: number) => devices.find((d) => d.id === id)?.name ?? 'Unknown';
    const end = (id: number, port: string | null) => (
        <>
            {name(id)}
            {port && <span className="ml-1 font-mono text-xs text-muted-foreground">{port}</span>}
        </>
    );
    const total = cables.reduce((sum, c) => sum + (c.length_cm ?? 0), 0);

    return (
        <AppLayout title="Cables">
            <PageHeader
                title="Cables"
                description={
                    <>
                        Every run at {site.name}, port to port.
                        {total > 0 ? ` About ${(total / 100).toFixed(1)} m of cable.` : ''}{' '}
                        <Link href="/racks?view=wiring" className="text-primary hover:underline">
                            See the wiring diagram
                        </Link>
                    </>
                }
                actions={
                    <Button onClick={() => setEditing({ cable: null })} disabled={devices.length < 2}>
                        <Plus /> Add a cable
                    </Button>
                }
            />
            <Panel>
                <Table
                    headers={['From', 'To', 'Kind', 'Label', '']}
                    hideOnPhones={[]}
                    empty={devices.length < 2 ? 'Add at least two devices, then connect them here.' : 'No cables yet.'}
                >
                    {cables.map((cable) => (
                        <tr key={cable.id}>
                            <Cell className="text-sm">{end(cable.from_device_id, cable.from_port)}</Cell>
                            <Cell className="text-sm">{end(cable.to_device_id, cable.to_port)}</Cell>
                            <Cell className="text-sm">
                                <span className="inline-flex flex-wrap items-center gap-2">
                                    <span
                                        aria-hidden
                                        className="size-2.5 rounded-full border"
                                        style={{ backgroundColor: cableColor(cable) }}
                                    />
                                    {kindLabel(cable.kind)}
                                    {cable.length_cm !== null && (
                                        <span className="text-xs text-muted-foreground">{cable.length_cm} cm</span>
                                    )}
                                    {cable.planned && <Badge variant="outline">Planned</Badge>}
                                </span>
                            </Cell>
                            <Cell className="text-sm">{cable.label}</Cell>
                            <Cell className="text-right">
                                <Button size="sm" variant="ghost" onClick={() => setEditing({ cable })}>
                                    Edit
                                </Button>
                            </Cell>
                        </tr>
                    ))}
                </Table>
            </Panel>
            <CableDialog
                open={editing !== null}
                cable={editing?.cable ?? null}
                devices={devices}
                ports={ports}
                cables={cables}
                options={options}
                onClose={() => setEditing(null)}
            />
        </AppLayout>
    );
}
