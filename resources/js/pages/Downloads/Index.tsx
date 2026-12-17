import { Head, Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { IconTrash } from '@/components/Icons';
import MemberHeader from '@/components/MemberHeader';
import VideoFrame from '@/components/VideoFrame';
import { useDownloadPolling } from '@/components/useDownloadPolling';
import type { Download, MemberUISettings, Paginated } from '@/types';

interface MemberDownloadsIndexProps {
    downloads: Paginated<Download>;
    uiSettings?: MemberUISettings;
}

export default function MemberDownloadsIndex({
    downloads,
    uiSettings = { confirm_before_delete: true, allow_member_delete: true, auto_download_on_paste: true },
}: MemberDownloadsIndexProps) {
    const { downloads: liveDownloads, announcement } = useDownloadPolling(downloads.data, true);
    const [selectedIds, setSelectedIds] = useState<number[]>([]);
    const [confirmingBulk, setConfirmingBulk] = useState(false);
    const [bulkDeleting, setBulkDeleting] = useState(false);

    useEffect(() => {
        setSelectedIds((prev) => prev.filter((id) => downloads.data.some((d) => d.id === id)));
    }, [downloads.data]);

    const toggleSelect = (id: number) => {
        setConfirmingBulk(false);
        setSelectedIds((prev) => (prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]));
    };

    const handleBulkDelete = () => {
        if (selectedIds.length === 0) {
            return;
        }
        if (uiSettings.confirm_before_delete && !confirmingBulk) {
            setConfirmingBulk(true);
            return;
        }
        setBulkDeleting(true);
        router.post(
            '/downloads/bulk-delete',
            { ids: selectedIds },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setSelectedIds([]);
                    setConfirmingBulk(false);
                },
                onFinish: () => setBulkDeleting(false),
            },
        );
    };

    return (
        <>
            <Head title="History - RAF Downloader" />
            <div className="min-h-screen bg-canvas text-ink">
                <MemberHeader />

                <main className="mx-auto max-w-5xl px-4 py-6 sm:px-6 lg:py-10">
                    <div className="sr-only" aria-live="polite">
                        {announcement}
                    </div>
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <h1 className="font-display text-[24px] leading-tight font-semibold tracking-[-0.025em] text-ink sm:text-[26px]">
                            History
                        </h1>
                        <div className="flex items-center gap-4">
                            {uiSettings.allow_member_delete && downloads.data.length > 0 && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        setConfirmingBulk(false);
                                        setSelectedIds(
                                            selectedIds.length === downloads.data.length
                                                ? []
                                                : downloads.data.map((d) => d.id),
                                        );
                                    }}
                                    className="text-[13px] font-medium text-ink-muted transition-colors duration-150 hover:text-ink"
                                >
                                    {selectedIds.length === downloads.data.length ? 'Clear selection' : 'Select all'}
                                </button>
                            )}
                            <Link
                                href="/"
                                prefetch
                                className="text-[14px] font-medium text-accent transition-colors duration-150 hover:text-accent-hover"
                            >
                                New download
                            </Link>
                        </div>
                    </div>

                    {uiSettings.allow_member_delete && selectedIds.length > 0 && (
                        <div className="retro-panel mt-4 flex flex-wrap items-center justify-between gap-3 rounded-[4px] px-3.5 py-2.5">
                            <span className="text-[13px] font-medium text-ink tabular-nums">
                                {selectedIds.length} selected
                            </span>
                            <div className="flex flex-wrap items-center gap-2">
                                <button
                                    type="button"
                                    onClick={() => {
                                        setSelectedIds([]);
                                        setConfirmingBulk(false);
                                    }}
                                    className="rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[13px] font-medium text-ink-muted hover:text-ink"
                                >
                                    Clear
                                </button>
                                {confirmingBulk ? (
                                    <>
                                        <button
                                            type="button"
                                            disabled={bulkDeleting}
                                            onClick={handleBulkDelete}
                                            className="rounded-[4px] border border-danger bg-danger px-3 py-1.5 text-[13px] font-medium text-on-accent hover:opacity-90 disabled:opacity-60"
                                        >
                                            {bulkDeleting ? 'Deleting...' : 'Confirm delete'}
                                        </button>
                                        <button
                                            type="button"
                                            disabled={bulkDeleting}
                                            onClick={() => setConfirmingBulk(false)}
                                            className="rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[13px] font-medium text-ink"
                                        >
                                            Cancel
                                        </button>
                                    </>
                                ) : (
                                    <button
                                        type="button"
                                        disabled={bulkDeleting}
                                        onClick={handleBulkDelete}
                                        className="inline-flex items-center gap-1.5 rounded-[4px] border border-danger bg-surface px-3 py-1.5 text-[13px] font-medium text-danger hover:bg-surface-subtle disabled:opacity-60"
                                    >
                                        <IconTrash className="h-3.5 w-3.5" />
                                        <span>Delete selected</span>
                                    </button>
                                )}
                            </div>
                        </div>
                    )}

                    {downloads.data.length === 0 ? (
                        <p className="mt-6 text-[15px] text-ink-muted">Videos you download appear here.</p>
                    ) : (
                        <div className="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4 lg:grid-cols-4">
                            {liveDownloads.map((dl) => (
                                <VideoFrame
                                    key={dl.id}
                                    download={dl}
                                    selectable={uiSettings.allow_member_delete}
                                    selected={selectedIds.includes(dl.id)}
                                    onToggleSelect={toggleSelect}
                                    canDelete={uiSettings.allow_member_delete}
                                    confirmDelete={uiSettings.confirm_before_delete}
                                />
                            ))}
                        </div>
                    )}

                    {downloads.last_page > 1 && (
                        <div className="mt-8 flex items-center justify-between border-t border-border pt-4 text-[14px] text-ink-muted">
                            <span className="tabular-nums">
                                Page {downloads.current_page} of {downloads.last_page} ({downloads.total} total)
                            </span>
                            <div className="flex items-center gap-2">
                                {downloads.prev_page_url && (
                                    <Link
                                        href={downloads.prev_page_url}
                                        className="rounded-[4px] border border-border bg-surface px-3.5 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle"
                                    >
                                        Previous
                                    </Link>
                                )}
                                {downloads.next_page_url && (
                                    <Link
                                        href={downloads.next_page_url}
                                        className="rounded-[4px] border border-border bg-surface px-3.5 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle"
                                    >
                                        Next
                                    </Link>
                                )}
                            </div>
                        </div>
                    )}
                </main>
            </div>
        </>
    );
}
