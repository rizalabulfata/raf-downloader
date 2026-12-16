import { Head, Link } from '@inertiajs/react';

import MemberHeader from '@/components/MemberHeader';
import VideoFrame from '@/components/VideoFrame';
import type { Download, Paginated } from '@/types';

interface MemberDownloadsIndexProps {
    downloads: Paginated<Download>;
}

export default function MemberDownloadsIndex({ downloads }: MemberDownloadsIndexProps) {
    return (
        <>
            <Head title="History - si-downloader" />
            <div className="min-h-screen bg-canvas text-ink">
                <MemberHeader />

                <main className="mx-auto max-w-5xl px-4 py-6 sm:px-6 lg:py-10">
                    <div className="flex items-center justify-between">
                        <h1 className="font-display text-[26px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                            History
                        </h1>
                        <Link
                            href="/"
                            className="text-[14px] font-medium text-accent transition-colors duration-150 hover:text-accent-hover"
                        >
                            New download
                        </Link>
                    </div>

                    {downloads.data.length === 0 ? (
                        <p className="mt-6 text-[15px] text-ink-muted">Videos you download appear here.</p>
                    ) : (
                        <div className="mt-5 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
                            {downloads.data.map((dl) => (
                                <VideoFrame key={dl.id} download={dl} />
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
