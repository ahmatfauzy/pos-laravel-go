import { Head, Link, router } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

type Customer = { id: number; name: string; membership_number: string | null; loyalty_points: number };
type Transaction = {
    id: number;
    kind: 'earned' | 'redeemed' | 'earned_reversed' | 'redeemed_restored';
    points_change: number;
    balance_after: number;
    amount: number;
    note: string | null;
    created_at: string;
};
type Page<T> = { data: T[]; links: { url: string | null; label: string; active: boolean }[]; total: number };

const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const labels: Record<Transaction['kind'], string> = {
    earned: 'Poin diperoleh',
    redeemed: 'Poin ditukar',
    earned_reversed: 'Poin dibatalkan',
    redeemed_restored: 'Poin dipulihkan',
};

export default function CustomerLoyalty({
    customer,
    transactions,
}: {
    customer: Customer;
    transactions: Page<Transaction>;
}) {
    return (
        <AppLayout title={`Riwayat poin · ${customer.name}`}>
            <Head title={`Riwayat poin · ${customer.name}`} />
            <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
                <div>
                    <Link href="/customers" className="text-sm font-semibold text-[var(--pos-primary)] hover:underline">
                        ← Pelanggan
                    </Link>
                    <h2 className="mt-2 font-display text-2xl font-semibold tracking-[-0.025em]">Riwayat poin</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        {customer.name}
                        {customer.membership_number ? ` · ${customer.membership_number}` : ''}
                    </p>
                </div>
                <p className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-3 text-sm">
                    Saldo saat ini{' '}
                    <strong className="ml-2 tabular-nums">
                        {customer.loyalty_points.toLocaleString('id-ID')} poin
                    </strong>
                </p>
            </div>
            <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[720px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Waktu</th>
                                <th className="px-4 py-3">Aktivitas</th>
                                <th className="px-4 py-3 text-right">Perubahan</th>
                                <th className="px-4 py-3 text-right">Saldo setelah</th>
                                <th className="px-5 py-3 text-right">Nilai terkait</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {transactions.data.map((entry) => (
                                <tr key={entry.id}>
                                    <td className="px-5 py-4 text-[var(--pos-secondary)]">
                                        {new Intl.DateTimeFormat('id-ID', {
                                            dateStyle: 'medium',
                                            timeStyle: 'short',
                                        }).format(new Date(entry.created_at))}
                                    </td>
                                    <td className="px-4 py-4">
                                        <p className="font-semibold">{labels[entry.kind]}</p>
                                        {entry.note && (
                                            <p className="mt-0.5 text-xs text-[var(--pos-muted)]">{entry.note}</p>
                                        )}
                                    </td>
                                    <td
                                        className={`px-4 py-4 text-right font-semibold tabular-nums ${entry.points_change < 0 ? 'text-red-800' : 'text-emerald-800'}`}
                                    >
                                        {entry.points_change > 0 ? '+' : ''}
                                        {entry.points_change.toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-4 py-4 text-right tabular-nums">
                                        {entry.balance_after.toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-5 py-4 text-right tabular-nums">
                                        {entry.amount ? money.format(entry.amount) : '—'}
                                    </td>
                                </tr>
                            ))}
                            {transactions.data.length === 0 && (
                                <tr>
                                    <td colSpan={5} className="px-5 py-14 text-center text-[var(--pos-secondary)]">
                                        Belum ada pergerakan poin.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {transactions.links.length > 3 && (
                    <nav
                        aria-label="Halaman riwayat poin"
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] px-4 py-3"
                    >
                        {transactions.links.map((link, index) => (
                            <button
                                key={index}
                                disabled={!link.url || link.active}
                                onClick={() => link.url && router.get(link.url)}
                                className={`min-h-9 min-w-9 rounded-md px-3 text-sm ${link.active ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'hover:bg-[var(--pos-raised)]'} disabled:opacity-50`}
                                dangerouslySetInnerHTML={{ __html: link.label }}
                            />
                        ))}
                    </nav>
                )}
            </section>
        </AppLayout>
    );
}
