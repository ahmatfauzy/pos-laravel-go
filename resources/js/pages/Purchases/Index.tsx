import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';
import RupiahInput from '../../components/RupiahInput';

type Supplier = { id: number; name: string };
type Product = { id: number; name: string; sku: string; cost_price: number };
type Order = {
    id: number;
    number: string;
    supplier_id: number;
    receiving_status: string;
    payment_status: string;
    total: number;
    paid_total: number;
    created_at: string;
};
type Props = {
    orders: { data: Order[]; links: { url: string | null; label: string; active: boolean }[]; total: number };
    suppliers: Supplier[];
    products: Product[];
    canManage: boolean;
    canReceive: boolean;
};
type DraftItem = { product_id: string; quantity: string; unit_cost: number };
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function PurchasesIndex() {
    const { orders, suppliers, products, canManage } = usePage<Props>().props;
    const [items, setItems] = useState<DraftItem[]>([{ product_id: '', quantity: '1', unit_cost: 0 }]);
    const [sheetOpen, setSheetOpen] = useState(false);
    const form = useForm({ supplier_id: '', note: '' });
    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            supplier_id: Number(data.supplier_id),
            items: items.map((item) => ({
                product_id: Number(item.product_id),
                quantity: item.quantity,
                unit_cost: item.unit_cost,
            })),
        }));
        form.post('/purchases', {
            onSuccess: () => {
                setSheetOpen(false);
                form.reset();
                setItems([{ product_id: '', quantity: '1', unit_cost: 0 }]);
            },
        });
    }
    function update(index: number, patch: Partial<DraftItem>) {
        setItems((rows) => rows.map((row, i) => (i === index ? { ...row, ...patch } : row)));
    }
    return (
        <AppLayout title="Purchase order">
            <Head title="Purchase order" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Purchase order</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Buat pesanan dan catat penerimaan agar stok bertambah setelah barang tiba.
                    </p>
                </div>
                {canManage && (
                    <div className="flex flex-col items-start gap-2">
                        <button
                            type="button"
                            disabled={!suppliers.length || !products.length}
                            onClick={() => setSheetOpen(true)}
                            className="pos-button disabled:cursor-not-allowed disabled:opacity-50"
                        >
                            Tambah purchase order
                        </button>
                        {(!suppliers.length || !products.length) && (
                            <p className="text-xs leading-5 text-[var(--pos-secondary)]">
                                Untuk membuat pesanan, tambahkan{' '}
                                {!suppliers.length && (
                                    <Link
                                        href="/suppliers"
                                        className="font-semibold text-[var(--pos-primary)] underline underline-offset-2"
                                    >
                                        supplier
                                    </Link>
                                )}
                                {!suppliers.length && !products.length && ' dan '}
                                {!products.length && (
                                    <Link
                                        href="/products"
                                        className="font-semibold text-[var(--pos-primary)] underline underline-offset-2"
                                    >
                                        produk
                                    </Link>
                                )}{' '}
                                terlebih dahulu.
                            </p>
                        )}
                    </div>
                )}
            </div>
            {canManage && (
                <SideSheet
                    open={sheetOpen}
                    onClose={() => setSheetOpen(false)}
                    title="Buat purchase order"
                    description="Stok baru masuk setelah barang diterima di outlet."
                >
                    <form onSubmit={submit} className="space-y-4">
                        <Field label="Supplier">
                            <select
                                className="pos-input max-w-xl"
                                value={form.data.supplier_id}
                                onChange={(e) => form.setData('supplier_id', e.target.value)}
                                required
                            >
                                <option value="">Pilih supplier</option>
                                {suppliers.map((supplier) => (
                                    <option key={supplier.id} value={supplier.id}>
                                        {supplier.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <div className="space-y-3">
                            {items.map((item, index) => (
                                <div
                                    key={index}
                                    className="grid gap-3 rounded-lg border border-[var(--pos-border)] p-3 sm:grid-cols-[minmax(0,1fr)_140px_180px_auto] sm:items-end"
                                >
                                    <Field label="Produk">
                                        <select
                                            className="pos-input"
                                            value={item.product_id}
                                            onChange={(e) => {
                                                const product = products.find(
                                                    (candidate) => candidate.id === Number(e.target.value),
                                                );
                                                update(index, {
                                                    product_id: e.target.value,
                                                    unit_cost: product?.cost_price ?? 0,
                                                });
                                            }}
                                            required
                                        >
                                            <option value="">Pilih produk</option>
                                            {products.map((product) => (
                                                <option key={product.id} value={product.id}>
                                                    {product.name} · {product.sku}
                                                </option>
                                            ))}
                                        </select>
                                    </Field>
                                    <Field label="Jumlah">
                                        <input
                                            className="pos-input"
                                            type="number"
                                            min="0.001"
                                            step="0.001"
                                            value={item.quantity}
                                            onChange={(e) => update(index, { quantity: e.target.value })}
                                            required
                                        />
                                    </Field>
                                    <Field label="Harga beli / unit (Rp)">
                                        <RupiahInput
                                            className="pos-input"
                                            value={item.unit_cost}
                                            onValueChange={(unit_cost) => update(index, { unit_cost })}
                                            required
                                        />
                                    </Field>
                                    <button
                                        type="button"
                                        disabled={items.length === 1}
                                        onClick={() => setItems((rows) => rows.filter((_, i) => i !== index))}
                                        className="rounded-md px-3 py-2 text-sm font-semibold text-red-800 hover:bg-red-50 disabled:opacity-40"
                                    >
                                        Hapus
                                    </button>
                                </div>
                            ))}
                        </div>
                        <div className="flex flex-wrap justify-between gap-3">
                            <button
                                type="button"
                                onClick={() =>
                                    setItems((rows) => [...rows, { product_id: '', quantity: '1', unit_cost: 0 }])
                                }
                                className="rounded-lg border border-[var(--pos-border)] px-4 py-2.5 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                            >
                                Tambah produk
                            </button>
                            <Field label="Catatan">
                                <input
                                    className="pos-input min-w-64"
                                    value={form.data.note}
                                    onChange={(e) => form.setData('note', e.target.value)}
                                />
                            </Field>
                            <button
                                disabled={form.processing || !suppliers.length || !products.length}
                                className="pos-button self-end"
                            >
                                {form.processing ? 'Menyimpan…' : 'Buat purchase order'}
                            </button>
                        </div>
                    </form>
                </SideSheet>
            )}
            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="grid gap-3 p-3 sm:hidden">
                    {orders.data.map((order) => (
                        <article key={order.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex flex-wrap items-start justify-between gap-2">
                                <div>
                                    <h3 className="font-mono text-xs font-semibold">{order.number}</h3>
                                    <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                        {new Date(order.created_at).toLocaleDateString('id-ID')}
                                    </p>
                                </div>
                                <p className="font-semibold tabular-nums">{money.format(order.total)}</p>
                            </div>
                            <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Penerimaan</dt>
                                    <dd className="mt-0.5">{receiveLabel(order.receiving_status)}</dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Pembayaran</dt>
                                    <dd className="mt-0.5">{paymentLabel(order.payment_status)}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Sudah dibayar</dt>
                                    <dd className="mt-0.5 tabular-nums">{money.format(order.paid_total)}</dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Sisa pembayaran</dt>
                                    <dd className="mt-0.5 tabular-nums">
                                        {money.format(Math.max(order.total - order.paid_total, 0))}
                                    </dd>
                                </div>
                            </dl>
                            <Link href={`/purchases/${order.id}`} className="pos-button-secondary mt-3 min-h-11 w-full">
                                Buka pesanan
                            </Link>
                        </article>
                    ))}
                    {orders.data.length === 0 && (
                        <div className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-10 text-center">
                            <p className="font-semibold">Belum ada purchase order</p>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Pesanan yang dibuat akan tampil di sini.
                            </p>
                        </div>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[700px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Nomor / tanggal</th>
                                <th className="px-4 py-3">Penerimaan</th>
                                <th className="px-4 py-3">Pembayaran</th>
                                <th className="px-4 py-3 text-right">Total</th>
                                <th className="px-5 py-3 text-right">Detail</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {orders.data.map((order) => (
                                <tr key={order.id}>
                                    <td className="px-5 py-4">
                                        <p className="font-mono text-xs font-semibold">{order.number}</p>
                                        <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                            {new Date(order.created_at).toLocaleDateString('id-ID')}
                                        </p>
                                    </td>
                                    <td className="px-4 py-4">{receiveLabel(order.receiving_status)}</td>
                                    <td className="px-4 py-4">{paymentLabel(order.payment_status)}</td>
                                    <td className="px-4 py-4 text-right font-semibold tabular-nums">
                                        {money.format(order.total)}
                                    </td>
                                    <td className="px-5 py-4 text-right">
                                        <Link
                                            href={`/purchases/${order.id}`}
                                            className="font-semibold text-[var(--pos-primary)] hover:underline"
                                        >
                                            Buka pesanan
                                        </Link>
                                    </td>
                                </tr>
                            ))}
                            {orders.data.length === 0 && (
                                <tr>
                                    <td colSpan={5} className="px-5 py-14 text-center">
                                        <p className="font-semibold">Belum ada purchase order</p>
                                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                            Pesanan yang dibuat akan tampil di sini.
                                        </p>
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {orders.links.length > 3 && (
                    <nav
                        aria-label="Halaman purchase order"
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] p-3"
                    >
                        {orders.links.map((link, i) => (
                            <button
                                key={i}
                                disabled={!link.url || link.active}
                                onClick={() => link.url && router.get(link.url)}
                                className={`min-h-9 min-w-9 rounded px-3 text-sm ${link.active ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'hover:bg-[var(--pos-raised)]'} disabled:opacity-50`}
                                dangerouslySetInnerHTML={{ __html: link.label }}
                            />
                        ))}
                    </nav>
                )}
            </section>
        </AppLayout>
    );
}

export function receiveLabel(status: string) {
    return (
        (
            {
                draft: 'Draft',
                ordered: 'Dipesan',
                partially_received: 'Diterima sebagian',
                received: 'Diterima penuh',
                cancelled: 'Dibatalkan',
            } as Record<string, string>
        )[status] ?? status
    );
}
export function paymentLabel(status: string) {
    return (
        ({ unpaid: 'Belum dibayar', partial: 'Dibayar sebagian', paid: 'Lunas' } as Record<string, string>)[status] ??
        status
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
