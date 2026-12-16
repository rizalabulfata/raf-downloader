import AdminLayout from '@/layouts/AdminLayout';

export default function Dashboard() {
    return (
        <AdminLayout title="Dashboard">
            <h1 className="text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">Dashboard</h1>
            <p className="mt-2 text-[15px] text-ink-muted">
                Media operations overview, quick download queue, and recent activity.
            </p>
        </AdminLayout>
    );
}
