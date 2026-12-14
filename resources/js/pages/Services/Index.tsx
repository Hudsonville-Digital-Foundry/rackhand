import { router, useForm } from '@inertiajs/react';
import { FileUp, Plus, RefreshCw } from 'lucide-react';
import { useState } from 'react';

import { ServiceDialog } from '@/components/lab/forms';
import ServiceIcon from '@/components/lab/ServiceIcon';
import StatusDot, { statusWord } from '@/components/lab/StatusDot';
import { Button, Cell, Dialog, Field, PageHeader, Panel, Table, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { ago } from '@/lib/format';
import { grouped } from '@/lib/services';
import type { Device, Service } from '@/types';

export default function Index({
    services,
    devices,
    checks_enabled,
}: {
    services: Service[];
    devices: Device[];
    checks_enabled: boolean;
}) {
    const [editing, setEditing] = useState<{ service: Service | null } | null>(null);
    const [importing, setImporting] = useState(false);
    const groups = grouped(services);
    const deviceName = (id: number | null) => devices.find((d) => d.id === id)?.name;

    return (
        <AppLayout title="Services">
            <PageHeader
                title="Services"
                description="What the lab runs. Each one is a tile on Home, and placing it on a device puts it in the rack plan."
                actions={
                    <>
                        {checks_enabled && services.length > 0 && (
                            <Button
                                variant="outline"
                                onClick={() => router.post('/service-checks', {}, { preserveScroll: true })}
                            >
                                <RefreshCw /> Check now
                            </Button>
                        )}
                        <Button variant="outline" onClick={() => setImporting(true)}>
                            <FileUp /> Import from Homepage
                        </Button>
                        <Button onClick={() => setEditing({ service: null })}>
                            <Plus /> Add a service
                        </Button>
                    </>
                }
            />

            {!checks_enabled && services.length > 0 && (
                <p className="mb-6 rounded-md bg-info/10 px-3 py-2 text-sm text-info">
                    Status checks are off. Turn on the Status checks module under Modules to see what's up.
                </p>
            )}

            <div className="space-y-6">
                {groups.length === 0 && (
                    <Panel>
                        <p className="py-6 text-center text-sm text-muted-foreground">
                            No services yet. Add one, or import your Homepage services.yaml.
                        </p>
                    </Panel>
                )}
                {groups.map(([group, list]) => (
                    <Panel key={group} title={group}>
                        <Table headers={['Service', 'Runs on', 'Status', '']} widths={['46%', '22%', '22%', '10%']}>
                            {list.map((service) => (
                                <tr key={service.id}>
                                    <Cell>
                                        <span className="flex items-center gap-3">
                                            <ServiceIcon icon={service.icon} name={service.name} className="size-6" />
                                            <span className="min-w-0">
                                                <span className="block font-medium">{service.name}</span>
                                                {service.url && (
                                                    <a
                                                        href={service.url}
                                                        target="_blank"
                                                        rel="noreferrer"
                                                        className="block truncate text-xs text-muted-foreground hover:text-primary"
                                                    >
                                                        {service.url.replace(/^https?:\/\//, '')}
                                                    </a>
                                                )}
                                            </span>
                                        </span>
                                    </Cell>
                                    <Cell className="text-sm">
                                        {deviceName(service.device_id) ?? (
                                            <span className="text-muted-foreground">Not placed</span>
                                        )}
                                    </Cell>
                                    <Cell className="text-sm">
                                        {service.check_enabled ? (
                                            <span
                                                className="inline-flex items-center gap-2"
                                                title={`Checked ${ago(service.checked_at)}`}
                                            >
                                                <StatusDot status={service.status} />
                                                {statusWord(service.status)}
                                                {service.status_code !== null && (
                                                    <span className="text-xs text-muted-foreground">
                                                        {service.status_code}
                                                    </span>
                                                )}
                                            </span>
                                        ) : (
                                            <span className="text-muted-foreground">Not checked</span>
                                        )}
                                    </Cell>
                                    <Cell className="text-right">
                                        <Button size="sm" variant="ghost" onClick={() => setEditing({ service })}>
                                            Edit
                                        </Button>
                                    </Cell>
                                </tr>
                            ))}
                        </Table>
                    </Panel>
                ))}
            </div>

            <ServiceDialog
                open={editing !== null}
                service={editing?.service ?? null}
                groups={groups.map(([group]) => group)}
                devices={devices}
                onClose={() => setEditing(null)}
            />
            <ImportDialog open={importing} onClose={() => setImporting(false)} />
        </AppLayout>
    );
}

function ImportDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
    const form = useForm({ yaml: '' });

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title="Import from Homepage"
            description="Paste your Homepage services.yaml. Groups and services come over with their links, icons and descriptions; ones already here are skipped."
            className="sm:max-w-2xl"
            footer={
                <>
                    <Button variant="ghost" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button
                        disabled={form.processing || form.data.yaml.trim() === ''}
                        onClick={() =>
                            form.post('/service-imports', {
                                preserveScroll: true,
                                onSuccess: () => {
                                    form.reset();
                                    onClose();
                                },
                            })
                        }
                    >
                        Import
                    </Button>
                </>
            }
        >
            <Field label="services.yaml" error={form.errors.yaml}>
                <Textarea
                    value={form.data.yaml}
                    onChange={(e) => form.setData('yaml', e.target.value)}
                    rows={14}
                    spellCheck={false}
                    className="font-mono text-xs"
                    placeholder={
                        '- Monitoring:\n    - Grafana:\n        href: https://grafana.example\n        icon: grafana.png'
                    }
                />
            </Field>
        </Dialog>
    );
}
