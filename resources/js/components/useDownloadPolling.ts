import { useEffect, useRef, useState } from 'react';

import type { Download } from '@/types';

export function useDownloadPolling(initialDownloads: Download[], enabled = true) {
    const [downloads, setDownloads] = useState<Download[]>(initialDownloads);
    const [announcement, setAnnouncement] = useState('');
    const prevStatusesRef = useRef<Record<number, string>>({});

    useEffect(() => {
        setDownloads(initialDownloads);
    }, [initialDownloads]);

    useEffect(() => {
        for (const dl of downloads) {
            const prev = prevStatusesRef.current[dl.id];
            if (prev && prev !== dl.status) {
                if (dl.status === 'queued') {
                    setAnnouncement(`Download queued: ${dl.title || dl.source_url}`);
                } else if (dl.status === 'completed') {
                    setAnnouncement(`Download ready: ${dl.title || dl.source_url}`);
                } else if (dl.status === 'failed') {
                    setAnnouncement(`Download failed: ${dl.error_message || dl.source_url}`);
                }
            }
            prevStatusesRef.current[dl.id] = dl.status;
        }
    }, [downloads]);

    const activeKey = downloads
        .filter((d) => d.status === 'queued' || d.status === 'processing')
        .map((d) => d.id)
        .join(',');

    useEffect(() => {
        if (!enabled || !activeKey) {
            return;
        }

        const activeIds = activeKey.split(',').map(Number);
        let cancelled = false;
        let ticks = 0;
        let timer: ReturnType<typeof setTimeout>;

        const poll = async () => {
            ticks += 1;
            try {
                const updates = await Promise.all(
                    activeIds.map(async (id) => {
                        const res = await fetch(`/downloads/${id}`, {
                            headers: { Accept: 'application/json' },
                            credentials: 'same-origin',
                        });
                        if (!res.ok) {
                            return null;
                        }
                        return (await res.json()) as Download;
                    }),
                );

                if (cancelled) {
                    return;
                }

                const byId = new Map<number, Download>();
                for (const item of updates) {
                    if (item) {
                        byId.set(item.id, item);
                    }
                }
                if (byId.size > 0) {
                    setDownloads((prev) => prev.map((d) => byId.get(d.id) ?? d));
                }
            } catch {
                // ignore transient network errors during polling
            }

            if (!cancelled) {
                const delay = ticks >= 15 ? 3000 : 1500;
                timer = setTimeout(() => {
                    void poll();
                }, delay);
            }
        };

        timer = setTimeout(() => {
            void poll();
        }, 1500);

        return () => {
            cancelled = true;
            clearTimeout(timer);
        };
    }, [enabled, activeKey]);

    return { downloads, announcement, announce: setAnnouncement };
}
