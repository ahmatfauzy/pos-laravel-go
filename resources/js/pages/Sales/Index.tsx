import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';

type Sale = {
    id: number;
    number: string;
    sold_at: string;
    subtotal: number;
    tax_total: number;
    total: number;
    status: string;
    paid_total: number;
    change_total: number;
};
type Props = {
    sales: { data: Sale[]; links: { url: string | null; label: string; active: boolean }[]; total: number };
    search: string;
    canRefund: boolean;
    canVoid: boolean;
    paymentMethods: { id: number; name: string; kind: 'cash' | 'manual' }[];
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function SalesIndex() {
    const { sales, search, canRefund, canVoid, paymentMethods } = usePage<Props>().props;
    const [term, setTerm] = useState(search);
    const [voidSale, setVoidSale] = useState<Sale | null>(null);
    const voidForm = useForm({ reason: '', payment_method_id: '', reference: '' });
    const formErrors = voidForm.errors as Record<string, string | undefined>;

    function submitVoid(event: FormEvent) {
        event.preventDefault();
        if (!voidSale) return;
        voidForm.transform((data) => ({ ...data, payment_method_id: Number(data.payment_method_id) }));
        voidForm.post(`/sales/${voidSale.id}/void`, {
            onSuccess: () => {
                setVoidSale(null);
                voidForm.reset();
            },
        });
    }

    return (
        <AppLayout title="Transaksi">
            <Head title="Transaksi" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Transaksi</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Penjualan yang tercatat pada outlet aktif.
                    </p>
                </div>
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        router.get('/sales', { q: term });
                    }}
                    className="flex gap-2"
                >
                    <label className="sr-only" htmlFor="sales-search">
                        Cari nomor transaksi
                    </label>
                    <input
                        id="sales-search"
                        className="pos-input min-h-10 w-full sm:w-64"
                        value={term}
                        onChange={(e) => setTerm(e.target.value)}
                        placeholder="Nomor transaksi"
                    />
                    <button className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 text-sm font-semibold hover:bg-[var(--pos-raised)]">
                        Cari
                    </button>
                </form>
            </div>
            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="grid gap-3 p-3 sm:hidden">
                    {sales.data.map((sale) => (
                        <article key={sale.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex flex-wrap items-start justify-between gap-2">
                                <h3 className="break-all font-mono text-xs font-semibold">{sale.number}</h3>
                                <span className="text-xs font-semibold text-[var(--pos-secondary)]">
                                    {sale.status === 'completed'
                                        ? 'Selesai'
                                        : sale.status === 'partially_returned'
                                          ? 'Retur sebagian'
                                          : sale.status === 'returned'
                                            ? 'Diretur'
                                            : sale.status === 'voided'
                                              ? 'Dibatalkan'
                                              : sale.status}
                                </span>
                            </div>
                            <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                {new Date(sale.sold_at).toLocaleString('id-ID')}
                            </p>
                            <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Subtotal</dt>
                                    <dd className="mt-0.5 tabular-nums">{money.format(sale.subtotal)}</dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Total</dt>
                                    <dd className="mt-0.5 font-semibold tabular-nums">{money.format(sale.total)}</dd>
                                </div>
                            </dl>
                            <div className="mt-3 flex flex-wrap gap-2 border-t border-[var(--pos-border)] pt-3">
                                <Link href={`/sales/${sale.id}/receipt`} className="pos-button-secondary min-h-11">
                                    Struk
                                </Link>
                                {canRefund && (sale.status === 'completed' || sale.status === 'partially_returned') && (
                                    <Link
                                        href={`/sales/${sale.id}/returns/create`}
                                        className="pos-button-secondary min-h-11"
                                    >
                                        Retur
                                    </Link>
                                )}
                                {canVoid && sale.status === 'completed' && (
                                    <button
                                        type="button"
                                        onClick={() => {
                                            voidForm.reset();
                                            setVoidSale(sale);
                                        }}
                                        className="min-h-11 rounded-lg px-3 font-semibold text-red-800 hover:bg-red-50"
                                    >
                                        Batalkan
                                    </button>
                                )}
                            </div>
                        </article>
                    ))}
                    {sales.data.length === 0 && (
                        <div className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-10 text-center">
                            <p className="font-semibold">Belum ada transaksi</p>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Transaksi POS yang selesai akan muncul di sini.
                            </p>
                        </div>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[760px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Nomor</th>
                                <th className="px-4 py-3">Waktu</th>
                                <th className="px-4 py-3">Status</th>
                                <th className="px-4 py-3 text-right">Subtotal</th>
                                <th className="px-4 py-3 text-right">Total</th>
                                <th className="px-5 py-3 text-right">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {sales.data.map((sale) => (
                                <tr key={sale.id} className="hover:bg-[var(--pos-page)]">
                                    <td className="px-5 py-4 font-mono text-xs font-semibold">{sale.number}</td>
                                    <td className="px-4 py-4">{new Date(sale.sold_at).toLocaleString('id-ID')}</td>
                                    <td className="px-4 py-4">
                                        {sale.status === 'completed'
                                            ? 'Selesai'
                                            : sale.status === 'partially_returned'
                                              ? 'Retur sebagian'
                                              : sale.status === 'returned'
                                                ? 'Diretur'
                                                : sale.status === 'voided'
                                                  ? 'Dibatalkan'
                                                  : sale.status}
                                    </td>
                                    <td className="px-4 py-4 text-right tabular-nums">{money.format(sale.subtotal)}</td>
                                    <td className="px-4 py-4 text-right font-semibold tabular-nums">
                                        {money.format(sale.total)}
                                    </td>
                                    <td className="px-5 py-4 text-right">
                                        <div className="flex justify-end gap-4">
                                            <Link
                                                href={`/sales/${sale.id}/receipt`}
                                                className="font-semibold text-[var(--pos-primary)] hover:underline"
                                            >
                                                Struk
                                            </Link>
                                            {canRefund &&
                                                (sale.status === 'completed' ||
                                                    sale.status === 'partially_returned') && (
                                                    <Link
                                                        href={`/sales/${sale.id}/returns/create`}
                                                        className="font-semibold text-[var(--pos-primary)] hover:underline"
                                                    >
                                                        Retur
                                                    </Link>
                                                )}
                                            {canVoid && sale.status === 'completed' && (
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        voidForm.reset();
                                                        setVoidSale(sale);
                                                    }}
                                                    className="font-semibold text-red-800 hover:underline"
                                                >
                                                    Batalkan
                                                </button>
                                            )}
                                        </div>
                                    </td>
                                </tr>
                            ))}
                            {sales.data.length === 0 && (
                                <tr>
                                    <td colSpan={6} className="px-5 py-14 text-center">
                                        <p className="font-semibold">Belum ada transaksi</p>
                                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                            Transaksi POS yang selesai akan muncul di sini.
                                        </p>
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {sales.links.length > 3 && (
                    <nav
                        aria-label="Halaman transaksi"
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] px-4 py-3"
                    >
                        {sales.links.map((link, i) => (
                            <button
                                key={i}
                                disabled={!link.url || link.active}
                                onClick={() => link.url && router.get(link.url)}
                                className={`min-h-9 min-w-9 rounded-md px-3 text-sm ${link.active ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'hover:bg-[var(--pos-raised)]'} disabled:opacity-50`}
                                dangerouslySetInnerHTML={{ __html: link.label }}
                            />
                        ))}
                    </nav>
                )}
            </section>
            <SideSheet
                open={voidSale !== null}
                onClose={() => setVoidSale(null)}
                title="Batalkan transaksi"
                description={
                    voidSale ? `Transaksi ${voidSale.number} akan dibalik penuh dan dicatat di struk.` : undefined
                }
            >
                <form onSubmit={submitVoid} className="space-y-4">
                    <p className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-page)] px-4 py-3 text-sm leading-5 text-[var(--pos-secondary)]">
                        Barang terlacak akan kembali ke stok dan refund penuh tercatat. Tindakan ini tidak dapat
                        dibatalkan. Refund tunai memerlukan shift aktif dengan saldo kas yang cukup.
                    </p>
                    {formErrors.sale && (
                        <p role="alert" className="text-sm text-red-700">
                            {formErrors.sale}
                        </p>
                    )}
                    <label className="block text-sm font-semibold">
                        Alasan pembatalan
                        <textarea
                            className="pos-input mt-1.5 min-h-24 resize-y"
                            value={voidForm.data.reason}
                            onChange={(event) => voidForm.setData('reason', event.target.value)}
                            maxLength={500}
                            required
                        />
                        {voidForm.errors.reason && (
                            <span role="alert" className="mt-1 block font-normal text-red-700">
                                {voidForm.errors.reason}
                            </span>
                        )}
                    </label>
                    <label className="block text-sm font-semibold">
                        Metode refund
                        <select
                            className="pos-input mt-1.5"
                            value={voidForm.data.payment_method_id}
                            onChange={(event) => voidForm.setData('payment_method_id', event.target.value)}
                            required
                        >
                            <option value="">Pilih metode refund</option>
                            {paymentMethods.map((method) => (
                                <option key={method.id} value={method.id}>
                                    {method.name}
                                </option>
                            ))}
                        </select>
                        {voidForm.errors.payment_method_id && (
                            <span role="alert" className="mt-1 block font-normal text-red-700">
                                {voidForm.errors.payment_method_id}
                            </span>
                        )}
                    </label>
                    <label className="block text-sm font-semibold">
                        Referensi pembayaran <span className="font-normal text-[var(--pos-muted)]">(opsional)</span>
                        <input
                            className="pos-input mt-1.5"
                            value={voidForm.data.reference}
                            onChange={(event) => voidForm.setData('reference', event.target.value)}
                            maxLength={255}
                        />
                    </label>
                    <div className="flex justify-end gap-2 border-t border-[var(--pos-border)] pt-4">
                        <button
                            type="button"
                            onClick={() => setVoidSale(null)}
                            className="min-h-10 rounded-lg border border-[var(--pos-border)] px-4 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                        >
                            Kembali
                        </button>
                        <button
                            disabled={voidForm.processing}
                            className="min-h-10 rounded-lg bg-red-800 px-4 text-sm font-semibold text-white hover:bg-red-900 disabled:opacity-50"
                        >
                            {voidForm.processing ? 'Membatalkan…' : 'Batalkan transaksi'}
                        </button>
                    </div>
                </form>
            </SideSheet>
        </AppLayout>
    );
}
