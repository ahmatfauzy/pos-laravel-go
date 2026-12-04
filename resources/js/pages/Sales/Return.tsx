import { Head, Link, useForm, usePage } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';
import type { FormEvent } from 'react';

type Sale = { id: number; number: string; sold_at: string; total: number; status: string };
type SaleItem = {
    id: number;
    product_id: number | null;
    product_name: string;
    sku: string;
    quantity: string;
    unit_price: number;
    line_total: number;
    returned: string;
    remaining: string;
};
type PaymentMethod = { id: number; name: string; kind: 'cash' | 'manual' };
type Props = { sale: Sale; items: SaleItem[]; paymentMethods: PaymentMethod[] };
type ReturnLine = { sale_item_id: number; quantity: string; restock: boolean };
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function SalesReturn() {
    const { sale, items, paymentMethods } = usePage<Props>().props;
    const form = useForm({
        reason: '',
        payment_method_id: paymentMethods[0]?.id ?? 0,
        reference: '',
        items: [] as ReturnLine[],
    });
    const selected = new Map(form.data.items.map((line) => [line.sale_item_id, line]));

    function updateLine(item: SaleItem, changes: Partial<ReturnLine>) {
        const current = selected.get(item.id) ?? { sale_item_id: item.id, quantity: '', restock: false };
        const updated = { ...current, ...changes };
        const lines = form.data.items.filter((line) => line.sale_item_id !== item.id);
        if (updated.quantity !== '') lines.push(updated);
        form.setData('items', lines);
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            items: data.items
                .filter((line) => line.quantity !== '')
                .map((line) => ({ ...line, quantity: line.quantity })),
        }));
        form.post(`/sales/${sale.id}/returns`);
    }

    return (
        <AppLayout title="Retur penjualan">
            <Head title={`Retur ${sale.number}`} />
            <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
                <div>
                    <p className="text-sm text-[var(--pos-secondary)]">Transaksi / {sale.number}</p>
                    <h2 className="mt-1 text-2xl font-semibold tracking-[-0.025em]">Catat retur</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Nilai refund dihitung ulang dari kuantitas transaksi dan pajak yang tersimpan.
                    </p>
                </div>
                <Link
                    href="/sales"
                    className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-2.5 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                >
                    Kembali ke transaksi
                </Link>
            </div>
            <div className="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-4">
                <div>
                    <p className="text-xs font-semibold uppercase tracking-wide text-[var(--pos-muted)]">
                        Nomor transaksi
                    </p>
                    <p className="mt-1 font-mono text-sm font-semibold">{sale.number}</p>
                </div>
                <div>
                    <p className="text-xs font-semibold uppercase tracking-wide text-[var(--pos-muted)]">Waktu</p>
                    <p className="mt-1 text-sm">{new Date(sale.sold_at).toLocaleString('id-ID')}</p>
                </div>
                <div className="text-right">
                    <p className="text-xs font-semibold uppercase tracking-wide text-[var(--pos-muted)]">
                        Total transaksi
                    </p>
                    <p className="mt-1 text-sm font-semibold tabular-nums">{money.format(sale.total)}</p>
                </div>
            </div>
            <form onSubmit={submit} className="space-y-5">
                <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                    <div className="border-b border-[var(--pos-border)] px-5 py-4">
                        <h3 className="font-semibold">Pilih barang dan jumlah retur</h3>
                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                            Kuantitas tidak boleh melebihi sisa barang yang belum diretur.
                        </p>
                    </div>
                    <div className="divide-y divide-[var(--pos-border)]">
                        {items.map((item) => {
                            const line = selected.get(item.id) ?? {
                                sale_item_id: item.id,
                                quantity: '',
                                restock: false,
                            };
                            const noRemaining = Number(item.remaining) <= 0;
                            return (
                                <div
                                    key={item.id}
                                    className="grid gap-4 px-5 py-4 md:grid-cols-[minmax(0,1fr)_9rem_12rem] md:items-center"
                                >
                                    <div className="min-w-0">
                                        <p className="truncate font-semibold">{item.product_name}</p>
                                        <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                            {item.sku} · {item.returned} diretur · {item.remaining} tersisa
                                        </p>
                                        <p className="mt-1 text-sm tabular-nums">
                                            {money.format(item.unit_price)} / unit
                                        </p>
                                    </div>
                                    <label className="text-sm">
                                        Jumlah
                                        <input
                                            aria-label={`Jumlah retur ${item.product_name}`}
                                            className="pos-input mt-1"
                                            type="number"
                                            min="0"
                                            max={item.remaining}
                                            step="0.001"
                                            value={line.quantity}
                                            disabled={noRemaining}
                                            onChange={(event) => updateLine(item, { quantity: event.target.value })}
                                        />
                                    </label>
                                    <label
                                        className={`flex min-h-11 items-center gap-2 text-sm ${noRemaining ? 'text-[var(--pos-muted)]' : ''}`}
                                    >
                                        <input
                                            type="checkbox"
                                            checked={line.restock}
                                            disabled={noRemaining || !item.product_id || line.quantity === ''}
                                            onChange={(event) => updateLine(item, { restock: event.target.checked })}
                                            className="size-4 accent-[var(--pos-primary)]"
                                        />
                                        Barang layak jual, tambah stok
                                    </label>
                                </div>
                            );
                        })}
                        {items.length === 0 && (
                            <p className="px-5 py-10 text-center text-sm text-[var(--pos-secondary)]">
                                Detail item transaksi tidak tersedia.
                            </p>
                        )}
                    </div>
                    {form.errors.items && (
                        <p
                            role="alert"
                            className="border-t border-[var(--pos-border)] bg-red-50 px-5 py-3 text-sm text-red-800"
                        >
                            {form.errors.items}
                        </p>
                    )}
                </section>
                <section className="grid gap-5 rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-5 md:grid-cols-2">
                    <label className="text-sm font-semibold">
                        Alasan retur <span className="text-[var(--pos-primary)]">*</span>
                        <textarea
                            required
                            minLength={5}
                            maxLength={500}
                            value={form.data.reason}
                            onChange={(event) => form.setData('reason', event.target.value)}
                            className="pos-input mt-2 min-h-24 resize-y font-normal"
                            placeholder="Contoh: kemasan rusak saat dibuka"
                        />
                        {form.errors.reason && (
                            <span role="alert" className="mt-1 block font-normal text-red-700">
                                {form.errors.reason}
                            </span>
                        )}
                    </label>
                    <div className="space-y-4">
                        <label className="block text-sm font-semibold">
                            Metode pengembalian dana <span className="text-[var(--pos-primary)]">*</span>
                            <select
                                required
                                value={form.data.payment_method_id}
                                onChange={(event) => form.setData('payment_method_id', Number(event.target.value))}
                                className="pos-input mt-2 font-normal"
                            >
                                {paymentMethods.map((method) => (
                                    <option key={method.id} value={method.id}>
                                        {method.name}
                                        {method.kind === 'manual' ? ' · dicatat manual' : ''}
                                    </option>
                                ))}
                            </select>
                            {form.errors.payment_method_id && (
                                <span role="alert" className="mt-1 block font-normal text-red-700">
                                    {form.errors.payment_method_id}
                                </span>
                            )}
                        </label>
                        <label className="block text-sm font-semibold">
                            Referensi pengembalian{' '}
                            <span className="font-normal text-[var(--pos-muted)]">(opsional)</span>
                            <input
                                maxLength={255}
                                value={form.data.reference}
                                onChange={(event) => form.setData('reference', event.target.value)}
                                className="pos-input mt-2 font-normal"
                                placeholder="Nomor bukti atau referensi bank"
                            />
                        </label>
                        <p className="rounded-lg bg-[var(--pos-page)] p-3 text-xs leading-5 text-[var(--pos-secondary)]">
                            Metode non-tunai dicatat sebagai refund manual. Tidak ada konfirmasi otomatis dari bank atau
                            payment gateway. Refund tunai membutuhkan shift aktif dengan saldo kas yang cukup.
                        </p>
                    </div>
                </section>
                <div className="flex flex-wrap justify-end gap-3">
                    <Link
                        href="/sales"
                        className="rounded-lg px-4 py-2.5 text-sm font-semibold text-[var(--pos-secondary)] hover:bg-[var(--pos-raised)]"
                    >
                        Batal
                    </Link>
                    <button
                        type="submit"
                        disabled={form.processing || form.data.items.length === 0}
                        className="rounded-lg bg-[var(--pos-primary)] px-5 py-2.5 text-sm font-semibold text-[var(--pos-surface)] hover:bg-[var(--pos-primary-hover)] disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        {form.processing ? 'Menyimpan…' : 'Catat retur dan refund'}
                    </button>
                </div>
            </form>
        </AppLayout>
    );
}
