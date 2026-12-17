import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import BrandLogo from '@/components/BrandLogo';
import { IconLogOut } from '@/components/Icons';
import ThemeSwitch from '@/components/ThemeSwitch';
import type { SharedPageProps } from '@/types';

interface AdminLayoutProps {
    title: string;
    children: React.ReactNode;
}

const navItems = [
    { label: 'Dashboard', href: '/admin', exact: true },
    { label: 'Downloads', href: '/admin/downloads', exact: false },
    { label: 'Reports', href: '/admin/reports', exact: false },
    { label: 'People', href: '/admin/users', exact: false },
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

    useEffect(() => {
        if (!activeMessage) {
            return;
        }
        setDismissedFlash(null);
        const timer = setTimeout(() => {
            setDismissedFlash(activeMessage);
        }, 4000);
        return () => clearTimeout(timer);
    }, [activeMessage]);

    const renderNavLinks = (onNavigate?: () => void) => (
        <nav aria-label="Admin navigation" className="flex flex-col gap-1 px-3 py-4">
            {navItems.map((item) => {
                const active = isNavActive(url, item.href, item.exact);
                return (
                    <Link
                        key={item.href}
                        href={item.href}
                        prefetch
                        onClick={onNavigate}
                        className={`flex items-center rounded-[4px] border-l-[3px] px-3 py-2 text-[14px] transition-[background-color,color,border-color] duration-150 ${
                            active
                                ? 'border-accent bg-surface-subtle font-medium text-ink'
                                : 'border-transparent text-ink-muted hover:bg-surface-subtle/60 hover:text-ink'
                        }`}
                    >
                        {item.label}
                    </Link>
                );
            })}
            <div className="mt-4 border-t border-border pt-4">
                <Link
                    href="/"
                    prefetch
                    onClick={onNavigate}
                    className="flex items-center rounded-[4px] px-3 py-2 text-[14px] text-ink-muted transition-colors duration-150 hover:bg-surface-subtle/60 hover:text-ink"
                >
                    Member view
                </Link>
            </div>
        </nav>
    );

    return (
        <>
            <Head title={`${title} - RAF Downloader`} />
            <div className="min-h-screen bg-canvas text-ink">
                <aside className="fixed inset-y-0 left-0 z-30 hidden w-[232px] flex-col border-r-2 border-border bg-surface lg:flex">
                    <div className="flex h-14 items-center border-b-2 border-border px-5">
                        <Link href="/admin" className="inline-flex items-center">
                            <BrandLogo className="h-7 w-auto" />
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
                        <aside className="fixed inset-y-0 left-0 flex w-[232px] flex-col border-r-2 border-border bg-surface transition-transform duration-150">
                            <div className="flex h-14 items-center justify-between border-b-2 border-border px-5">
                                <Link
                                    href="/admin"
                                    onClick={() => setDrawerOpen(false)}
                                    className="inline-flex items-center"
                                >
                                    <BrandLogo className="h-7 w-auto" />
                                </Link>
                                <button
                                    type="button"
                                    onClick={() => setDrawerOpen(false)}
                                    className="rounded-[4px] px-2 py-1 text-[14px] text-ink-muted hover:bg-surface-subtle hover:text-ink"
                                    aria-label="Close navigation"
                                >
                                    Close
                                </button>
                            </div>
                            <div className="flex-1 overflow-y-auto">{renderNavLinks(() => setDrawerOpen(false))}</div>
                            <div className="border-t border-border p-4">
                                <ThemeSwitch />
                            </div>
                        </aside>
                    </div>
                )}

                <div className="flex min-h-screen flex-col lg:pl-[232px]">
                    <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b-2 border-border bg-surface px-4 sm:px-6">
                        <div className="flex items-center gap-3">
                            <button
                                type="button"
                                onClick={() => setDrawerOpen(true)}
                                className="rounded-[4px] border border-border bg-surface px-2.5 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle lg:hidden"
                                aria-label="Open navigation"
                            >
                                Menu
                            </button>
                            <Link href="/admin" className="inline-flex items-center lg:hidden">
                                <BrandLogo className="h-7 w-auto" />
                            </Link>
                        </div>

                        <div className="flex items-center gap-3">
                            <div className="hidden sm:block">
                                <ThemeSwitch />
                            </div>
                            {props.auth.user && (
                                <span className="hidden text-[14px] font-medium text-ink md:inline">
                                    {props.auth.user.name}
                                </span>
                            )}
                            <Form action="/logout" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="inline-flex items-center gap-1.5 rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                                    >
                                        <IconLogOut className="h-3.5 w-3.5" />
                                        <span>Sign out</span>
                                    </button>
                                )}
                            </Form>
                        </div>
                    </header>

                    <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:px-6 lg:py-8">{children}</main>
                </div>

                {showFlash && activeMessage && (
                    <div
                        role="status"
                        aria-live="polite"
                        className={`retro-panel fixed top-4 left-1/2 z-50 flex w-[calc(100%-2rem)] max-w-sm -translate-x-1/2 items-center justify-between gap-3 rounded-[4px] border-l-4 px-4 py-3 text-[14px] text-ink sm:top-auto sm:right-6 sm:bottom-6 sm:left-auto sm:translate-x-0 ${
                            isErrorFlash ? 'border-l-danger' : 'border-l-success'
                        }`}
                    >
                        <div className="flex min-w-0 items-center gap-2.5">
                            <span
                                className={`h-2 w-2 shrink-0 rounded-full ${isErrorFlash ? 'bg-danger' : 'bg-success'}`}
                                aria-hidden="true"
                            />
                            <span className="truncate font-medium">{activeMessage}</span>
                        </div>
                        <button
                            type="button"
                            onClick={() => setDismissedFlash(activeMessage)}
                            className="shrink-0 text-[13px] font-medium text-ink-muted hover:text-ink"
                        >
                            Dismiss
                        </button>
                    </div>
                )}
            </div>
        </>
    );
}
