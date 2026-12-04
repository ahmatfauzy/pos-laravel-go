import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';
import RupiahInput from '../../components/RupiahInput';
import { useState } from 'react';

type Shift = {
    id: number;
    cash_register_id: number;
    opening_cash: number;
    expected_cash: number;
    actual_cash: number | null;
    cash_discrepancy: number | null;
    status: string;
    opened_at: string;
    created_at: string;
    closed_at: string | null;
};
type CashRegister = { id: number; name: string; is_active: boolean };
type Props = {
    shifts: Shift[];
    current: Shift | null;
    registers: CashRegister[];
    registerNames: Record<number, string>;
    errors: Record<string, string[]>;
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function ShiftsIndex() {
    const { shifts, current, registers, registerNames, errors } = usePage<Props>().props;
    const [sheet, setSheet] = useState<'open' | 'movement' | 'close' | null>(null);
    const opening = useForm({ cash_register_id: registers[0]?.id ?? 0, opening_cash: 0, note: '' });
    const closing = useForm({ actual_cash: current?.expected_cash ?? 0, note: '' });
    const movement = useForm({ kind: 'in', amount: 0, reason: '' });

    function submit(event: FormEvent, action: 'open' | 'close' | 'movement') {
        event.preventDefault();
        if (action === 'open') opening.post('/shifts', { onSuccess: () => setSheet(null) });
        if (action === 'close') closing.post('/shifts/close', { onSuccess: () => setSheet(null) });
        if (action === 'movement')
            movement.post('/shifts/movements', {
                onSuccess: () => {
                    movement.reset('amount', 'reason');
                    setSheet(null);
                },
            });
    }

    return (
        <AppLayout title="Shift kasir">
            <Head title="Shift kasir" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Shift kasir</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Catat saldo awal, pergerakan kas, dan rekonsiliasi penutupan.
                    </p>
                </div>
                {!current && (
                    <button type="button" onClick={() => setSheet('open')} className="pos-button">
                        Buka shift
                    </button>
                )}
            </div>
            {current ? (
                <div className="grid gap-5 xl:grid-cols-[1fr_0.8fr]">
                    <section className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-5 sm:p-6">
                        <div className="flex flex-wrap items-center justify-between gap-3">
                            <div>
                                <h3 className="text-base font-semibold">Shift sedang berjalan</h3>
                                <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                    Register: {registerNames[current.cash_register_id] ?? 'Kasir 1'}
                                </p>
                            </div>
                            <div className="flex gap-2">
                                <button
                                    type="button"
                                    onClick={() => setSheet('movement')}
                                    className="rounded-lg border border-[var(--pos-border)] px-4 py-2 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                                >
                                    Catat pergerakan kas
                                </button>
                                <button
                                    type="button"
                                    onClick={() => {
                                        closing.setData('actual_cash', current.expected_cash);
                                        setSheet('close');
                                    }}
                                    className="pos-button"
                                >
                                    Tutup shift
                                </button>
                            </div>
                        </div>
                        <div className="mt-5 grid grid-cols-2 gap-y-5 border-y border-[var(--pos-border)] py-5 sm:grid-cols-3">
                            <Metric label="Saldo awal" value={money.format(current.opening_cash)} />
                            <Metric label="Kas yang diharapkan" value={money.format(current.expected_cash)} />
                            <Metric label="Mulai" value={formatShiftDate(current.opened_at, current.created_at)} />
                        </div>
                    </section>
                    <section className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-5 sm:p-6">
                        <h3 className="text-base font-semibold">Rekonsiliasi</h3>
                        <dl className="mt-4 divide-y divide-[var(--pos-border)] text-sm">
                            <Row label="Saldo awal" value={money.format(current.opening_cash)} />
                            <Row label="Perkiraan kas akhir" value={money.format(current.expected_cash)} />
                            <Row label="Kas fisik" value="Dihitung saat tutup shift" />
                        </dl>
                    </section>
                </div>
            ) : (
                <section className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-5 sm:p-6">
                    <h3 className="text-base font-semibold">Belum ada shift aktif</h3>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Buka shift sebelum memulai transaksi penjualan.
                    </p>
                </section>
            )}
            <SideSheet
                open={sheet === 'open'}
                onClose={() => setSheet(null)}
                title="Buka shift"
                description="Masukkan saldo awal di laci kas sebelum transaksi pertama."
            >
                <form onSubmit={(event) => submit(event, 'open')} className="space-y-4">
                    {registers.length > 0 && (
                        <Field label="Register kasir" error={errors.cash_register_id?.[0]}>
                            <select
                                className="pos-input"
                                value={opening.data.cash_register_id}
                                onChange={(event) => opening.setData('cash_register_id', Number(event.target.value))}
                                required
                            >
                                {registers.map((register) => (
                                    <option key={register.id} value={register.id}>
                                        {register.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                    )}
                    <Field label="Saldo awal (Rp)" error={errors.opening_cash?.[0]}>
                        <RupiahInput
                            className="pos-input"
                            value={opening.data.opening_cash}
                            onValueChange={(amount) => opening.setData('opening_cash', amount)}
                            required
                        />
                    </Field>
                    <Field label="Catatan">
                        <input
                            className="pos-input"
                            value={opening.data.note}
                            onChange={(event) => opening.setData('note', event.target.value)}
                            maxLength={500}
                        />
                    </Field>
                    <button disabled={opening.processing} className="pos-button w-full disabled:opacity-60">
                        {opening.processing ? 'Membuka…' : 'Buka shift'}
                    </button>
                </form>
            </SideSheet>
            <SideSheet
                open={sheet === 'movement'}
                onClose={() => setSheet(null)}
                title="Catat pergerakan kas"
                description="Catat kas masuk atau kas keluar beserta alasan."
            >
                <form onSubmit={(event) => submit(event, 'movement')} className="space-y-4">
                    <Field label="Jenis pergerakan">
                        <select
                            className="pos-input"
                            value={movement.data.kind}
                            onChange={(event) => movement.setData('kind', event.target.value)}
                        >
                            <option value="in">Kas masuk</option>
                            <option value="out">Kas keluar</option>
                        </select>
                    </Field>
                    <Field label="Nominal (Rp)" error={errors.amount?.[0]}>
                        <RupiahInput
                            className="pos-input"
                            value={movement.data.amount}
                            onValueChange={(amount) => movement.setData('amount', amount)}
                            required
                        />
                    </Field>
                    <Field label="Alasan" error={errors.reason?.[0]}>
                        <input
                            className="pos-input"
                            value={movement.data.reason}
                            onChange={(event) => movement.setData('reason', event.target.value)}
                            required
                            maxLength={500}
                        />
                    </Field>
                    <button disabled={movement.processing} className="pos-button w-full">
                        {movement.processing ? 'Menyimpan…' : 'Simpan pergerakan'}
                    </button>
                </form>
            </SideSheet>
            <SideSheet
                open={sheet === 'close'}
                onClose={() => setSheet(null)}
                title="Tutup shift"
                description="Hitung uang fisik di laci kas sebelum menutup shift."
            >
                <form onSubmit={(event) => submit(event, 'close')} className="space-y-4">
                    <Field label="Kas aktual (Rp)" error={errors.actual_cash?.[0]}>
                        <RupiahInput
                            className="pos-input"
                            value={closing.data.actual_cash}
                            onValueChange={(amount) => closing.setData('actual_cash', amount)}
                            required
                        />
                    </Field>
                    <Field label="Catatan selisih">
                        <input
                            className="pos-input"
                            value={closing.data.note}
                            onChange={(event) => closing.setData('note', event.target.value)}
                            maxLength={500}
                        />
                    </Field>
                    <button disabled={closing.processing} className="pos-button w-full">
                        {closing.processing ? 'Menutup…' : 'Tutup shift'}
                    </button>
                </form>
            </SideSheet>
            <section className="mt-6 overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="border-b border-[var(--pos-border)] px-2 py-4 sm:px-5">
                    <h3 className="font-semibold">Riwayat shift</h3>
                </div>
                {shifts.length ? (
                    <>
                        <div className="grid gap-3 p-3 sm:hidden">
                            {shifts.map((shift) => (
                                <article key={shift.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                                    <div className="flex items-start justify-between gap-3">
                                        <div>
                                            <h4 className="font-semibold">
                                                {registerNames[shift.cash_register_id] ?? 'Kasir'}
                                            </h4>
                                            <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                                {formatShiftDate(shift.opened_at, shift.created_at)}
                                            </p>
                                        </div>
                                        <span className="text-xs font-semibold text-[var(--pos-secondary)]">
                                            {shift.status === 'open' ? 'Aktif' : 'Ditutup'}
                                        </span>
                                    </div>
                                    <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                        <div>
                                            <dt className="text-xs text-[var(--pos-muted)]">Saldo awal</dt>
                                            <dd className="mt-0.5 tabular-nums">{money.format(shift.opening_cash)}</dd>
                                        </div>
                                        <div className="text-right">
                                            <dt className="text-xs text-[var(--pos-muted)]">Perkiraan akhir</dt>
                                            <dd className="mt-0.5 font-semibold tabular-nums">
                                                {money.format(shift.expected_cash)}
                                            </dd>
                                        </div>
                                        <div className="col-span-2 border-t border-[var(--pos-border)] pt-3">
                                            <dt className="text-xs text-[var(--pos-muted)]">Selisih</dt>
                                            <dd className="mt-0.5 tabular-nums">
                                                {shift.cash_discrepancy == null
                                                    ? '—'
                                                    : money.format(shift.cash_discrepancy)}
                                            </dd>
                                        </div>
                                    </dl>
                                </article>
                            ))}
                        </div>
                        <div className="hidden overflow-x-auto sm:block">
                            <table className="w-full min-w-[660px] text-left text-sm">
                                <thead className="bg-[var(--pos-raised)] text-xs uppercase text-[var(--pos-secondary)]">
                                    <tr>
                                        <th className="px-5 py-3">Mulai</th>
                                        <th className="px-4 py-3">Register</th>
                                        <th className="px-4 py-3 text-right">Saldo awal</th>
                                        <th className="px-4 py-3 text-right">Perkiraan akhir</th>
                                        <th className="px-4 py-3">Status</th>
                                        <th className="px-5 py-3 text-right">Selisih</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-[var(--pos-border)]">
                                    {shifts.map((shift) => (
                                        <tr key={shift.id}>
                                            <td className="px-5 py-3">
                                                {formatShiftDate(shift.opened_at, shift.created_at)}
                                            </td>
                                            <td className="px-4 py-3">
                                                {registerNames[shift.cash_register_id] ?? 'Kasir'}
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {money.format(shift.opening_cash)}
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {money.format(shift.expected_cash)}
                                            </td>
                                            <td className="px-4 py-3">
                                                {shift.status === 'open' ? 'Aktif' : 'Ditutup'}
                                            </td>
                                            <td className="px-5 py-3 text-right tabular-nums">
                                                {shift.cash_discrepancy == null
                                                    ? '—'
                                                    : money.format(shift.cash_discrepancy)}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </>
                ) : (
                    <p className="px-5 py-10 text-sm text-[var(--pos-secondary)]">
                        Belum ada riwayat shift pada outlet ini.
                    </p>
                )}
            </section>
        </AppLayout>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: React.ReactNode }) {
    return (
        <label className="block text-sm font-semibold">
            {label}
            <div className="mt-1.5 font-normal">{children}</div>
            {error && (
                <span role="alert" className="mt-1 block text-xs font-normal text-red-700">
                    {error}
                </span>
            )}
        </label>
    );
}
function Metric({ label, value }: { label: string; value: string }) {
    return (
        <div>
            <dt className="text-xs text-[var(--pos-muted)]">{label}</dt>
            <dd className="mt-1 font-semibold tabular-nums">{value}</dd>
        </div>
    );
}
function Row({ label, value }: { label: string; value: string }) {
    return (
        <div className="flex justify-between gap-3 py-3">
            <dt className="text-[var(--pos-secondary)]">{label}</dt>
            <dd className="text-right font-medium tabular-nums">{value}</dd>
        </div>
    );
}

function formatShiftDate(openedAt: string, createdAt: string) {
    let date = new Date(openedAt);
    if (!Number.isFinite(date.getTime()) || date.getUTCFullYear() <= 1) date = new Date(createdAt);
    if (!Number.isFinite(date.getTime()) || date.getUTCFullYear() <= 1) return '—';

    return new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'medium',
        timeZone: 'Asia/Jakarta',
    }).format(date);
}
