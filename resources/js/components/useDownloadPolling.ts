import { useEffect, useRef, useState } from 'react';

import type { Download } from '@/types';

const MAX_POLL_TICKS = 100;

function hasDownloadChanged(prev: Download, next: Download): boolean {
    return (
        prev.status !== next.status ||
        prev.progress !== next.progress ||
        prev.updated_at !== next.updated_at ||
        prev.file_path !== next.file_path ||
        prev.thumbnail_path !== next.thumbnail_path ||
        prev.error_message !== next.error_message
    );
}

function nextPollDelay(ticks: number): number {
    if (ticks <= 10) {
        return 1500;
    }
    if (ticks <= 30) {
        return 3000;
    }
    return 8000;
}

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

        let cancelled = false;
        let ticks = 0;
        let timer: ReturnType<typeof setTimeout> | undefined;
        let controller: AbortController | undefined;

        const schedule = (delay: number) => {
            if (cancelled || ticks >= MAX_POLL_TICKS) {
                return;
            }
            timer = setTimeout(() => {
                void poll();
            }, delay);
        };

        const poll = async () => {
            if (cancelled || ticks >= MAX_POLL_TICKS) {
                return;
            }
            if (typeof document !== 'undefined' && document.visibilityState === 'hidden') {
                return;
            }

            ticks += 1;
            controller?.abort();
            controller = new AbortController();

            try {
                const res = await fetch(`/downloads/status?ids=${encodeURIComponent(activeKey)}`, {
                    headers: { Accept: 'application/json' },
                    credentials: 'same-origin',
                    signal: controller.signal,
                });

                if (!cancelled && res.ok) {
                    const updates = (await res.json()) as Download[];
                    const byId = new Map<number, Download>();
                    for (const item of updates) {
                        byId.set(item.id, item);
                    }

                    if (byId.size > 0) {
                        setDownloads((prev) => {
                            let changed = false;
                            const nextList = prev.map((d) => {
                                const updated = byId.get(d.id);
                                if (updated && hasDownloadChanged(d, updated)) {
                                    changed = true;
                                    return updated;
                                }
                                return d;
                            });
                            return changed ? nextList : prev;
                        });
                    }
                }
            } catch {
                // ignore aborted or transient network errors during polling
            }

            schedule(nextPollDelay(ticks));
        };

        const onVisibilityChange = () => {
            if (document.visibilityState === 'visible' && !cancelled && ticks < MAX_POLL_TICKS) {
                if (timer) {
                    clearTimeout(timer);
                }
                schedule(250);
            }
        };

        if (typeof document !== 'undefined') {
            document.addEventListener('visibilitychange', onVisibilityChange);
        }

        schedule(1500);

        return () => {
            cancelled = true;
            if (timer) {
                clearTimeout(timer);
            }
            controller?.abort();
            if (typeof document !== 'undefined') {
                document.removeEventListener('visibilitychange', onVisibilityChange);
            }
        };
    }, [enabled, activeKey]);

    return { downloads, announcement, announce: setAnnouncement };
}
