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
                <Table
                    headers={['What', 'Who', 'When', 'Details']}
                    stack={false}
                    hideOnPhones={[2, 3, 4]}
                    empty="Nothing has changed yet."
                >
                    {events.map((event) => (
                        <tr key={event.id}>
                            <Cell className="text-sm">
                                <span className="font-medium break-words">{event.subject}</span>
                                <span className="block font-mono text-xs text-muted-foreground">{event.action}</span>
                                <span className="block text-xs text-muted-foreground sm:hidden">
                                    {event.user_name}
                                    {event.via === 'mcp' && ' through Claude'} · {dateTime(event.created_at)}
                                    {event.details && <span className="block">{event.details}</span>}
                                </span>
                            </Cell>
                            <Cell className="text-sm">
                                {event.user_name}
                                {event.via === 'mcp' && (
                                    <Badge variant="calm" className="ml-2">
                                        AI
                                    </Badge>
                                )}
                            </Cell>
                            <Cell className="text-sm whitespace-nowrap text-muted-foreground">
                                {dateTime(event.created_at)}
                            </Cell>
                            <Cell className="text-xs text-muted-foreground">{event.details}</Cell>
                        </tr>
                    ))}
                </Table>
            </Panel>
        </AppLayout>
    );
}
