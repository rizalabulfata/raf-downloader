import { Form, Link, usePage } from '@inertiajs/react';

import ThemeSwitch from '@/components/ThemeSwitch';
import type { SharedPageProps } from '@/types';

export default function MemberHeader() {
    const { props, url } = usePage<SharedPageProps>();
    const user = props.auth.user;
    const path = url.split('?')[0];

    return (
        <header className="border-b-2 border-border bg-surface">
            <div className="mx-auto flex h-14 max-w-5xl items-center justify-between gap-2 px-3 sm:gap-3 sm:px-6">
                <div className="flex min-w-0 items-center gap-3 sm:gap-6">
                    <Link
                        href="/"
                        prefetch
                        className="inline-flex shrink-0 items-center gap-2 font-display text-[17px] font-bold tracking-[-0.025em] text-ink sm:text-[19px]"
                    >
                        <span className="h-2 w-2 rounded-full bg-accent" aria-hidden="true" />
                        <span>si-downloader</span>
                    </Link>

                    {user && (
                        <nav aria-label="Primary" className="flex items-center gap-4 text-[14px]">
                            <Link
                                href="/downloads"
                                prefetch
                                className={`transition-colors duration-150 ${
                                    path === '/downloads' ? 'font-medium text-ink' : 'text-ink-muted hover:text-ink'
                                }`}
                            >
                                History
                            </Link>
                            {user.is_admin && (
                                <Link
                                    href="/admin"
                                    prefetch
                                    className="text-ink-muted transition-colors duration-150 hover:text-ink"
                                >
                                    Admin
                                </Link>
                            )}
                        </nav>
                    )}
                </div>

                <div className="flex shrink-0 items-center gap-2 sm:gap-3">
                    <div className="hidden sm:block">
                        <ThemeSwitch />
                    </div>

                    {user && (
                        <>
                            <span className="hidden text-[14px] font-medium text-ink sm:inline">{user.name}</span>
                            <Form action="/logout" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[13px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                                    >
                                        Sign out
                                    </button>
                                )}
                            </Form>
                        </>
                    )}
                </div>
            </div>
        </header>
    );
}
