import { Head, Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import BrandLogo from '@/components/BrandLogo';
import { IconClipboard, IconDownload, IconTrash } from '@/components/Icons';
import MemberHeader from '@/components/MemberHeader';
import ThemeSwitch from '@/components/ThemeSwitch';
import VideoFrame from '@/components/VideoFrame';
import { formatDateTime } from '@/components/format';
import { useDownloadPolling } from '@/components/useDownloadPolling';
import type { Download, MemberQuota, MemberUISettings, Platform } from '@/types';

interface WelcomeProps {
    guest?: boolean;
    platforms?: Platform[];
    recentDownloads?: Download[];
    quota?: MemberQuota;
    uiSettings?: MemberUISettings;
}

const SUPPORTED_HOSTS = [
    'tiktok.com',
    'www.tiktok.com',
    'm.tiktok.com',
    'vm.tiktok.com',
    'vt.tiktok.com',
    'x.com',
    'www.x.com',
    'mobile.x.com',
    'twitter.com',
    'www.twitter.com',
    'mobile.twitter.com',
    'instagram.com',
    'www.instagram.com',
    'm.instagram.com',
    'youtube.com',
    'www.youtube.com',
    'm.youtube.com',
    'youtu.be',
];

function extractFirstURL(raw: string): string {
    const match = raw.trim().match(/https?:\/\/[^\s<>"']+/i);
    if (!match) {
        return '';
    }
    return match[0].replace(/[.,!?;:)"']+$/, '');
}

function isSupportedLink(rawURL: string): boolean {
    try {
        const parsed = new URL(rawURL);
        if (parsed.protocol !== 'https:') {
            return false;
        }
        return SUPPORTED_HOSTS.includes(parsed.hostname.toLowerCase());
    } catch {
        return false;
    }
}

export default function Welcome({
    guest = true,
    platforms = [],
    recentDownloads = [],
    quota,
    uiSettings = { confirm_before_delete: true, allow_member_delete: true, auto_download_on_paste: true },
}: WelcomeProps) {
    const [urlInput, setUrlInput] = useState('');
    const [submitting, setSubmitting] = useState(false);
    const [errorMessage, setErrorMessage] = useState<string | null>(null);
    const [pasteHint, setPasteHint] = useState<string | null>(null);
    const { downloads, announcement, announce } = useDownloadPolling(recentDownloads, !guest);
    const [selectedIds, setSelectedIds] = useState<number[]>([]);
    const [confirmingBulk, setConfirmingBulk] = useState(false);
    const [bulkDeleting, setBulkDeleting] = useState(false);
    const inputRef = useRef<HTMLInputElement>(null);
    const lastSubmittedRef = useRef<string>('');

    useEffect(() => {
        setSelectedIds((prev) => prev.filter((id) => recentDownloads.some((d) => d.id === id)));
    }, [recentDownloads]);

    useEffect(() => {
        if (guest) {
            return;
        }
        if (typeof window !== 'undefined' && window.innerWidth >= 1024) {
            inputRef.current?.focus();
        }
    }, [guest]);

    if (guest) {
        return (
            <>
                <Head title="RAF Downloader" />
                <div className="flex min-h-screen flex-col bg-canvas text-ink">
                    <header className="border-b-2 border-border bg-surface">
                        <div className="mx-auto flex h-14 max-w-5xl items-center justify-between px-4 sm:px-6">
                            <BrandLogo className="h-7 w-auto sm:h-8" />
                            <ThemeSwitch />
                        </div>
                    </header>

                    <main className="flex flex-1 items-center justify-center px-4 py-12">
                        <div className="retro-panel w-full max-w-sm rounded-[6px] p-6 text-center">
                            <h1 className="font-display text-[24px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                                Sign in to download videos
                            </h1>
                            <p className="mt-2 text-[15px] text-ink-muted">Private media shelf for invited members.</p>
                            <Link
                                href="/login"
                                prefetch
                                className="retro-btn mt-5 inline-flex w-full items-center justify-center rounded-[4px] border border-accent bg-accent px-4 py-2.5 text-[14px] font-medium text-on-accent hover:bg-accent-hover"
                            >
                                Sign in
                            </Link>
                        </div>
                    </main>
                </div>
            </>
        );
    }

    const limitReached = quota ? quota.remaining <= 0 : false;

    const submitLink = (rawText: string) => {
        if (submitting || limitReached) {
            return;
        }
        const extracted = extractFirstURL(rawText);
        if (!extracted) {
            setErrorMessage('Paste a valid HTTPS link.');
            return;
        }
        if (lastSubmittedRef.current === extracted && submitting) {
            return;
        }

        lastSubmittedRef.current = extracted;
        setSubmitting(true);
        setErrorMessage(null);
        setPasteHint(null);

        router.post(
            '/downloads',
            { source_url: extracted },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setUrlInput('');
                    announce('Download queued.');
                },
                onError: (errors) => {
                    setErrorMessage(errors.source_url || 'Could not queue this link.');
                },
                onFinish: () => {
                    setSubmitting(false);
                },
            },
        );
    };

    const handleFormSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        submitLink(urlInput);
    };

    const handlePasteInput = (e: React.ClipboardEvent<HTMLInputElement>) => {
        const pasted = e.clipboardData.getData('text');
        const extracted = extractFirstURL(pasted);
        if (extracted && isSupportedLink(extracted)) {
            e.preventDefault();
            setUrlInput(extracted);
            if (uiSettings.auto_download_on_paste) {
                submitLink(extracted);
            }
        }
    };

    const handlePasteButton = async () => {
        setPasteHint(null);
        if (!navigator.clipboard?.readText) {
            inputRef.current?.focus();
            setPasteHint('Clipboard access unavailable. Paste directly into the box (Ctrl+V / Cmd+V).');
            return;
        }
        try {
            const text = await navigator.clipboard.readText();
            const extracted = extractFirstURL(text);
            if (!extracted) {
                inputRef.current?.focus();
                setPasteHint('No link found in clipboard.');
                return;
            }
            setUrlInput(extracted);
            if (uiSettings.auto_download_on_paste && isSupportedLink(extracted)) {
                submitLink(extracted);
            } else {
                inputRef.current?.focus();
            }
        } catch {
            inputRef.current?.focus();
            setPasteHint('Clipboard permission denied. Paste directly into the box.');
        }
    };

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

    const platformNames = platforms.map((p) => p.name).join(', ');

    return (
        <>
            <Head title="RAF Downloader" />
            <div className="min-h-screen bg-canvas text-ink">
                <MemberHeader />

                <main className="mx-auto max-w-5xl px-4 py-6 sm:px-6 lg:py-10">
                    <div className="sr-only" aria-live="polite">
                        {announcement}
                    </div>

                    <section className="retro-panel rounded-[6px] p-4 sm:p-6">
                        <h1 className="font-display text-[22px] leading-tight font-semibold tracking-[-0.025em] text-ink sm:text-[26px]">
                            Paste a video link
                        </h1>

                        <form onSubmit={handleFormSubmit} className="mt-3.5 flex flex-col gap-2.5 sm:mt-4 sm:flex-row">
                            <input
                                ref={inputRef}
                                type="text"
                                value={urlInput}
                                disabled={limitReached || submitting}
                                onChange={(e) => {
                                    setUrlInput(e.target.value);
                                    if (errorMessage) {
                                        setErrorMessage(null);
                                    }
                                }}
                                onPaste={handlePasteInput}
                                placeholder="https://www.tiktok.com/... or https://x.com/..."
                                aria-label="Video URL"
                                className="w-full flex-1 rounded-[4px] border border-border bg-surface px-3.5 py-2.5 text-[16px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none disabled:bg-surface-subtle disabled:opacity-60 sm:text-[15px]"
                            />
                            <div className="flex gap-2">
                                <button
                                    type="button"
                                    disabled={limitReached || submitting}
                                    onClick={() => {
                                        void handlePasteButton();
                                    }}
                                    className="inline-flex min-h-[44px] flex-1 items-center justify-center gap-1.5 rounded-[4px] border border-border bg-surface px-4 py-2.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50 sm:min-h-0 sm:flex-none"
                                >
                                    <IconClipboard className="h-4 w-4" />
                                    <span>Paste</span>
                                </button>
                                <button
                                    type="submit"
                                    disabled={limitReached || submitting || !urlInput.trim()}
                                    className="retro-btn inline-flex min-h-[44px] flex-1 items-center justify-center gap-1.5 rounded-[4px] border border-accent bg-accent px-5 py-2.5 text-[14px] font-medium text-on-accent hover:bg-accent-hover disabled:opacity-60 sm:min-h-0 sm:flex-none"
                                >
                                    <IconDownload className="h-4 w-4" />
                                    <span>{submitting ? 'Downloading...' : 'Download'}</span>
                                </button>
                            </div>
                        </form>

                        {submitting && (
                            <div className="mt-3 space-y-1.5" role="status" aria-live="polite">
                                <div className="flex items-center gap-2 text-[13px] font-medium text-ink">
                                    <span
                                        className="h-2 w-2 shrink-0 animate-pulse rounded-full bg-safelight"
                                        aria-hidden="true"
                                    />
                                    <span>Queueing download...</span>
                                </div>
                                <div className="h-1.5 w-full overflow-hidden rounded-[2px] bg-border">
                                    <div className="safelight-bar brand-progress h-full w-1/3" />
                                </div>
                            </div>
                        )}

                        {errorMessage && <p className="mt-2 text-[13px] text-danger">{errorMessage}</p>}
                        {pasteHint && <p className="mt-2 text-[13px] text-ink-muted">{pasteHint}</p>}

                        <div className="mt-3 flex flex-wrap items-center justify-between gap-2 text-[13px] text-ink-muted tabular-nums">
                            <span>{platformNames || 'No platforms enabled'}</span>
                            {quota && (
                                <span>
                                    {limitReached
                                        ? quota.next_slot_at
                                            ? `Daily limit reached · next slot ${formatDateTime(quota.next_slot_at)}`
                                            : 'Daily limit reached'
                                        : `${quota.remaining} of ${quota.limit} left today`}
                                </span>
                            )}
                        </div>
                    </section>

                    <section className="mt-8">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">
                                Your recent videos
                            </h2>
                            <div className="flex items-center gap-4">
                                {uiSettings.allow_member_delete && downloads.length > 0 && (
                                    <button
                                        type="button"
                                        onClick={() => {
                                            setConfirmingBulk(false);
                                            setSelectedIds(
                                                selectedIds.length === downloads.length
                                                    ? []
                                                    : downloads.map((d) => d.id),
                                            );
                                        }}
                                        className="text-[13px] font-medium text-ink-muted transition-colors duration-150 hover:text-ink"
                                    >
                                        {selectedIds.length === downloads.length ? 'Clear selection' : 'Select all'}
                                    </button>
                                )}
                                {downloads.length > 0 && (
                                    <Link
                                        href="/downloads"
                                        prefetch
                                        className="text-[14px] font-medium text-accent transition-colors duration-150 hover:text-accent-hover"
                                    >
                                        History
                                    </Link>
                                )}
                            </div>
                        </div>

                        {uiSettings.allow_member_delete && selectedIds.length > 0 && (
                            <div className="retro-panel mt-3 flex flex-wrap items-center justify-between gap-3 rounded-[4px] px-3.5 py-2.5">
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

                        {downloads.length === 0 ? (
                            <p className="mt-4 text-[15px] text-ink-muted">Videos you download appear here.</p>
                        ) : (
                            <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4 lg:grid-cols-4">
                                {downloads.map((dl) => (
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
                    </section>
                </main>
            </div>
        </>
    );
}
