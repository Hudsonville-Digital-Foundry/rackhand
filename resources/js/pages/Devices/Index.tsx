import { Plus } from 'lucide-react';
import { useState } from 'react';

import { DeviceDialog } from '@/components/lab/forms';
import { PlateDefs } from '@/components/lab/plates';
import { Badge, Button, Cell, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { kindLabel, unitRange } from '@/lib/format';
import type { Device, Face, Faceplate, Rack, Service, Site } from '@/types';

export default function Index({
    site,
    racks,
    devices,
    services,
    options,
}: {
    site: Site;
    racks: Rack[];
    devices: Device[];
    services: Service[];
    options: { kinds: string[]; faces: Face[]; faceplates: Faceplate[] };
}) {
    const [editing, setEditing] = useState<{ device: Device | null } | null>(null);
    const rackName = (id: number | null) => racks.find((r) => r.id === id)?.name;
    const watts = devices.filter((d) => !d.planned).reduce((sum, d) => sum + (d.power_watts ?? 0), 0);

    return (
        <AppLayout title="Devices">
            <PlateDefs />
            <PageHeader
                title="Devices"
                description={`Everything at ${site.name}: ${devices.length} ${devices.length === 1 ? 'device' : 'devices'}, about ${watts} W in use.`}
                actions={
                    <Button onClick={() => setEditing({ device: null })}>
                        <Plus /> Add a device
                    </Button>
                }
            />
            <Panel>
                <Table
                    headers={['Name', 'Kind', 'Where', 'Power', 'Services', '']}
                    hideOnPhones={[2, 4, 5]}
                    empty="No devices yet. Add one here or click a unit in a rack."
                >
                    {devices.map((device) => (
                        <tr key={device.id}>
                            <Cell>
                                <span className="font-medium">{device.name}</span>
                                {device.planned && (
                                    <Badge variant="outline" className="ml-2">
                                        Planned
                                    </Badge>
                                )}
                                <span className="block text-xs text-muted-foreground">
                                    {[device.make, device.model].filter(Boolean).join(' ') || device.address}
                                </span>
                            </Cell>
                            <Cell className="text-sm">{kindLabel(device.kind)}</Cell>
                            <Cell className="text-sm">
                                {rackName(device.rack_id) ? (
                                    <>
                                        {rackName(device.rack_id)}
                                        <span className="block text-xs text-muted-foreground">
                                            {unitRange(device.position, device.height)}
                                        </span>
                                    </>
                                ) : (
                                    <span className="text-muted-foreground">Not in a rack</span>
                                )}
                            </Cell>
                            <Cell className="text-sm tabular-nums">
                                {device.power_watts === null ? '' : `${device.power_watts} W`}
                            </Cell>
                            <Cell className="text-sm tabular-nums">
                                {services.filter((s) => s.device_id === device.id).length || ''}
                            </Cell>
                            <Cell className="text-right">
                                <Button size="sm" variant="ghost" onClick={() => setEditing({ device })}>
                                    Edit
                                </Button>
                            </Cell>
                        </tr>
                    ))}
                </Table>
            </Panel>
            <DeviceDialog
                open={editing !== null}
                device={editing?.device ?? null}
                siteId={site.id}
                racks={racks}
                options={options}
                onClose={() => setEditing(null)}
            />
        </AppLayout>
    );
}
