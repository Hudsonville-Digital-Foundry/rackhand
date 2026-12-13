import type { LiveChannel, LiveEventHandler, LiveTransport } from '@inertiajs/core';
import { useEffect } from 'react';

/** A change someone made to the lab, as the stream sends it. */
export type Change = { channel: string; event: string; by: number | null; by_name: string; note: string };

type Listener<T> = (value: T) => void;

/**
 * Rackhand's live updates: one server-sent event stream per tab (GET /live) carries every change
 * the page follows, so no WebSocket server is needed. Props that follow a change with LiveOn on the
 * server subscribe here, as an Inertia live transport.
 *
 * The server ends each stream after a few minutes and the page opens a fresh one from the last
 * change it saw, so nothing is missed. A hidden tab closes its stream, and Inertia reloads every
 * live prop once the tab is shown again.
 */
function createLive() {
    const subscribers = new Map<string, Set<{ event: string; handler: LiveEventHandler }>>();
    const statusListeners = new Set<(connected: boolean) => void>();
    const changeListeners = new Set<Listener<Change>>();
    let stream: EventSource | null = null;
    let streaming = '';
    let lastId = '';
    let pending: ReturnType<typeof setTimeout> | undefined;

    const report = (connected: boolean) => statusListeners.forEach((listener) => listener(connected));

    const close = () => {
        stream?.close();
        stream = null;
        streaming = '';
    };

    const open = () => {
        const channels = [...subscribers.keys()].sort();
        const wanted = channels.join(' ');
        if (wanted === streaming && stream) return;
        close();
        if (channels.length === 0 || document.hidden || typeof EventSource === 'undefined') return;

        const query = new URLSearchParams();
        channels.forEach((channel) => query.append('channel', channel));
        if (lastId) query.set('after', lastId);

        const source = new EventSource(`/live?${query}`);
        stream = source;
        streaming = wanted;
        source.addEventListener('open', () => report(true));
        source.addEventListener('error', () => {
            report(false);
            // The browser retries a dropped stream by itself, but gives up on a refused one.
            if (source.readyState === EventSource.CLOSED && stream === source) {
                close();
                pending = setTimeout(open, 30000);
            }
        });
        source.addEventListener('live', (message) => {
            const event = message as MessageEvent<string>;
            lastId = event.lastEventId || lastId;
            const change = JSON.parse(event.data) as Change;
            subscribers.get(change.channel)?.forEach((subscriber) => {
                if (subscriber.event === change.event) subscriber.handler({});
            });
            changeListeners.forEach((listener) => listener(change));
        });
        source.addEventListener('update', (message) => {
            if ((message as MessageEvent<string>).data !== '</stream>') return;
            close();
            pending = setTimeout(open, 250);
        });
    };

    // Subscriptions change together when a page swaps, so they reopen the stream once.
    const reopen = () => {
        clearTimeout(pending);
        pending = setTimeout(open, 50);
    };

    if (typeof document !== 'undefined') {
        document.addEventListener('visibilitychange', () => {
            if (document.hidden) {
                clearTimeout(pending);
                close();
                report(false);
            } else {
                open();
            }
        });
    }

    const transport: LiveTransport = {
        subscribe(channel: LiveChannel, event: string, handler: LiveEventHandler) {
            const name = channel.type === 'public' ? channel.name : `${channel.type}-${channel.name}`;
            const subscriber = { event, handler };
            const set = subscribers.get(name) ?? new Set();
            set.add(subscriber);
            subscribers.set(name, set);
            reopen();

            return () => {
                set.delete(subscriber);
                if (set.size === 0) subscribers.delete(name);
                reopen();
            };
        },
        onStatusChange(callback) {
            statusListeners.add(callback);

            return () => {
                statusListeners.delete(callback);
            };
        },
    };

    return {
        transport,
        onChange(listener: Listener<Change>) {
            changeListeners.add(listener);
            return () => {
                changeListeners.delete(listener);
            };
        },
    };
}

export const live = createLive();

/** Keeps the tab's stream open on every signed-in page, so change notes show anywhere. */
export function useLab(signedIn: boolean) {
    useEffect(() => {
        if (!signedIn) return;

        return live.transport.subscribe({ type: 'private', name: 'lab' }, 'LabChanged', () => {});
    }, [signedIn]);
}
