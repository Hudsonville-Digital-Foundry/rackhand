import type { Service } from '@/types';

/** Services in their groups, groups in the order their first service comes. */
export function grouped(services: Service[]): [string, Service[]][] {
    const groups = new Map<string, Service[]>();
    for (const service of services) {
        const list = groups.get(service.group_name) ?? [];
        list.push(service);
        groups.set(service.group_name, list);
    }

    return [...groups.entries()];
}
