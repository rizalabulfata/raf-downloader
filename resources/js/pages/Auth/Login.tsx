import { Form, Head } from '@inertiajs/react';

export default function Login() {
    return (
        <>
            <Head title="Sign in - si-downloader" />
            <div className="flex min-h-screen items-center justify-center bg-canvas px-4 py-12 text-ink">
                <div className="w-full max-w-sm">
                    <div className="mb-6">
                        <p className="text-[16px] font-bold tracking-[-0.02em] text-ink">si-downloader</p>
                        <h1 className="mt-3 text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                            Sign in
                        </h1>
                        <p className="mt-1.5 text-[15px] text-ink-muted">Private media operations console.</p>
                    </div>

                    <div className="rounded-lg border border-border bg-surface p-6">
                        <Form action="/login" method="post" className="flex flex-col gap-4">
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-col gap-1.5">
                                        <label htmlFor="email" className="text-[14px] font-medium text-ink">
                                            Email
                                        </label>
                                        <input
                                            id="email"
                                            name="email"
                                            type="email"
                                            required
                                            autoFocus
                                            autoComplete="email"
                                            className="w-full rounded-md border border-border bg-surface px-3 py-2 text-[15px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none"
                                        />
                                        {errors.email && (
                                            <p className="text-[13px] text-status-failed">{errors.email}</p>
                                        )}
                                    </div>

                                    <div className="flex flex-col gap-1.5">
                                        <label htmlFor="password" className="text-[14px] font-medium text-ink">
                                            Password
                                        </label>
                                        <input
                                            id="password"
                                            name="password"
                                            type="password"
                                            required
                                            autoComplete="current-password"
                                            className="w-full rounded-md border border-border bg-surface px-3 py-2 text-[15px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none"
                                        />
                                        {errors.password && (
                                            <p className="text-[13px] text-status-failed">{errors.password}</p>
                                        )}
                                    </div>

                                    <label className="flex items-center gap-2 text-[14px] text-ink-muted">
                                        <input
                                            type="checkbox"
                                            name="remember"
                                            value="1"
                                            className="h-4 w-4 rounded border-border accent-accent"
                                        />
                                        <span>Keep me signed in</span>
                                    </label>

                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="mt-1 w-full rounded-md bg-accent px-4 py-2 text-[14px] font-medium text-white transition-colors duration-150 hover:bg-accent-hover disabled:opacity-60"
                                    >
                                        {processing ? 'Signing in...' : 'Sign in'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            </div>
        </>
    );
}
