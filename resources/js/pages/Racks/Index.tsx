import { PageHeader } from '@/components/ui';
import Planner, { type PlannerProps } from '@/components/lab/Planner';
import AppLayout from '@/layouts/AppLayout';

export default function Index(props: PlannerProps) {
    return (
        <AppLayout title="Racks" wide>
            <PageHeader
                title="Racks"
                description={`Plan the layout, power, services and cabling at ${props.site.name}.`}
            />
            <Planner {...props} shown={props.racks} />
        </AppLayout>
    );
}
