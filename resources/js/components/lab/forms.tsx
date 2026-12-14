import { useEffect, useId, useState } from 'react';

import { Button, Checkbox, Dialog, Field, Input, Select, Textarea } from '@/components/ui';
import { blankNull, kindLabel, numberOrNull } from '@/lib/format';
import { useSend } from '@/lib/send';
import { cn } from '@/lib/utils';
import { cableKindFor, portKindLabels } from '@/lib/wiring';
import type { Cable, Device, Face, Faceplate, LabOptions, Port, Rack, Service, Site, Width } from '@/types';

import { panelWidth, PlateArt } from './plates';

import RemoveButton from './RemoveButton';

const text = (value: string | null | undefined) => value ?? '';
const num = (value: number | null | undefined) => (value === null || value === undefined ? '' : String(value));

function Footer({
    formId,
    processing,
    editing,
    onRemove,
    onClose,
}: {
    formId: string;
    processing: boolean;
    editing: boolean;
    onRemove?: () => void;
    onClose: () => void;
}) {
    return (
        <>
            {editing && onRemove && <RemoveButton onConfirm={onRemove} disabled={processing} />}
            <Button variant="ghost" onClick={onClose}>
                Cancel
            </Button>
            <Button type="submit" form={formId} disabled={processing}>
                {editing ? 'Save' : 'Add'}
            </Button>
        </>
    );
}

/* Sites */

export function SiteDialog({ site, open, onClose }: { site: Site | null; open: boolean; onClose: () => void }) {
    const id = useId();
    const { errors, processing, send, reset } = useSend();
    const [draft, setDraft] = useState({ name: '', location: '', notes: '' });

    useEffect(() => {
        if (!open) return;
        reset();
        setDraft({ name: text(site?.name), location: text(site?.location), notes: text(site?.notes) });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open, site]);

    const payload = { name: draft.name, location: blankNull(draft.location), notes: blankNull(draft.notes) };

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title={site ? `Edit ${site.name}` : 'Add a site'}
            description="A site is a place with its own racks, such as home or a friend's basement."
            footer={
                <Footer
                    formId={id}
                    processing={processing}
                    editing={Boolean(site)}
                    onClose={onClose}
                    onRemove={() => site && send('delete', `/sites/${site.id}`, {}, onClose)}
                />
            }
        >
            <form
                id={id}
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (site) send('put', `/sites/${site.id}`, payload, onClose);
                    else send('post', '/sites', payload, onClose);
                }}
            >
                <Field label="Name" error={errors.name}>
                    <Input
                        value={draft.name}
                        onChange={(e) => setDraft({ ...draft, name: e.target.value })}
                        autoFocus
                    />
                </Field>
                <Field label="Location" hint="Optional, such as Basement or Office closet." error={errors.location}>
                    <Input value={draft.location} onChange={(e) => setDraft({ ...draft, location: e.target.value })} />
                </Field>
                <Field label="Notes" error={errors.notes}>
                    <Textarea value={draft.notes} onChange={(e) => setDraft({ ...draft, notes: e.target.value })} />
                </Field>
            </form>
        </Dialog>
    );
}

/* Racks */

export function RackDialog({
    rack,
    siteId,
    sites,
    options,
    open,
    onClose,
}: {
    rack: Rack | null;
    siteId: number;
    sites: Site[];
    options: LabOptions;
    open: boolean;
    onClose: () => void;
}) {
    const id = useId();
    const { errors, processing, send, reset } = useSend();
    const [draft, setDraft] = useState({
        site_id: siteId,
        name: '',
        units: '42',
        width: '19' as Width,
        depth_mm: '',
        planned: false,
        notes: '',
    });

    useEffect(() => {
        if (!open) return;
        reset();
        setDraft({
            site_id: rack?.site_id ?? siteId,
            name: text(rack?.name),
            units: rack ? String(rack.units) : '42',
            width: rack?.width ?? '19',
            depth_mm: num(rack?.depth_mm),
            planned: rack?.planned ?? false,
            notes: text(rack?.notes),
        });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open, rack, siteId]);

    const payload = {
        site_id: draft.site_id,
        name: draft.name,
        units: numberOrNull(draft.units) ?? 0,
        width: draft.width,
        depth_mm: numberOrNull(draft.depth_mm),
        planned: draft.planned,
        notes: blankNull(draft.notes),
    };

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title={rack ? `Edit ${rack.name}` : 'Add a rack'}
            description="Enter the rack's size. A planned rack is one you don't have yet: plan it out before you buy."
            footer={
                <Footer
                    formId={id}
                    processing={processing}
                    editing={Boolean(rack)}
                    onClose={onClose}
                    onRemove={() => rack && send('delete', `/racks/${rack.id}`, {}, onClose)}
                />
            }
        >
            <form
                id={id}
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (rack) send('put', `/racks/${rack.id}`, payload, onClose);
                    else send('post', '/racks', payload, onClose);
                }}
            >
                <Field label="Name" error={errors.name}>
                    <Input
                        value={draft.name}
                        placeholder="Main rack"
                        onChange={(e) => setDraft({ ...draft, name: e.target.value })}
                        autoFocus
                    />
                </Field>
                <div className="grid items-start gap-3 sm:grid-cols-3">
                    <Field label="Height (U)" error={errors.units}>
                        <Input
                            type="number"
                            min={1}
                            max={60}
                            value={draft.units}
                            onChange={(e) => setDraft({ ...draft, units: e.target.value })}
                        />
                    </Field>
                    <Field label="Width" error={errors.width}>
                        <Select
                            value={draft.width}
                            onChange={(e) => setDraft({ ...draft, width: e.target.value as Width })}
                        >
                            {options.widths.map((width) => (
                                <option key={width} value={width}>
                                    {width}-inch
                                </option>
                            ))}
                        </Select>
                    </Field>
                    <Field label="Depth (mm)" hint="Optional" error={errors.depth_mm}>
                        <Input
                            type="number"
                            value={draft.depth_mm}
                            onChange={(e) => setDraft({ ...draft, depth_mm: e.target.value })}
                        />
                    </Field>
                </div>
                {sites.length > 1 && (
                    <Field
                        label="Site"
                        hint={rack ? 'Moving a rack moves its devices too, and removes their cables.' : undefined}
                        error={errors.site_id}
                    >
                        <Select
                            value={draft.site_id}
                            onChange={(e) => setDraft({ ...draft, site_id: Number(e.target.value) })}
                        >
                            {sites.map((site) => (
                                <option key={site.id} value={site.id}>
                                    {site.name}
                                </option>
                            ))}
                        </Select>
                    </Field>
                )}
                <label className="flex items-center gap-2 text-sm">
                    <Checkbox
                        checked={draft.planned}
                        onChange={(e) => setDraft({ ...draft, planned: e.target.checked })}
                    />
                    Planned (I don't have it yet)
                </label>
                <Field label="Notes" error={errors.notes}>
                    <Textarea value={draft.notes} onChange={(e) => setDraft({ ...draft, notes: e.target.value })} />
                </Field>
            </form>
        </Dialog>
    );
}

/* Devices */

export type DevicePlacement = { rack_id: number | null; position: number | null; face?: Face };

export function devicePayload(device: Device, change: Partial<Device> = {}) {
    const d = { ...device, ...change };

    return {
        site_id: d.site_id,
        rack_id: d.rack_id,
        name: d.name,
        kind: d.kind,
        make: d.make,
        model: d.model,
        position: d.rack_id === null ? null : d.position,
        height: d.height,
        face: d.face,
        full_depth: d.full_depth,
        power_watts: d.power_watts,
        ports: d.ports,
        faceplate: d.faceplate,
        address: d.address,
        planned: d.planned,
        notes: d.notes,
    };
}

export function DeviceDialog({
    device,
    placement,
    siteId,
    racks,
    options,
    open,
    onClose,
}: {
    device: Device | null;
    /** Where a new device goes, such as the unit someone clicked. */
    placement?: DevicePlacement;
    siteId: number;
    racks: Rack[];
    options: Pick<LabOptions, 'kinds' | 'faces' | 'faceplates'>;
    open: boolean;
    onClose: () => void;
}) {
    const id = useId();
    const { errors, processing, send, reset } = useSend();
    const blank = {
        faceplate: '',
        rack_id: '',
        name: '',
        kind: 'server',
        make: '',
        model: '',
        position: '',
        height: '1',
        face: 'front' as Face,
        full_depth: true,
        power_watts: '',
        ports: '0',
        address: '',
        planned: false,
        notes: '',
    };
    const [draft, setDraft] = useState(blank);

    useEffect(() => {
        if (!open) return;
        reset();
        if (device) {
            setDraft({
                faceplate: text(device.faceplate),
                rack_id: num(device.rack_id),
                name: device.name,
                kind: device.kind,
                make: text(device.make),
                model: text(device.model),
                position: num(device.position),
                height: String(device.height),
                face: device.face,
                full_depth: device.full_depth,
                power_watts: num(device.power_watts),
                ports: String(device.ports),
                address: text(device.address),
                planned: device.planned,
                notes: text(device.notes),
            });
        } else {
            setDraft({
                ...blank,
                rack_id: num(placement?.rack_id),
                position: num(placement?.position),
                face: placement?.face ?? 'front',
                full_depth: placement?.face !== 'rear',
            });
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open, device, placement]);

    const set = (change: Partial<typeof draft>) => setDraft({ ...draft, ...change });
    const rackId = numberOrNull(draft.rack_id);
    const payload = {
        site_id: device?.site_id ?? siteId,
        rack_id: rackId,
        name: draft.name,
        kind: draft.kind,
        make: blankNull(draft.make),
        model: blankNull(draft.model),
        position: rackId === null ? null : numberOrNull(draft.position),
        height: numberOrNull(draft.height) ?? 1,
        face: draft.face,
        full_depth: draft.full_depth,
        power_watts: numberOrNull(draft.power_watts),
        ports: numberOrNull(draft.ports) ?? 0,
        faceplate: blankNull(draft.faceplate),
        address: blankNull(draft.address),
        planned: draft.planned,
        notes: blankNull(draft.notes),
    };

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title={device ? `Edit ${device.name}` : 'Add a device'}
            className="sm:max-w-2xl"
            footer={
                <Footer
                    formId={id}
                    processing={processing}
                    editing={Boolean(device)}
                    onClose={onClose}
                    onRemove={() => device && send('delete', `/devices/${device.id}`, {}, onClose)}
                />
            }
        >
            <form
                id={id}
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (device) send('put', `/devices/${device.id}`, payload, onClose);
                    else send('post', '/devices', payload, onClose);
                }}
            >
                <FaceplatePicker
                    faceplates={options.faceplates}
                    value={draft.faceplate}
                    error={errors.faceplate}
                    onChange={(plate) =>
                        set(
                            plate
                                ? {
                                      faceplate: plate.key,
                                      kind: plate.kind,
                                      height: String(plate.height),
                                      full_depth: plate.full_depth,
                                      ports: device ? draft.ports : String(plate.ports.length),
                                  }
                                : { faceplate: '' },
                        )
                    }
                />
                <div className="grid items-start gap-3 sm:grid-cols-2">
                    <Field label="Name" error={errors.name}>
                        <Input
                            value={draft.name}
                            placeholder="pve-1"
                            onChange={(e) => set({ name: e.target.value })}
                            autoFocus
                        />
                    </Field>
                    <Field label="Kind" error={errors.kind}>
                        <Select value={draft.kind} onChange={(e) => set({ kind: e.target.value })}>
                            {options.kinds.map((kind) => (
                                <option key={kind} value={kind}>
                                    {kindLabel(kind)}
                                </option>
                            ))}
                        </Select>
                    </Field>
                    <Field label="Make" hint="Optional" error={errors.make}>
                        <Input value={draft.make} placeholder="Dell" onChange={(e) => set({ make: e.target.value })} />
                    </Field>
                    <Field label="Model" hint="Optional" error={errors.model}>
                        <Input
                            value={draft.model}
                            placeholder="PowerEdge R730"
                            onChange={(e) => set({ model: e.target.value })}
                        />
                    </Field>
                </div>

                <fieldset className="space-y-3 rounded-lg border p-3">
                    <legend className="px-1 text-sm font-medium">Where it goes</legend>
                    <div className="grid items-start gap-3 sm:grid-cols-4">
                        <div className="sm:col-span-2">
                            <Field label="Rack" error={errors.rack_id}>
                                <Select value={draft.rack_id} onChange={(e) => set({ rack_id: e.target.value })}>
                                    <option value="">Not in a rack</option>
                                    {racks.map((rack) => (
                                        <option key={rack.id} value={rack.id}>
                                            {rack.name} ({rack.units}U, {rack.width}-inch)
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        </div>
                        <Field
                            label="Bottom unit"
                            hint={rackId === null ? undefined : 'Blank keeps it in the rack, off the rails.'}
                            error={errors.position}
                        >
                            <Input
                                type="number"
                                min={1}
                                value={draft.position}
                                disabled={rackId === null}
                                onChange={(e) => set({ position: e.target.value })}
                            />
                        </Field>
                        <Field label="Height (U)" error={errors.height}>
                            <Input
                                type="number"
                                min={1}
                                max={60}
                                value={draft.height}
                                onChange={(e) => set({ height: e.target.value })}
                            />
                        </Field>
                    </div>
                    <div className="flex flex-wrap items-center gap-x-6 gap-y-2">
                        <Field label="Faces" error={errors.face}>
                            <Select
                                value={draft.face}
                                onChange={(e) => set({ face: e.target.value as Face })}
                                className="w-36"
                            >
                                {options.faces.map((face) => (
                                    <option key={face} value={face}>
                                        {face === 'front' ? 'Front' : 'Rear'}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <label className="field-offset flex items-center gap-2 text-sm">
                            <Checkbox
                                checked={draft.full_depth}
                                onChange={(e) => set({ full_depth: e.target.checked })}
                            />
                            Full depth (takes the unit front and back)
                        </label>
                    </div>
                </fieldset>

                <div className="grid items-start gap-3 sm:grid-cols-3">
                    <Field label="Power (watts)" hint="Typical draw, for the power budget." error={errors.power_watts}>
                        <Input
                            type="number"
                            min={0}
                            value={draft.power_watts}
                            onChange={(e) => set({ power_watts: e.target.value })}
                        />
                    </Field>
                    <Field
                        label="Ports"
                        hint={device && device.ports > 0 && draft.faceplate ? 'Change them under Ports.' : undefined}
                        error={errors.ports}
                    >
                        <Input
                            type="number"
                            min={0}
                            value={draft.ports}
                            onChange={(e) => set({ ports: e.target.value })}
                        />
                    </Field>
                    <Field label="Address" hint="IP or hostname, optional." error={errors.address}>
                        <Input
                            value={draft.address}
                            placeholder="10.0.0.11"
                            onChange={(e) => set({ address: e.target.value })}
                        />
                    </Field>
                </div>
                <label className="flex items-center gap-2 text-sm">
                    <Checkbox checked={draft.planned} onChange={(e) => set({ planned: e.target.checked })} />
                    Planned (I don't have it yet, or it isn't installed)
                </label>
                <Field label="Notes" error={errors.notes}>
                    <Textarea value={draft.notes} onChange={(e) => set({ notes: e.target.value })} />
                </Field>
            </form>
        </Dialog>
    );
}

/* Cables */

export function CableDialog({
    cable,
    from,
    fromPort,
    devices,
    ports = [],
    cables = [],
    options,
    open,
    onClose,
}: {
    cable: Cable | null;
    /** The device a new cable starts at. */
    from?: number;
    /** The port on it, when someone clicked one. */
    fromPort?: string;
    devices: Device[];
    /** Recorded ports, so ends are picked from a list on devices that have them. */
    ports?: Port[];
    /** Every cable, to show which ports are taken. */
    cables?: Cable[];
    options: Pick<LabOptions, 'cable_kinds'>;
    open: boolean;
    onClose: () => void;
}) {
    const id = useId();
    const { errors, processing, send, reset } = useSend();
    const blank = {
        from_device_id: '',
        from_port: '',
        to_device_id: '',
        to_port: '',
        kind: 'ethernet',
        color: '',
        length_cm: '',
        label: '',
        planned: false,
    };
    const [draft, setDraft] = useState(blank);

    useEffect(() => {
        if (!open) return;
        reset();
        setDraft(
            cable
                ? {
                      from_device_id: String(cable.from_device_id),
                      from_port: text(cable.from_port),
                      to_device_id: String(cable.to_device_id),
                      to_port: text(cable.to_port),
                      kind: cable.kind,
                      color: text(cable.color),
                      length_cm: num(cable.length_cm),
                      label: text(cable.label),
                      planned: cable.planned,
                  }
                : {
                      ...blank,
                      from_device_id: num(from),
                      from_port: fromPort ?? '',
                      kind: cableKindFor(ports.find((p) => p.device_id === from && p.name === fromPort)?.kind),
                  },
        );
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open, cable, from, fromPort]);

    const set = (change: Partial<typeof draft>) => setDraft({ ...draft, ...change });
    const payload = {
        from_device_id: numberOrNull(draft.from_device_id) ?? 0,
        from_port: blankNull(draft.from_port),
        to_device_id: numberOrNull(draft.to_device_id) ?? 0,
        to_port: blankNull(draft.to_port),
        kind: draft.kind,
        color: blankNull(draft.color),
        length_cm: numberOrNull(draft.length_cm),
        label: blankNull(draft.label),
        planned: draft.planned,
    };
    const deviceSelect = (value: string, onChange: (value: string) => void) => (
        <Select value={value} onChange={(e) => onChange(e.target.value)}>
            <option value="">Choose a device</option>
            {devices.map((device) => (
                <option key={device.id} value={device.id}>
                    {device.name}
                </option>
            ))}
        </Select>
    );

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title={cable ? 'Edit cable' : 'Add a cable'}
            className="sm:max-w-xl"
            footer={
                <Footer
                    formId={id}
                    processing={processing}
                    editing={Boolean(cable)}
                    onClose={onClose}
                    onRemove={() => cable && send('delete', `/cables/${cable.id}`, {}, onClose)}
                />
            }
        >
            <form
                id={id}
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (cable) send('put', `/cables/${cable.id}`, payload, onClose);
                    else send('post', '/cables', payload, onClose);
                }}
            >
                <div className="grid items-start gap-3 sm:grid-cols-[2fr_1fr]">
                    <Field label="From" error={errors.from_device_id}>
                        {deviceSelect(draft.from_device_id, (value) => set({ from_device_id: value }))}
                    </Field>
                    <Field label="Port" error={errors.from_port}>
                        <PortInput
                            device={numberOrNull(draft.from_device_id)}
                            value={draft.from_port}
                            placeholder="eno1"
                            ports={ports}
                            cables={cables}
                            cable={cable}
                            devices={devices}
                            onChange={(value) => set({ from_port: value })}
                        />
                    </Field>
                    <Field label="To" error={errors.to_device_id}>
                        {deviceSelect(draft.to_device_id, (value) => set({ to_device_id: value }))}
                    </Field>
                    <Field label="Port" error={errors.to_port}>
                        <PortInput
                            device={numberOrNull(draft.to_device_id)}
                            value={draft.to_port}
                            placeholder="7"
                            ports={ports}
                            cables={cables}
                            cable={cable}
                            devices={devices}
                            onChange={(value) => set({ to_port: value })}
                        />
                    </Field>
                </div>
                <div className="grid items-start gap-3 sm:grid-cols-3">
                    <Field label="Kind" error={errors.kind}>
                        <Select value={draft.kind} onChange={(e) => set({ kind: e.target.value })}>
                            {options.cable_kinds.map((kind) => (
                                <option key={kind} value={kind}>
                                    {kindLabel(kind)}
                                </option>
                            ))}
                        </Select>
                    </Field>
                    <Field label="Color" hint="Optional" error={errors.color}>
                        <Input
                            value={draft.color}
                            placeholder="blue"
                            list={`${id}-colors`}
                            onChange={(e) => set({ color: e.target.value })}
                        />
                        <datalist id={`${id}-colors`}>
                            {cableColors.map((color) => (
                                <option key={color} value={color} />
                            ))}
                        </datalist>
                    </Field>
                    <Field label="Length (cm)" hint="Optional" error={errors.length_cm}>
                        <Input
                            type="number"
                            min={1}
                            value={draft.length_cm}
                            onChange={(e) => set({ length_cm: e.target.value })}
                        />
                    </Field>
                </div>
                <Field label="Label" hint="What the tag on the cable says, optional." error={errors.label}>
                    <Input value={draft.label} onChange={(e) => set({ label: e.target.value })} />
                </Field>
                <label className="flex items-center gap-2 text-sm">
                    <Checkbox checked={draft.planned} onChange={(e) => set({ planned: e.target.checked })} />
                    Planned (not run yet)
                </label>
            </form>
        </Dialog>
    );
}

const cableColors = ['blue', 'yellow', 'green', 'red', 'orange', 'purple', 'white', 'grey', 'black', 'pink'];

/** A port: picked from the device's recorded ports, or typed for a device without any. */
function PortInput({
    device,
    value,
    placeholder,
    ports,
    cables,
    cable,
    devices,
    onChange,
}: {
    device: number | null;
    value: string;
    placeholder: string;
    ports: Port[];
    cables: Cable[];
    cable: Cable | null;
    devices: Device[];
    onChange: (value: string) => void;
}) {
    const own = ports.filter((p) => p.device_id === device).sort((a, b) => a.position - b.position);
    if (own.length === 0) {
        return <Input value={value} placeholder={placeholder} onChange={(e) => onChange(e.target.value)} />;
    }
    const name = (id: number) => devices.find((d) => d.id === id)?.name ?? 'another device';
    const takenBy = (port: string) =>
        cables.find(
            (c) =>
                c.id !== cable?.id &&
                ((c.from_device_id === device && c.from_port === port) ||
                    (c.to_device_id === device && c.to_port === port)),
        );

    return (
        <Select value={value} onChange={(e) => onChange(e.target.value)}>
            <option value="">No port</option>
            {own.map((port) => {
                const other = takenBy(port.name);
                const there = other && (other.from_device_id === device ? other.to_device_id : other.from_device_id);
                return (
                    <option key={port.id} value={port.name} disabled={Boolean(other)}>
                        {port.name} · {portKindLabels[port.kind] ?? port.kind}
                        {other ? ` (to ${name(there!)})` : ''}
                    </option>
                );
            })}
        </Select>
    );
}

/* Faceplates */

/** Picks how a device is drawn, from a grid of faceplates in groups. */
export function FaceplatePicker({
    faceplates,
    value,
    error,
    onChange,
}: {
    faceplates: Faceplate[];
    value: string;
    error?: string;
    onChange: (plate: Faceplate | null) => void;
}) {
    const [open, setOpen] = useState(false);
    const current = faceplates.find((f) => f.key === value);
    const groups = [...new Set(faceplates.map((f) => f.group))];

    return (
        <div className="space-y-2">
            <div className="flex flex-wrap items-center gap-3">
                <div className="w-52 shrink-0 overflow-hidden rounded-md border bg-workspace p-1.5">
                    {current ? (
                        <FaceplatePreview plate={current} width={193} />
                    ) : (
                        <div className="flex h-5 items-center justify-center text-xs text-muted-foreground">
                            Drawn by kind
                        </div>
                    )}
                </div>
                <div className="min-w-0 flex-1">
                    <p className="text-sm font-medium">{current?.label ?? 'No faceplate'}</p>
                    <p className="text-xs text-muted-foreground">
                        {current
                            ? `${current.height}U, comes with ${current.ports.length} ports`
                            : 'Pick one to draw it with its ports.'}
                    </p>
                </div>
                <Button type="button" variant="outline" size="sm" onClick={() => setOpen(!open)} aria-expanded={open}>
                    {open ? 'Close' : 'Choose faceplate'}
                </Button>
            </div>
            {error && <p className="text-sm text-destructive">{error}</p>}
            {open && (
                <div className="max-h-96 space-y-4 overflow-y-auto rounded-lg border bg-muted/30 p-3">
                    <button
                        type="button"
                        onClick={() => {
                            onChange(null);
                            setOpen(false);
                        }}
                        className={cn('text-sm text-primary hover:underline', !value && 'font-semibold')}
                    >
                        No faceplate, draw it by kind
                    </button>
                    {groups.map((group) => (
                        <div key={group}>
                            <h4 className="mb-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
                                {group}
                            </h4>
                            <div className="grid gap-2 sm:grid-cols-2">
                                {faceplates
                                    .filter((f) => f.group === group)
                                    .map((plate) => (
                                        <button
                                            key={plate.key}
                                            type="button"
                                            aria-pressed={plate.key === value}
                                            onClick={() => {
                                                onChange(plate);
                                                setOpen(false);
                                            }}
                                            className={cn(
                                                'rounded-md border bg-card p-2 text-left transition-colors hover:border-primary',
                                                plate.key === value && 'border-primary ring-2 ring-primary/30',
                                            )}
                                        >
                                            <div className="rounded bg-workspace p-1">
                                                <FaceplatePreview plate={plate} width={250} />
                                            </div>
                                            <span className="mt-1.5 block text-xs font-medium">{plate.label}</span>
                                        </button>
                                    ))}
                            </div>
                        </div>
                    ))}
                </div>
            )}
        </div>
    );
}

/** A faceplate drawn small, with the ports it comes with. */
export function FaceplatePreview({ plate, width }: { plate: Faceplate; width: number }) {
    const W = panelWidth('19');
    const scale = width / W;

    return (
        <div style={{ maxWidth: width, aspectRatio: `${W} / ${plate.height * 44.45}` }} className="mx-auto w-full">
            <PlateArt
                plate={plate.key}
                kind={plate.kind}
                side="front"
                W={W}
                units={plate.height}
                scale={scale}
                ports={plate.ports.map((p) => ({ ...p, cable: null, standIn: true }))}
            />
        </div>
    );
}

/* Ports */

export function PortDialog({
    port,
    device,
    open,
    onClose,
    options,
}: {
    /** The port to edit, or null to add ports. */
    port: Port | null;
    device: Device;
    open: boolean;
    onClose: () => void;
    options: Pick<LabOptions, 'port_kinds' | 'faces'>;
}) {
    const id = useId();
    const { errors, processing, send, reset } = useSend();
    const blank = {
        many: false,
        name: '',
        prefix: '',
        start: '1',
        count: '4',
        kind: 'rj45',
        face: 'front' as Face,
        speed: '',
        poe: false,
        notes: '',
    };
    const [draft, setDraft] = useState(blank);

    useEffect(() => {
        if (!open) return;
        reset();
        setDraft(
            port
                ? {
                      ...blank,
                      name: port.name,
                      kind: port.kind,
                      face: port.face,
                      speed: text(port.speed),
                      poe: port.poe,
                      notes: text(port.notes),
                  }
                : blank,
        );
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open, port]);

    const set = (change: Partial<typeof draft>) => setDraft({ ...draft, ...change });
    const start = numberOrNull(draft.start) ?? 1;
    const count = Math.max(1, numberOrNull(draft.count) ?? 1);
    const payload = {
        device_id: device.id,
        name: draft.many ? '' : draft.name,
        kind: draft.kind,
        face: draft.face,
        speed: blankNull(draft.speed),
        poe: draft.poe,
        notes: blankNull(draft.notes),
        count: draft.many ? count : 0,
        prefix: draft.prefix,
        start,
    };

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title={port ? `Port ${port.name} on ${device.name}` : `Add ports to ${device.name}`}
            className="sm:max-w-lg"
            footer={
                <Footer
                    formId={id}
                    processing={processing}
                    editing={Boolean(port)}
                    onClose={onClose}
                    onRemove={() => port && send('delete', `/ports/${port.id}`, {}, onClose)}
                />
            }
        >
            <form
                id={id}
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (port) send('put', `/ports/${port.id}`, payload, onClose);
                    else send('post', '/ports', payload, onClose);
                }}
            >
                {!port && (
                    <div className="inline-flex rounded-md border bg-card p-0.5" role="group" aria-label="How many">
                        {[false, true].map((many) => (
                            <button
                                key={String(many)}
                                type="button"
                                aria-pressed={draft.many === many}
                                onClick={() => set({ many })}
                                className={cn(
                                    'rounded px-3 py-1 text-sm',
                                    draft.many === many
                                        ? 'bg-primary text-primary-foreground'
                                        : 'text-muted-foreground hover:text-foreground',
                                )}
                            >
                                {many ? 'A numbered run' : 'One port'}
                            </button>
                        ))}
                    </div>
                )}
                {draft.many ? (
                    <div className="grid items-start gap-3 sm:grid-cols-3">
                        <Field label="Before the number" hint="Such as eth, or blank." error={errors.prefix}>
                            <Input
                                value={draft.prefix}
                                placeholder="eth"
                                onChange={(e) => set({ prefix: e.target.value })}
                            />
                        </Field>
                        <Field label="First number" error={errors.start}>
                            <Input
                                type="number"
                                min={0}
                                value={draft.start}
                                onChange={(e) => set({ start: e.target.value })}
                            />
                        </Field>
                        <Field label="How many" error={errors.count}>
                            <Input
                                type="number"
                                min={1}
                                max={128}
                                value={draft.count}
                                onChange={(e) => set({ count: e.target.value })}
                            />
                        </Field>
                        <p className="text-sm text-muted-foreground sm:col-span-3">
                            Adds {draft.prefix}
                            {start} to {draft.prefix}
                            {start + count - 1}. Names {device.name} already has are left out.
                        </p>
                    </div>
                ) : (
                    <Field
                        label="Name"
                        hint="As it's printed on the device, such as 1, eth0 or PSU 1."
                        error={errors.name}
                    >
                        <Input value={draft.name} autoFocus onChange={(e) => set({ name: e.target.value })} />
                    </Field>
                )}
                <div className="grid items-start gap-3 sm:grid-cols-3">
                    <Field label="Kind" error={errors.kind}>
                        <Select value={draft.kind} onChange={(e) => set({ kind: e.target.value })}>
                            {options.port_kinds.map((kind) => (
                                <option key={kind} value={kind}>
                                    {portKindLabels[kind] ?? kind}
                                </option>
                            ))}
                        </Select>
                    </Field>
                    <Field label="Side" error={errors.face}>
                        <Select value={draft.face} onChange={(e) => set({ face: e.target.value as Face })}>
                            {options.faces.map((face) => (
                                <option key={face} value={face}>
                                    {face === 'front' ? 'Front' : 'Rear'}
                                </option>
                            ))}
                        </Select>
                    </Field>
                    <Field label="Speed" hint="Optional" error={errors.speed}>
                        <Input value={draft.speed} placeholder="1G" onChange={(e) => set({ speed: e.target.value })} />
                    </Field>
                </div>
                <label className="flex items-center gap-2 text-sm">
                    <Checkbox checked={draft.poe} onChange={(e) => set({ poe: e.target.checked })} />
                    Gives power over Ethernet (PoE)
                </label>
                {!draft.many && (
                    <Field label="Notes" hint="Optional, such as a VLAN." error={errors.notes}>
                        <Input value={draft.notes} onChange={(e) => set({ notes: e.target.value })} />
                    </Field>
                )}
            </form>
        </Dialog>
    );
}

/* Services */

export function ServiceDialog({
    service,
    groups,
    devices,
    open,
    onClose,
}: {
    service: Service | null;
    groups: string[];
    devices: Device[];
    open: boolean;
    onClose: () => void;
}) {
    const id = useId();
    const { errors, processing, send, reset } = useSend();
    const blank = { name: '', group: '', url: '', icon: '', description: '', device_id: '', check_enabled: true };
    const [draft, setDraft] = useState(blank);

    useEffect(() => {
        if (!open) return;
        reset();
        setDraft(
            service
                ? {
                      name: service.name,
                      group: service.group_name,
                      url: text(service.url),
                      icon: text(service.icon),
                      description: text(service.description),
                      device_id: num(service.device_id),
                      check_enabled: service.check_enabled,
                  }
                : { ...blank, group: groups[0] ?? 'Services' },
        );
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open, service]);

    const set = (change: Partial<typeof draft>) => setDraft({ ...draft, ...change });
    const payload = {
        name: draft.name,
        group: draft.group,
        url: blankNull(draft.url),
        icon: blankNull(draft.icon),
        description: blankNull(draft.description),
        device_id: numberOrNull(draft.device_id),
        position: service?.position ?? null,
        check_enabled: draft.check_enabled,
    };
    const listId = `${id}-groups`;

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title={service ? `Edit ${service.name}` : 'Add a service'}
            footer={
                <Footer
                    formId={id}
                    processing={processing}
                    editing={Boolean(service)}
                    onClose={onClose}
                    onRemove={() => service && send('delete', `/services/${service.id}`, {}, onClose)}
                />
            }
        >
            <form
                id={id}
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (service) send('put', `/services/${service.id}`, payload, onClose);
                    else send('post', '/services', payload, onClose);
                }}
            >
                <div className="grid items-start gap-3 sm:grid-cols-2">
                    <Field label="Name" error={errors.name}>
                        <Input value={draft.name} onChange={(e) => set({ name: e.target.value })} autoFocus />
                    </Field>
                    <Field label="Group" error={errors.group}>
                        <Input list={listId} value={draft.group} onChange={(e) => set({ group: e.target.value })} />
                        <datalist id={listId}>
                            {groups.map((group) => (
                                <option key={group} value={group} />
                            ))}
                        </datalist>
                    </Field>
                </div>
                <Field label="Address" hint="Where Home links to, and what the status check asks." error={errors.url}>
                    <Input
                        type="url"
                        value={draft.url}
                        placeholder="https://grafana.home.example"
                        onChange={(e) => set({ url: e.target.value })}
                    />
                </Field>
                <Field label="Description" hint="Optional" error={errors.description}>
                    <Input value={draft.description} onChange={(e) => set({ description: e.target.value })} />
                </Field>
                <div className="grid items-start gap-3 sm:grid-cols-2">
                    <Field label="Runs on" hint="Places it on a device, for the rack plan." error={errors.device_id}>
                        <Select value={draft.device_id} onChange={(e) => set({ device_id: e.target.value })}>
                            <option value="">Not placed</option>
                            {devices.map((device) => (
                                <option key={device.id} value={device.id}>
                                    {device.name}
                                </option>
                            ))}
                        </Select>
                    </Field>
                    <Field label="Icon" hint="An image address, or a name such as grafana.png." error={errors.icon}>
                        <Input value={draft.icon} onChange={(e) => set({ icon: e.target.value })} />
                    </Field>
                </div>
                <label className="flex items-center gap-2 text-sm">
                    <Checkbox
                        checked={draft.check_enabled}
                        onChange={(e) => set({ check_enabled: e.target.checked })}
                    />
                    Check whether it's up
                </label>
            </form>
        </Dialog>
    );
}
