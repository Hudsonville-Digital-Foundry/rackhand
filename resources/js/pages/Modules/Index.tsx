import { Link, router } from '@inertiajs/react';
import { ChevronDown } from 'lucide-react';
import { useState } from 'react';

import { Badge, Button, buttonVariants, Checkbox, Field, Input, PageHeader, Panel, Textarea } from '@/components/ui';
import { cn } from '@/lib/utils';
import AppLayout from '@/layouts/AppLayout';
import type { ModuleStatus } from '@/types';

export default function Index({ modules }: { modules: ModuleStatus[] }) {
    return (
        <AppLayout title="Modules">
            <PageHeader
                title="Modules"
                description="Each module connects Rackhand to something in the lab. Turn on the ones you use; their keys are stored encrypted and never shown again."
            />
            <div className="space-y-3">
                {modules.map((module) => (
                    <ModulePanel key={module.id} module={module} />
                ))}
            </div>
        </AppLayout>
    );
}

function ModulePanel({ module }: { module: ModuleStatus }) {
    const [open, setOpen] = useState(false);
    const [values, setValues] = useState<Record<string, string>>(() => ({ ...module.values }));
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [processing, setProcessing] = useState(false);

    const save = (enabled: boolean) => {
        setProcessing(true);
        router.put(
            `/modules/${module.id}`,
            { enabled, settings: values },
            {
                preserveScroll: true,
                onError: (next) => {
                    setErrors(next);
                    setOpen(true);
                },
                onSuccess: () => {
                    setErrors({});
                    setValues((current) => {
                        const next = { ...current };
                        module.fields.filter((f) => f.secret).forEach((f) => (next[f.key] = ''));
                        return next;
                    });
                },
                onFinish: () => setProcessing(false),
            },
        );
    };

    return (
        <Panel
            title={module.name}
            description={module.description}
            className={cn(!open && '[&>div:last-child]:hidden [&>header]:border-b-0')}
            actions={
                <div className="flex items-center gap-2">
                    {module.enabled ? <Badge variant="success">On</Badge> : <Badge variant="secondary">Off</Badge>}
                    {module.enabled && module.href && (
                        <Link href={module.href} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                            Open
                        </Link>
                    )}
                    <Button
                        size="sm"
                        variant={open || module.enabled ? 'ghost' : 'default'}
                        aria-expanded={open}
                        onClick={() => setOpen(!open)}
                    >
                        {module.enabled ? 'Settings' : 'Set up'}
                        <ChevronDown className={cn('transition-transform', open && 'rotate-180')} />
                    </Button>
                </div>
            }
        >
            <form
                className="space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    save(module.enabled);
                }}
            >
                {module.fields.length > 0 && (
                    <div className="grid items-start gap-3 sm:grid-cols-2">
                        {module.fields.map((field) => {
                            const value = values[field.key] ?? '';
                            const set = (next: string) => setValues({ ...values, [field.key]: next });
                            const error = errors[`settings.${field.key}`];

                            if (field.kind === 'boolean') {
                                return (
                                    <label key={field.key} className="flex items-start gap-2 text-sm sm:col-span-2">
                                        <Checkbox
                                            className="mt-0.5"
                                            checked={value === 'true'}
                                            onChange={(e) => set(e.target.checked ? 'true' : 'false')}
                                        />
                                        <span>
                                            {field.label}
                                            {field.help && (
                                                <span className="block text-xs text-muted-foreground">
                                                    {field.help}
                                                </span>
                                            )}
                                        </span>
                                    </label>
                                );
                            }

                            const hint =
                                field.secret && module.saved[field.key]
                                    ? 'Saved. Leave blank to keep it.'
                                    : field.help || undefined;

                            return (
                                <div
                                    key={field.key}
                                    className={field.kind === 'textarea' ? 'sm:col-span-2' : undefined}
                                >
                                    <Field
                                        label={field.required ? field.label : `${field.label} (optional)`}
                                        hint={hint}
                                        error={error}
                                    >
                                        {field.kind === 'textarea' ? (
                                            <Textarea
                                                value={value}
                                                rows={5}
                                                spellCheck={false}
                                                className="font-mono text-xs"
                                                placeholder={field.placeholder}
                                                onChange={(e) => set(e.target.value)}
                                            />
                                        ) : (
                                            <Input
                                                type={
                                                    field.secret
                                                        ? 'password'
                                                        : field.kind === 'number'
                                                          ? 'number'
                                                          : field.kind === 'url'
                                                            ? 'url'
                                                            : 'text'
                                                }
                                                autoComplete={field.secret ? 'new-password' : 'off'}
                                                value={value}
                                                placeholder={
                                                    field.secret && module.saved[field.key]
                                                        ? '••••••••'
                                                        : field.placeholder
                                                }
                                                onChange={(e) => set(e.target.value)}
                                            />
                                        )}
                                    </Field>
                                </div>
                            );
                        })}
                    </div>
                )}
                {errors.settings && <p className="text-sm text-destructive">{errors.settings}</p>}
                <div className="flex flex-wrap gap-2">
                    {module.enabled ? (
                        <>
                            {module.fields.length > 0 && (
                                <Button type="submit" disabled={processing}>
                                    Save
                                </Button>
                            )}
                            <Button variant="outline" disabled={processing} onClick={() => save(false)}>
                                Turn off
                            </Button>
                        </>
                    ) : (
                        <Button disabled={processing} onClick={() => save(true)}>
                            Turn on
                        </Button>
                    )}
                </div>
            </form>
        </Panel>
    );
}
