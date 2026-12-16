import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import type { SharedPageProps } from '@/types';

interface AdminLayoutProps {
    title: string;
    children: React.ReactNode;
}

const navItems = [
    { label: 'Dashboard', href: '/admin', exact: true },
    { label: 'Downloads', href: '/admin/downloads', exact: false },
    { label: 'Platforms', href: '/admin/platforms', exact: false },
    { label: 'Telegram', href: '/admin/telegram', exact: false },
    { label: 'Settings', href: '/admin/settings', exact: false },
] as const;

function isNavActive(url: string, href: string, exact: boolean): boolean {
    const path = url.split('?')[0];
    if (exact) {
        return path === href;
    }

    return path === href || path.startsWith(`${href}/`);
}

export default function AdminLayout({ title, children }: AdminLayoutProps) {
    const { props, url, flash } = usePage<SharedPageProps>();
    const [drawerOpen, setDrawerOpen] = useState(false);
    const [dismissedFlash, setDismissedFlash] = useState<string | null>(null);

    const successMessage = typeof flash?.success === 'string' ? flash.success : null;
    const errorMessage = typeof flash?.error === 'string' ? flash.error : null;
    const activeMessage = errorMessage ?? successMessage;
    const isErrorFlash = Boolean(errorMessage);
    const showFlash = Boolean(activeMessage && activeMessage !== dismissedFlash);

    const renderNavLinks = (onNavigate?: () => void) => (
        <nav aria-label="Admin navigation" className="flex flex-col gap-1 px-3 py-4">
            {navItems.map((item) => {
                const active = isNavActive(url, item.href, item.exact);
                return (
                    <Link
                        key={item.href}
                        href={item.href}
                        onClick={onNavigate}
                        className={`flex items-center rounded-md border-l-2 px-3 py-2 text-[14px] transition-[background-color,color,border-color] duration-150 ${
                            active
                                ? 'border-accent bg-surface-subtle font-medium text-ink'
                                : 'border-transparent text-ink-muted hover:bg-surface-subtle/60 hover:text-ink'
                        }`}
                    >
                        {item.label}
                    </Link>
                );
            })}
        </nav>
    );

    return (
        <>
            <Head title={`${title} - si-downloader`} />
            <div className="min-h-screen bg-canvas text-ink">
                <aside className="fixed inset-y-0 left-0 z-30 hidden w-60 flex-col border-r border-border bg-surface lg:flex">
                    <div className="flex h-14 items-center border-b border-border px-5">
                        <Link href="/admin" className="text-[18px] font-bold tracking-[-0.025em] text-ink">
                            si-downloader
                        </Link>
                    </div>
                    <div className="flex-1 overflow-y-auto">{renderNavLinks()}</div>
                </aside>

                {drawerOpen && (
                    <div className="fixed inset-0 z-40 lg:hidden" role="dialog" aria-modal="true">
                        <div
                            className="fixed inset-0 bg-ink/30 transition-opacity duration-150"
                            onClick={() => setDrawerOpen(false)}
                        />
                        <aside className="fixed inset-y-0 left-0 flex w-60 flex-col border-r border-border bg-surface transition-transform duration-150">
                            <div className="flex h-14 items-center justify-between border-b border-border px-5">
                                <Link
                                    href="/admin"
                                    onClick={() => setDrawerOpen(false)}
                                    className="text-[18px] font-bold tracking-[-0.025em] text-ink"
                                >
                                    si-downloader
                                </Link>
                                <button
                                    type="button"
                                    onClick={() => setDrawerOpen(false)}
                                    className="rounded-md px-2 py-1 text-[14px] text-ink-muted hover:bg-surface-subtle hover:text-ink"
                                    aria-label="Close navigation"
                                >
                                    Close
                                </button>
                            </div>
                            <div className="flex-1 overflow-y-auto">{renderNavLinks(() => setDrawerOpen(false))}</div>
                        </aside>
                    </div>
                )}

                <div className="flex min-h-screen flex-col lg:pl-60">
                    <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b border-border bg-surface px-4 sm:px-6">
                        <div className="flex items-center gap-3">
                            <button
                                type="button"
                                onClick={() => setDrawerOpen(true)}
                                className="rounded-md border border-border bg-surface px-2.5 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle lg:hidden"
                                aria-label="Open navigation"
                            >
                                Menu
                            </button>
                            <Link
                                href="/admin"
                                className="text-[17px] font-bold tracking-[-0.025em] text-ink lg:hidden"
                            >
                                si-downloader
                            </Link>
                        </div>

                        <div className="flex items-center gap-4">
                            {props.auth.user && (
                                <span className="text-[14px] font-medium text-ink">{props.auth.user.name}</span>
                            )}
                            <Form action="/logout" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                                    >
                                        Sign out
                                    </button>
                                )}
                            </Form>
                        </div>
                    </header>

                    <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:px-6 lg:py-8">
                        {showFlash && activeMessage && (
                            <div
                                role="status"
                                className={`mb-6 flex items-center justify-between gap-4 rounded-md border border-border border-l-4 bg-surface px-4 py-3 text-[14px] text-ink ${
                                    isErrorFlash ? 'border-l-status-failed' : 'border-l-status-completed'
                                }`}
                            >
                                <span>{activeMessage}</span>
                                <button
                                    type="button"
                                    onClick={() => setDismissedFlash(activeMessage)}
                                    className="text-[13px] font-medium text-ink-muted hover:text-ink"
                                >
                                    Dismiss
                                </button>
                            </div>
                        )}

                        {children}
                    </main>
                </div>
            </div>
        </>
    );
}
