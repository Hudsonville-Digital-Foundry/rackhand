import { Link } from '@inertiajs/react';

import { PageHeader } from '@/components/ui';
import Planner, { type PlannerProps } from '@/components/lab/Planner';
import AppLayout from '@/layouts/AppLayout';

export default function Show(props: PlannerProps) {
    const rack = props.racks.find((r) => r.id === props.rack_id)!;

    return (
        <AppLayout title={rack.name} wide>
            <PageHeader
                title={rack.name}
                description={
                    <>
                        <Link href="/racks" className="text-primary hover:underline">
                            Racks
                        </Link>{' '}
                        at {props.site.name}
                        {rack.notes && <span className="mt-1 block whitespace-pre-line">{rack.notes}</span>}
                    </>
                }
            />
            <Planner {...props} shown={[rack]} initialSides="both" />
        </AppLayout>
    );
}
