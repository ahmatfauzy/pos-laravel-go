import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import type { ReactNode } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';
import RupiahInput from '../../components/RupiahInput';

type Expense = {
    id: number;
    category: string;
    description: string;
    amount: number;
    payment_kind: 'cash' | 'manual';
    status: 'pending' | 'approved' | 'rejected';
    decision_note: string | null;
    created_at: string;
};
type Props = { expenses: Expense[]; canCreate: boolean; canApprove: boolean; errors: Record<string, string[]> };
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function ExpensesIndex() {
    const { expenses, canCreate, canApprove, errors } = usePage<Props>().props;
    const [sheet, setSheet] = useState<'create' | 'approve' | 'reject' | null>(null);
    const [selected, setSelected] = useState<Expense | null>(null);
    const create = useForm({ category: '', description: '', amount: 0, payment_kind: 'cash' });
    const decision = useForm({ note: '' });

    function submitCreate(event: FormEvent) {
        event.preventDefault();
        create.post('/expenses', {
            onSuccess: () => {
                create.reset();
                setSheet(null);
            },
        });
    }

    function submitDecision(event: FormEvent) {
        event.preventDefault();
        if (!selected || !sheet || sheet === 'create') return;
        decision.post(`/expenses/${selected.id}/${sheet}`, { onSuccess: () => setSheet(null) });
    }

    return (
        <AppLayout title="Pengeluaran operasional">
            <Head title="Pengeluaran operasional" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="font-display text-2xl font-semibold tracking-[-0.025em]">Pengeluaran operasional</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Catat biaya outlet. Pengeluaran tunai mengurangi kas shift setelah disetujui.
                    </p>
                </div>
                {canCreate && (
                    <button type="button" onClick={() => setSheet('create')} className="pos-button">
                        Tambah pengeluaran
                    </button>
                )}
            </div>

            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="grid gap-3 p-3 sm:hidden">
                    {expenses.map((expense) => (
                        <article key={expense.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex items-start justify-between gap-3">
                                <div className="min-w-0">
                                    <h3 className="font-semibold">{expense.category}</h3>
                                    <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                        {new Date(expense.created_at).toLocaleString('id-ID', {
                                            dateStyle: 'medium',
                                            timeStyle: 'short',
                                        })}
                                    </p>
                                </div>
                                <Status status={expense.status} />
                            </div>
                            <p className="mt-3 text-sm text-[var(--pos-secondary)]">{expense.description}</p>
                            <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Pembayaran</dt>
                                    <dd className="mt-0.5">
                                        {expense.payment_kind === 'cash' ? 'Tunai' : 'Non-tunai'}
                                    </dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Nominal</dt>
                                    <dd className="mt-0.5 font-semibold tabular-nums">
                                        {money.format(expense.amount)}
                                    </dd>
                                </div>
                            </dl>
                            {expense.decision_note && (
                                <p className="mt-3 border-t border-[var(--pos-border)] pt-3 text-xs text-[var(--pos-muted)]">
                                    Catatan: {expense.decision_note}
                                </p>
                            )}
                            {canApprove && expense.status === 'pending' && (
                                <div className="mt-3 flex gap-2 border-t border-[var(--pos-border)] pt-3">
                                    <button
                                        type="button"
                                        className="min-h-11 flex-1 rounded-lg border border-[var(--pos-border)] px-3 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                                        onClick={() => {
                                            setSelected(expense);
                                            decision.reset();
                                            setSheet('reject');
                                        }}
                                    >
                                        Tolak
                                    </button>
                                    <button
                                        type="button"
                                        className="min-h-11 flex-1 rounded-lg bg-[var(--pos-primary)] px-3 text-sm font-semibold text-[var(--pos-surface)] hover:bg-[var(--pos-primary-hover)]"
                                        onClick={() => {
                                            setSelected(expense);
                                            decision.reset();
                                            setSheet('approve');
                                        }}
                                    >
                                        Setujui
                                    </button>
                                </div>
                            )}
                        </article>
                    ))}
                    {expenses.length === 0 && (
                        <div className="rounded-lg border border-[var(--pos-border)] px-4 py-10 text-center">
                            <h3 className="font-display text-lg font-semibold">Belum ada pengeluaran</h3>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Pengajuan biaya outlet akan muncul di sini.
                            </p>
                        </div>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[760px] text-left text-sm">
                        <thead className="border-b border-[var(--pos-border)] bg-[var(--pos-raised)]/60 text-xs text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 font-semibold">Pengeluaran</th>
                                <th className="px-5 py-3 font-semibold">Tanggal</th>
                                <th className="px-5 py-3 font-semibold">Pembayaran</th>
                                <th className="px-5 py-3 text-right font-semibold">Nominal</th>
                                <th className="px-5 py-3 font-semibold">Status</th>
                                {canApprove && <th className="px-5 py-3 text-right font-semibold">Tindakan</th>}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {expenses.map((expense) => (
                                <tr key={expense.id} className="align-top">
                                    <td className="px-5 py-4">
                                        <p className="font-semibold">{expense.category}</p>
                                        <p className="mt-1 max-w-[36ch] text-[var(--pos-secondary)]">
                                            {expense.description}
                                        </p>
                                        {expense.decision_note && (
                                            <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                                Catatan: {expense.decision_note}
                                            </p>
                                        )}
                                    </td>
                                    <td className="whitespace-nowrap px-5 py-4 text-[var(--pos-secondary)]">
                                        {new Date(expense.created_at).toLocaleString('id-ID', {
                                            dateStyle: 'medium',
                                            timeStyle: 'short',
                                        })}
                                    </td>
                                    <td className="px-5 py-4">
                                        {expense.payment_kind === 'cash' ? 'Tunai' : 'Non-tunai'}
                                    </td>
                                    <td className="whitespace-nowrap px-5 py-4 text-right font-semibold tabular-nums">
                                        {money.format(expense.amount)}
                                    </td>
                                    <td className="px-5 py-4">
                                        <Status status={expense.status} />
                                    </td>
                                    {canApprove && (
                                        <td className="px-5 py-4 text-right">
                                            {expense.status === 'pending' ? (
                                                <div className="flex justify-end gap-2">
                                                    <button
                                                        type="button"
                                                        className="rounded-lg border border-[var(--pos-border)] px-3 py-1.5 text-xs font-semibold hover:bg-[var(--pos-raised)]"
                                                        onClick={() => {
                                                            setSelected(expense);
                                                            decision.reset();
                                                            setSheet('reject');
                                                        }}
                                                    >
                                                        Tolak
                                                    </button>
                                                    <button
                                                        type="button"
                                                        className="rounded-lg bg-[var(--pos-primary)] px-3 py-1.5 text-xs font-semibold text-[var(--pos-surface)] hover:bg-[var(--pos-primary-hover)]"
                                                        onClick={() => {
                                                            setSelected(expense);
                                                            decision.reset();
                                                            setSheet('approve');
                                                        }}
                                                    >
                                                        Setujui
                                                    </button>
                                                </div>
                                            ) : (
                                                <span className="text-[var(--pos-muted)]">—</span>
                                            )}
                                        </td>
                                    )}
                                </tr>
                            ))}
                            {expenses.length === 0 && (
                                <tr>
                                    <td colSpan={canApprove ? 6 : 5} className="px-5 py-14 text-center">
                                        <h3 className="font-display text-lg font-semibold">Belum ada pengeluaran</h3>
                                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                            Pengajuan biaya outlet akan muncul di sini.
                                        </p>
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>

            <SideSheet
                open={sheet === 'create'}
                onClose={() => setSheet(null)}
                title="Tambah pengeluaran"
                description="Pengajuan masuk sebagai menunggu persetujuan manager."
            >
                <form onSubmit={submitCreate} className="space-y-4">
                    <Field label="Kategori" error={errors.category?.[0]}>
                        <input
                            className="pos-input"
                            value={create.data.category}
                            onChange={(event) => create.setData('category', event.target.value)}
                            maxLength={100}
                            required
                            placeholder="Contoh: Perlengkapan toko"
                        />
                    </Field>
                    <Field label="Keterangan" error={errors.description?.[0]}>
                        <textarea
                            className="pos-input min-h-24 resize-y"
                            value={create.data.description}
                            onChange={(event) => create.setData('description', event.target.value)}
                            maxLength={1000}
                            required
                        />
                    </Field>
                    <Field label="Nominal (Rp)" error={errors.amount?.[0]}>
                        <RupiahInput
                            className="pos-input text-right tabular-nums"
                            value={create.data.amount}
                            emptyWhenZero
                            onValueChange={(amount) => create.setData('amount', amount)}
                            required
                        />
                    </Field>
                    <Field label="Metode pembayaran" error={errors.payment_kind?.[0]}>
                        <select
                            className="pos-input"
                            value={create.data.payment_kind}
                            onChange={(event) => create.setData('payment_kind', event.target.value)}
                        >
                            <option value="cash">Tunai dari kas shift</option>
                            <option value="manual">Non-tunai, dicatat manual</option>
                        </select>
                    </Field>
                    <p className="text-xs leading-5 text-[var(--pos-secondary)]">
                        Metode non-tunai hanya mencatat pengeluaran yang sudah dibayar di luar laci kas; tidak memproses
                        pembayaran.
                    </p>
                    <button disabled={create.processing} className="pos-button w-full disabled:opacity-60">
                        {create.processing ? 'Menyimpan…' : 'Ajukan pengeluaran'}
                    </button>
                </form>
            </SideSheet>

            <SideSheet
                open={sheet === 'approve' || sheet === 'reject'}
                onClose={() => setSheet(null)}
                title={sheet === 'approve' ? 'Setujui pengeluaran' : 'Tolak pengeluaran'}
                description={selected ? `${selected.category} · ${money.format(selected.amount)}` : undefined}
            >
                <form onSubmit={submitDecision} className="space-y-4">
                    <Field
                        label={sheet === 'approve' ? 'Catatan persetujuan' : 'Alasan penolakan'}
                        error={errors.note?.[0]}
                    >
                        <textarea
                            className="pos-input min-h-24 resize-y"
                            value={decision.data.note}
                            onChange={(event) => decision.setData('note', event.target.value)}
                            maxLength={500}
                            required
                        />
                    </Field>
                    {sheet === 'approve' && selected?.payment_kind === 'cash' && (
                        <p className="text-sm leading-6 text-[var(--pos-secondary)]">
                            Kas shift terkait akan dikurangi sebesar {money.format(selected.amount)} setelah
                            persetujuan.
                        </p>
                    )}
                    <button disabled={decision.processing} className="pos-button w-full disabled:opacity-60">
                        {decision.processing
                            ? 'Memproses…'
                            : sheet === 'approve'
                              ? 'Setujui pengeluaran'
                              : 'Tolak pengeluaran'}
                    </button>
                </form>
            </SideSheet>
        </AppLayout>
    );
}

function Status({ status }: { status: Expense['status'] }) {
    const labels = { pending: 'Menunggu', approved: 'Disetujui', rejected: 'Ditolak' };
    const styles = {
        pending: 'border-amber-700/30 bg-amber-100 text-amber-900',
        approved: 'border-stone-400 bg-stone-200 text-stone-800',
        rejected: 'border-red-800/20 bg-red-100 text-red-900',
    };
    return (
        <span className={`inline-flex rounded-md border px-2 py-1 text-xs font-semibold ${styles[status]}`}>
            {labels[status]}
        </span>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="block space-y-1.5 text-sm font-semibold">
            {label}
            {children}
            {error && <span className="block text-xs font-normal text-red-800">{error}</span>}
        </label>
    );
}
