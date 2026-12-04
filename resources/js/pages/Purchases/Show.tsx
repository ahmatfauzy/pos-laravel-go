import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';
import RupiahInput from '../../components/RupiahInput';
import { paymentLabel, receiveLabel } from './Index';

type Order = {
    id: number;
    number: string;
    receiving_status: string;
    payment_status: string;
    subtotal: number;
    total: number;
    paid_total: number;
    returned_total: number;
    note: string | null;
    created_at: string;
};
type Item = {
    id: number;
    product_id: number;
    product_name: string;
    tracks_expiry: boolean;
    quantity_ordered: string;
    quantity_received: string;
    quantity_returned: string;
    unit_cost: number;
    line_total: number;
};
type Receipt = { id: number; number: string; received_at: string; note: string | null };
type Payment = { id: number; amount: number; reference: string | null; paid_at: string; note: string | null };
type PurchaseReturn = { id: number; number: string; reason: string; amount: number; returned_at: string };
type Props = {
    order: Order;
    items: Item[];
    receipts: Receipt[];
    payments: Payment[];
    returns: PurchaseReturn[];
    netDue: number;
    supplierCredit: number;
    canManage: boolean;
    canReceive: boolean;
    errors: Record<string, string[]>;
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function PurchaseShow() {
    const { order, items, receipts, payments, returns, netDue, supplierCredit, canManage, canReceive, errors } =
        usePage<Props>().props;
    const [sheet, setSheet] = useState<'receive' | 'pay' | 'return' | null>(null);
    const receiptForm = useForm({
        items: items
            .filter((item) => Number(item.quantity_ordered) > Number(item.quantity_received))
            .map((item) => ({
                purchase_order_item_id: item.id,
                quantity_received: String(Number(item.quantity_ordered) - Number(item.quantity_received)),
                batch_number: '',
                expires_on: '',
            })),
        note: '',
    });
    const paymentForm = useForm({ amount: netDue, reference: '', note: '' });
    const returnForm = useForm({ items: [] as { purchase_order_item_id: number; quantity: string }[], reason: '' });
    function receive(event: FormEvent) {
        event.preventDefault();
        receiptForm.post(`/purchases/${order.id}/receive`, { onSuccess: () => setSheet(null) });
    }
    function pay(event: FormEvent) {
        event.preventDefault();
        paymentForm.post(`/purchases/${order.id}/payments`, { onSuccess: () => setSheet(null) });
    }
    function openReturn() {
        returnForm.setData({
            items: items
                .filter((item) => Number(item.quantity_received) > Number(item.quantity_returned))
                .map((item) => ({ purchase_order_item_id: item.id, quantity: '0' })),
            reason: '',
        });
        returnForm.clearErrors();
        setSheet('return');
    }
    function submitReturn(event: FormEvent) {
        event.preventDefault();
        returnForm.transform((data) => ({
            ...data,
            items: data.items.filter((item) => Number(item.quantity) > 0),
        }));
        returnForm.post(`/purchases/${order.id}/returns`, { onSuccess: () => setSheet(null) });
    }
    const canReceiveNow =
        canReceive &&
        ['ordered', 'partially_received'].includes(order.receiving_status) &&
        receiptForm.data.items.length > 0;
    const canPayNow =
        canManage && netDue > 0 && order.receiving_status !== 'cancelled' && order.receiving_status !== 'draft';
    const canReturnNow =
        canManage &&
        ['partially_received', 'received'].includes(order.receiving_status) &&
        items.some((item) => Number(item.quantity_received) > Number(item.quantity_returned));
    return (
        <AppLayout title="Detail purchase order">
            <Head title={order.number} />
            <div className="mb-5">
                <Link href="/purchases" className="text-sm font-semibold text-[var(--pos-primary)] hover:underline">
                    ← Kembali ke purchase order
                </Link>
            </div>
            <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <h2 className="font-mono text-2xl font-semibold tracking-[-0.025em]">{order.number}</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Dibuat {new Date(order.created_at).toLocaleString('id-ID')}
                    </p>
                </div>
                <div className="flex flex-wrap gap-2 text-sm">
                    <span className="rounded-md bg-[var(--pos-raised)] px-3 py-2">
                        {receiveLabel(order.receiving_status)}
                    </span>
                    <span className="rounded-md bg-[var(--pos-raised)] px-3 py-2">
                        {paymentLabel(order.payment_status)}
                    </span>
                </div>
            </div>
            <div className="grid gap-5 xl:grid-cols-[1.3fr_0.7fr]">
                <div className="space-y-5">
                    <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                        <div className="border-b border-[var(--pos-border)] px-5 py-4">
                            <h3 className="font-semibold">Item pesanan</h3>
                        </div>
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-[720px] text-left text-sm">
                                <thead className="bg-[var(--pos-raised)] text-xs uppercase text-[var(--pos-secondary)]">
                                    <tr>
                                        <th className="px-5 py-3">Produk</th>
                                        <th className="px-4 py-3 text-right">Pesanan</th>
                                        <th className="px-4 py-3 text-right">Diterima</th>
                                        <th className="px-4 py-3 text-right">Diretur</th>
                                        <th className="px-5 py-3 text-right">Biaya</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-[var(--pos-border)]">
                                    {items.map((item) => (
                                        <tr key={item.id}>
                                            <td className="px-5 py-3">
                                                <p className="font-semibold">{item.product_name}</p>
                                                <p className="text-xs text-[var(--pos-muted)]">
                                                    {money.format(item.unit_cost)} per unit
                                                </p>
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {Number(item.quantity_ordered).toLocaleString('id-ID')}
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {Number(item.quantity_received).toLocaleString('id-ID')}
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {Number(item.quantity_returned).toLocaleString('id-ID')}
                                            </td>
                                            <td className="px-5 py-3 text-right tabular-nums">
                                                {money.format(item.line_total)}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                        <dl className="ml-auto max-w-xs space-y-2 border-t border-[var(--pos-border)] px-5 py-4 text-sm">
                            <Row label="Subtotal" amount={order.subtotal} />
                            <Row label="Total" amount={order.total} strong />
                        </dl>
                    </section>
                    {canReceiveNow && (
                        <>
                            <button type="button" onClick={() => setSheet('receive')} className="pos-button">
                                Terima barang
                            </button>
                            <SideSheet
                                open={sheet === 'receive'}
                                onClose={() => setSheet(null)}
                                title="Terima barang"
                                description="Stok bertambah setelah jumlah fisik yang diterima dicatat."
                            >
                                <form onSubmit={receive} className="space-y-4">
                                    {receiptForm.data.items.map((input, index) => {
                                        const item = items.find(
                                            (candidate) => candidate.id === input.purchase_order_item_id,
                                        )!;
                                        const remaining =
                                            Number(item.quantity_ordered) - Number(item.quantity_received);
                                        return (
                                            <div
                                                key={item.id}
                                                className="rounded-lg border border-[var(--pos-border)] p-3"
                                            >
                                                <div className="mb-3 flex flex-wrap items-center justify-between gap-2 text-sm">
                                                    <span className="font-medium">{item.product_name}</span>
                                                    <span className="text-xs text-[var(--pos-muted)]">
                                                        Sisa {remaining.toLocaleString('id-ID')}
                                                    </span>
                                                </div>
                                                <Field label="Kuantitas diterima">
                                                    <input
                                                        className="pos-input min-h-10 text-right tabular-nums"
                                                        type="number"
                                                        min="0.001"
                                                        max={remaining}
                                                        step="0.001"
                                                        value={input.quantity_received}
                                                        onChange={(event) =>
                                                            receiptForm.setData(
                                                                'items',
                                                                receiptForm.data.items.map((row, i) =>
                                                                    i === index
                                                                        ? {
                                                                              ...row,
                                                                              quantity_received: event.target.value,
                                                                          }
                                                                        : row,
                                                                ),
                                                            )
                                                        }
                                                        required
                                                    />
                                                </Field>
                                                {item.tracks_expiry && (
                                                    <div className="mt-3 grid gap-3 sm:grid-cols-2">
                                                        <Field label="Nomor batch (opsional)">
                                                            <input
                                                                className="pos-input"
                                                                maxLength={100}
                                                                value={input.batch_number}
                                                                onChange={(event) =>
                                                                    receiptForm.setData(
                                                                        'items',
                                                                        receiptForm.data.items.map((row, i) =>
                                                                            i === index
                                                                                ? {
                                                                                      ...row,
                                                                                      batch_number: event.target.value,
                                                                                  }
                                                                                : row,
                                                                        ),
                                                                    )
                                                                }
                                                            />
                                                        </Field>
                                                        <Field label="Tanggal kedaluwarsa">
                                                            <input
                                                                className="pos-input"
                                                                type="date"
                                                                value={input.expires_on}
                                                                onChange={(event) =>
                                                                    receiptForm.setData(
                                                                        'items',
                                                                        receiptForm.data.items.map((row, i) =>
                                                                            i === index
                                                                                ? {
                                                                                      ...row,
                                                                                      expires_on: event.target.value,
                                                                                  }
                                                                                : row,
                                                                        ),
                                                                    )
                                                                }
                                                                required
                                                            />
                                                        </Field>
                                                    </div>
                                                )}
                                            </div>
                                        );
                                    })}
                                    <Field label="Catatan penerimaan">
                                        <input
                                            className="pos-input"
                                            value={receiptForm.data.note}
                                            onChange={(e) => receiptForm.setData('note', e.target.value)}
                                        />
                                    </Field>
                                    {errors.items?.[0] && (
                                        <p role="alert" className="text-sm text-red-700">
                                            {errors.items[0]}
                                        </p>
                                    )}
                                    <button disabled={receiptForm.processing} className="pos-button w-full">
                                        {receiptForm.processing ? 'Menyimpan penerimaan…' : 'Catat penerimaan'}
                                    </button>
                                </form>
                            </SideSheet>
                        </>
                    )}
                    {canReturnNow && (
                        <>
                            <button
                                type="button"
                                onClick={openReturn}
                                className="rounded-lg border border-[var(--pos-border)] px-4 py-2.5 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                            >
                                Retur barang ke supplier
                            </button>
                            <SideSheet
                                open={sheet === 'return'}
                                onClose={() => setSheet(null)}
                                title="Retur barang"
                                description="Jumlah retur mengurangi stok tersedia. Nilai retur dicatat sebagai kredit supplier, bukan sebagai pembayaran tunai otomatis."
                            >
                                <form onSubmit={submitReturn} className="space-y-4">
                                    {returnForm.data.items.map((input, index) => {
                                        const item = items.find(
                                            (candidate) => candidate.id === input.purchase_order_item_id,
                                        )!;
                                        const remaining =
                                            Number(item.quantity_received) - Number(item.quantity_returned);
                                        return (
                                            <label
                                                key={item.id}
                                                className="grid grid-cols-[minmax(0,1fr)_130px] items-center gap-3 text-sm"
                                            >
                                                <span>
                                                    {item.product_name}
                                                    <small className="block text-xs text-[var(--pos-muted)]">
                                                        Dapat diretur {remaining.toLocaleString('id-ID')} ·{' '}
                                                        {money.format(item.unit_cost)} per unit
                                                    </small>
                                                </span>
                                                <input
                                                    className="pos-input min-h-10 text-right tabular-nums"
                                                    type="number"
                                                    min="0"
                                                    max={remaining}
                                                    step="0.001"
                                                    value={input.quantity}
                                                    onChange={(event) =>
                                                        returnForm.setData(
                                                            'items',
                                                            returnForm.data.items.map((row, i) =>
                                                                i === index
                                                                    ? { ...row, quantity: event.target.value }
                                                                    : row,
                                                            ),
                                                        )
                                                    }
                                                />
                                            </label>
                                        );
                                    })}
                                    <Field label="Alasan retur">
                                        <textarea
                                            className="pos-input min-h-24 resize-y"
                                            value={returnForm.data.reason}
                                            onChange={(event) => returnForm.setData('reason', event.target.value)}
                                            maxLength={500}
                                            required
                                        />
                                    </Field>
                                    {(errors.items?.[0] || returnForm.errors.items) && (
                                        <p role="alert" className="text-sm text-red-800">
                                            {errors.items?.[0] || returnForm.errors.items}
                                        </p>
                                    )}
                                    {(errors.reason?.[0] || returnForm.errors.reason) && (
                                        <p role="alert" className="text-sm text-red-800">
                                            {errors.reason?.[0] || returnForm.errors.reason}
                                        </p>
                                    )}
                                    <button
                                        disabled={returnForm.processing}
                                        className="pos-button w-full disabled:opacity-60"
                                    >
                                        {returnForm.processing ? 'Mencatat retur…' : 'Konfirmasi retur'}
                                    </button>
                                </form>
                            </SideSheet>
                        </>
                    )}
                    <section className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                        <div className="border-b border-[var(--pos-border)] px-5 py-4">
                            <h3 className="font-semibold">Riwayat penerimaan</h3>
                        </div>
                        {receipts.length ? (
                            <div className="divide-y divide-[var(--pos-border)]">
                                {receipts.map((receipt) => (
                                    <div
                                        key={receipt.id}
                                        className="flex flex-wrap justify-between gap-2 px-5 py-3 text-sm"
                                    >
                                        <span className="font-mono">{receipt.number}</span>
                                        <span>{new Date(receipt.received_at).toLocaleString('id-ID')}</span>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <p className="px-5 py-5 text-sm text-[var(--pos-secondary)]">
                                Belum ada barang yang diterima.
                            </p>
                        )}
                    </section>
                    <section className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                        <div className="border-b border-[var(--pos-border)] px-5 py-4">
                            <h3 className="font-semibold">Riwayat retur pembelian</h3>
                        </div>
                        {returns.length > 0 ? (
                            <div className="divide-y divide-[var(--pos-border)]">
                                {returns.map((purchaseReturn) => (
                                    <div
                                        key={purchaseReturn.id}
                                        className="flex flex-wrap items-start justify-between gap-3 px-5 py-3 text-sm"
                                    >
                                        <div>
                                            <p className="font-mono text-xs font-semibold">{purchaseReturn.number}</p>
                                            <p className="mt-1 text-[var(--pos-secondary)]">{purchaseReturn.reason}</p>
                                            <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                                {new Date(purchaseReturn.returned_at).toLocaleString('id-ID')}
                                            </p>
                                        </div>
                                        <strong className="tabular-nums">{money.format(purchaseReturn.amount)}</strong>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <p className="px-5 py-5 text-sm text-[var(--pos-secondary)]">Belum ada retur pembelian.</p>
                        )}
                    </section>
                </div>
                <aside className="space-y-5">
                    <section className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-5">
                        <h3 className="font-semibold">Pembayaran supplier</h3>
                        <dl className="mt-4 space-y-3 border-b border-[var(--pos-border)] pb-4 text-sm">
                            <Row label="Total pesanan" amount={order.total} />
                            <Row label="Sudah dibayar" amount={order.paid_total} />
                            <Row label="Kredit retur" amount={order.returned_total} />
                            <Row label="Sisa pembayaran" amount={netDue} strong />
                            {supplierCredit > 0 && <Row label="Kredit supplier" amount={supplierCredit} strong />}
                        </dl>
                        {canPayNow && (
                            <button
                                type="button"
                                onClick={() => setSheet('pay')}
                                className="mt-4 w-full rounded-lg border border-[var(--pos-border)] px-4 py-2.5 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                            >
                                Catat pembayaran
                            </button>
                        )}
                        {canPayNow && (
                            <SideSheet
                                open={sheet === 'pay'}
                                onClose={() => setSheet(null)}
                                title="Pembayaran supplier"
                                description="Catat nominal yang benar-benar dibayarkan ke supplier."
                            >
                                <form onSubmit={pay} className="space-y-3">
                                    <Field label="Nominal pembayaran (Rp)">
                                        <RupiahInput
                                            className="pos-input"
                                            value={paymentForm.data.amount}
                                            onValueChange={(amount) => paymentForm.setData('amount', amount)}
                                            required
                                        />
                                    </Field>
                                    <Field label="Referensi">
                                        <input
                                            className="pos-input"
                                            value={paymentForm.data.reference}
                                            onChange={(e) => paymentForm.setData('reference', e.target.value)}
                                        />
                                    </Field>
                                    <Field label="Catatan">
                                        <input
                                            className="pos-input"
                                            value={paymentForm.data.note}
                                            onChange={(e) => paymentForm.setData('note', e.target.value)}
                                        />
                                    </Field>
                                    {errors.amount?.[0] && (
                                        <p role="alert" className="text-sm text-red-700">
                                            {errors.amount[0]}
                                        </p>
                                    )}
                                    <button disabled={paymentForm.processing} className="pos-button w-full">
                                        {paymentForm.processing ? 'Menyimpan…' : 'Simpan pembayaran'}
                                    </button>
                                </form>
                            </SideSheet>
                        )}
                        {payments.length > 0 && (
                            <div className="mt-5 border-t border-[var(--pos-border)] pt-4">
                                <h4 className="text-sm font-semibold">Riwayat pembayaran</h4>
                                <div className="mt-2 space-y-3">
                                    {payments.map((payment) => (
                                        <div key={payment.id} className="flex justify-between gap-2 text-xs">
                                            <span>
                                                {new Date(payment.paid_at).toLocaleDateString('id-ID')}
                                                {payment.reference ? ` · ${payment.reference}` : ''}
                                            </span>
                                            <strong className="tabular-nums">{money.format(payment.amount)}</strong>
                                        </div>
                                    ))}
                                </div>
                            </div>
                        )}
                    </section>
                    {canManage && order.receiving_status === 'ordered' && order.paid_total === 0 && (
                        <section className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-5">
                            <h3 className="font-semibold">Batalkan pesanan</h3>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Pesanan hanya bisa dibatalkan sebelum penerimaan dan pembayaran.
                            </p>
                            <button
                                onClick={() => {
                                    if (window.confirm(`Batalkan ${order.number}?`))
                                        router.post(`/purchases/${order.id}/cancel`);
                                }}
                                className="mt-4 rounded-lg border border-red-200 px-4 py-2.5 text-sm font-semibold text-red-800 hover:bg-red-50"
                            >
                                Batalkan purchase order
                            </button>
                        </section>
                    )}
                </aside>
            </div>
        </AppLayout>
    );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
    return (
        <label className="block text-sm font-semibold">
            {label}
            <div className="mt-1.5 font-normal">{children}</div>
        </label>
    );
}
function Row({ label, amount, strong = false }: { label: string; amount: number; strong?: boolean }) {
    return (
        <div className={`flex justify-between gap-2 ${strong ? 'font-semibold' : 'text-[var(--pos-secondary)]'}`}>
            <dt>{label}</dt>
            <dd className="tabular-nums">{money.format(amount)}</dd>
        </div>
    );
}
