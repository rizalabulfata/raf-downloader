import { Link, useForm } from '@inertiajs/react';

import { IconCheck, IconPlus } from '@/components/Icons';
import { formatDateTime } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { AdminUserRow, Paginated } from '@/types';

interface UsersIndexProps {
    users: Paginated<AdminUserRow>;
    defaultQuota?: number;
}

function UserRowEditor({ user }: { user: AdminUserRow }) {
    const form = useForm({
        is_active: user.is_active,
        daily_quota: user.daily_quota,
        is_admin: user.is_admin,
    });

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        form.patch(`/admin/users/${user.id}`, { preserveScroll: true });
    };

    return (
        <tr className="transition-colors duration-150 hover:bg-surface/60">
            <td className="py-3 pr-4">
                <p className="text-[14px] font-medium text-ink">{user.name}</p>
                <p className="text-[13px] text-ink-muted">{user.email}</p>
                {(form.errors.is_active || form.errors.is_admin) && (
                    <p className="mt-1 text-[13px] text-danger">{form.errors.is_active || form.errors.is_admin}</p>
                )}
            </td>
            <td className="px-3 py-3 text-[13px] text-ink-muted tabular-nums">
                {user.downloads_24h} / {user.daily_quota}
            </td>
            <td className="px-3 py-3 text-[13px] text-ink-muted tabular-nums">{formatDateTime(user.created_at)}</td>
            <td className="py-3 pl-3">
                <form onSubmit={handleSubmit} className="flex flex-wrap items-center justify-end gap-3">
                    <label className="flex items-center gap-1.5 text-[13px] text-ink">
                        <input
                            type="checkbox"
                            checked={form.data.is_active}
                            onChange={(e) => form.setData('is_active', e.target.checked)}
                            className="h-4 w-4 rounded border-border accent-accent"
                        />
                        <span>Active</span>
                    </label>
                    <label className="flex items-center gap-1.5 text-[13px] text-ink">
                        <input
                            type="checkbox"
                            checked={form.data.is_admin}
                            onChange={(e) => form.setData('is_admin', e.target.checked)}
                            className="h-4 w-4 rounded border-border accent-accent"
                        />
                        <span>Admin</span>
                    </label>
                    <label className="flex items-center gap-1.5 text-[13px] text-ink-muted">
                        <span>Quota</span>
                        <input
                            type="number"
                            min={0}
                            max={500}
                            value={form.data.daily_quota}
                            onChange={(e) => form.setData('daily_quota', Number(e.target.value))}
                            className="w-20 rounded-[4px] border border-border bg-surface px-2.5 py-1 text-[14px] text-ink tabular-nums focus:border-accent focus:outline-none"
                        />
                    </label>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="inline-flex items-center gap-1.5 rounded-[4px] border border-border bg-surface px-3 py-1 text-[13px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                    >
                        <IconCheck className="h-3.5 w-3.5" />
                        <span>{form.processing ? 'Saving...' : 'Save'}</span>
                    </button>
                </form>
            </td>
        </tr>
    );
}

function MobileUserCard({ user }: { user: AdminUserRow }) {
    const form = useForm({
        is_active: user.is_active,
        daily_quota: user.daily_quota,
        is_admin: user.is_admin,
    });

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        form.patch(`/admin/users/${user.id}`, { preserveScroll: true });
    };

    return (
        <form onSubmit={handleSubmit} className="space-y-3 py-4">
            <div className="flex items-start justify-between gap-2">
                <div className="min-w-0">
                    <p className="truncate text-[14px] font-medium text-ink">{user.name}</p>
                    <p className="truncate text-[13px] text-ink-muted">{user.email}</p>
                </div>
                <span className="shrink-0 text-[13px] text-ink-muted tabular-nums">
                    {user.downloads_24h} / {user.daily_quota}
                </span>
            </div>
            {(form.errors.is_active || form.errors.is_admin) && (
                <p className="text-[13px] text-danger">{form.errors.is_active || form.errors.is_admin}</p>
            )}
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-4">
                    <label className="flex items-center gap-1.5 text-[14px] text-ink">
                        <input
                            type="checkbox"
                            checked={form.data.is_active}
                            onChange={(e) => form.setData('is_active', e.target.checked)}
                            className="h-4 w-4 rounded border-border accent-accent"
                        />
                        <span>Active</span>
                    </label>
                    <label className="flex items-center gap-1.5 text-[14px] text-ink">
                        <input
                            type="checkbox"
                            checked={form.data.is_admin}
                            onChange={(e) => form.setData('is_admin', e.target.checked)}
                            className="h-4 w-4 rounded border-border accent-accent"
                        />
                        <span>Admin</span>
                    </label>
                </div>
                <div className="flex items-center gap-2">
                    <input
                        type="number"
                        min={0}
                        max={500}
                        aria-label="Daily quota"
                        value={form.data.daily_quota}
                        onChange={(e) => form.setData('daily_quota', Number(e.target.value))}
                        className="w-20 rounded-[4px] border border-border bg-surface px-2.5 py-1.5 text-[15px] text-ink tabular-nums focus:border-accent focus:outline-none"
                    />
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="inline-flex items-center gap-1.5 rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[13px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                    >
                        <IconCheck className="h-3.5 w-3.5" />
                        <span>{form.processing ? 'Saving...' : 'Save'}</span>
                    </button>
                </div>
            </div>
        </form>
    );
}

export default function UsersIndex({ users, defaultQuota = 20 }: UsersIndexProps) {
    const createForm = useForm({
        name: '',
        email: '',
        password: '',
        daily_quota: defaultQuota,
        is_admin: false,
    });

    const handleCreate = (e: React.FormEvent) => {
        e.preventDefault();
        createForm.post('/admin/users', {
            preserveScroll: true,
            onSuccess: () => createForm.reset('name', 'email', 'password'),
        });
    };

    return (
        <AdminLayout title="People">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="font-display text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                        People
                    </h1>
                    <p className="mt-1 text-[15px] text-ink-muted">
                        Manage invited web members, admins, and daily download quotas.
                    </p>
                </div>
                <Link
                    href="/admin/telegram"
                    className="text-[14px] font-medium text-accent transition-colors duration-150 hover:text-accent-hover"
                >
                    Telegram users
                </Link>
            </div>

            <section className="retro-panel mt-6 rounded-[6px] p-5">
                <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">Create account</h2>
                <form onSubmit={handleCreate} className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5">
                    <div className="flex flex-col gap-1">
                        <label htmlFor="new_name" className="text-[13px] font-medium text-ink">
                            Name
                        </label>
                        <input
                            id="new_name"
                            type="text"
                            required
                            value={createForm.data.name}
                            onChange={(e) => createForm.setData('name', e.target.value)}
                            className="rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink focus:border-accent focus:outline-none sm:text-[14px]"
                        />
                        {createForm.errors.name && <p className="text-[13px] text-danger">{createForm.errors.name}</p>}
                    </div>

                    <div className="flex flex-col gap-1">
                        <label htmlFor="new_email" className="text-[13px] font-medium text-ink">
                            Email
                        </label>
                        <input
                            id="new_email"
                            type="email"
                            required
                            value={createForm.data.email}
                            onChange={(e) => createForm.setData('email', e.target.value)}
                            className="rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink focus:border-accent focus:outline-none sm:text-[14px]"
                        />
                        {createForm.errors.email && (
                            <p className="text-[13px] text-danger">{createForm.errors.email}</p>
                        )}
                    </div>

                    <div className="flex flex-col gap-1">
                        <label htmlFor="new_password" className="text-[13px] font-medium text-ink">
                            Password
                        </label>
                        <input
                            id="new_password"
                            type="password"
                            required
                            minLength={8}
                            value={createForm.data.password}
                            onChange={(e) => createForm.setData('password', e.target.value)}
                            className="rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink focus:border-accent focus:outline-none sm:text-[14px]"
                        />
                        {createForm.errors.password && (
                            <p className="text-[13px] text-danger">{createForm.errors.password}</p>
                        )}
                    </div>

                    <div className="flex flex-col gap-1">
                        <label htmlFor="new_quota" className="text-[13px] font-medium text-ink">
                            Daily quota
                        </label>
                        <input
                            id="new_quota"
                            type="number"
                            min={0}
                            max={500}
                            value={createForm.data.daily_quota}
                            onChange={(e) => createForm.setData('daily_quota', Number(e.target.value))}
                            className="rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink tabular-nums focus:border-accent focus:outline-none sm:text-[14px]"
                        />
                    </div>

                    <div className="flex items-end justify-between gap-3">
                        <label className="flex items-center gap-2 pb-2 text-[14px] text-ink">
                            <input
                                type="checkbox"
                                checked={createForm.data.is_admin}
                                onChange={(e) => createForm.setData('is_admin', e.target.checked)}
                                className="h-4 w-4 rounded border-border accent-accent"
                            />
                            <span>Admin</span>
                        </label>
                        <button
                            type="submit"
                            disabled={createForm.processing}
                            className="retro-btn inline-flex items-center gap-1.5 rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover disabled:opacity-60"
                        >
                            <IconPlus className="h-4 w-4" />
                            <span>{createForm.processing ? 'Creating...' : 'Create'}</span>
                        </button>
                    </div>
                </form>
            </section>

            <section className="mt-8 hidden overflow-x-auto md:block">
                <table className="w-full border-collapse text-left">
                    <thead>
                        <tr className="border-b border-border text-[13px] font-medium text-ink-muted">
                            <th className="py-2.5 pr-4">Account</th>
                            <th className="px-3 py-2.5">Used (24h)</th>
                            <th className="px-3 py-2.5">Created</th>
                            <th className="py-2.5 pl-3 text-right">Access and quota</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-border text-[14px]">
                        {users.data.map((user) => (
                            <UserRowEditor key={user.id} user={user} />
                        ))}
                    </tbody>
                </table>
            </section>

            <section className="mt-8 divide-y divide-border border-y border-border md:hidden">
                {users.data.map((user) => (
                    <MobileUserCard key={user.id} user={user} />
                ))}
            </section>

            {users.last_page > 1 && (
                <div className="mt-4 flex items-center justify-between border-t border-border pt-4 text-[14px] text-ink-muted">
                    <span className="tabular-nums">
                        Page {users.current_page} of {users.last_page} ({users.total} total)
                    </span>
                    <div className="flex items-center gap-2">
                        {users.prev_page_url && (
                            <Link
                                href={users.prev_page_url}
                                className="rounded-xl border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink hover:bg-surface-subtle"
                            >
                                Previous
                            </Link>
                        )}
                        {users.next_page_url && (
                            <Link
                                href={users.next_page_url}
                                className="rounded-xl border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink hover:bg-surface-subtle"
                            >
                                Next
                            </Link>
                        )}
                    </div>
                </div>
            )}
        </AdminLayout>
    );
}
