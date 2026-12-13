import { Badge, Cell, PageHeader, Panel, Table } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { dateTime } from '@/lib/format';
import type { AuditEvent } from '@/types';

export default function Index({ events }: { events: AuditEvent[] }) {
    return (
        <AppLayout title="Audit log">
            <PageHeader
                title="Audit log"
                description="Who changed what, through the app or through Claude, newest first."
            />
            <Panel>
                <Table headers={['When', 'Who', 'What', '']} hideOnPhones={[4]} empty="Nothing has changed yet.">
                    {events.map((event) => (
                        <tr key={event.id}>
                            <Cell className="text-sm whitespace-nowrap text-muted-foreground">
                                {dateTime(event.created_at)}
                            </Cell>
                            <Cell className="text-sm">
                                {event.user_name}
                                {event.via === 'mcp' && (
                                    <Badge variant="calm" className="ml-2">
                                        AI
                                    </Badge>
                                )}
                            </Cell>
                            <Cell className="text-sm">
                                <span className="font-mono text-xs">{event.action}</span>{' '}
                                <span className="font-medium">{event.subject}</span>
                            </Cell>
                            <Cell className="text-xs text-muted-foreground">{event.details}</Cell>
                        </tr>
                    ))}
                </Table>
            </Panel>
        </AppLayout>
    );
}
