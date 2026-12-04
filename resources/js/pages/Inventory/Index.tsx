import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';
import RupiahInput from '../../components/RupiahInput';

type Product = {
    id: number;
    name: string;
    sku: string;
    cost_price: number;
    minimum_stock: string;
    tracks_expiry: boolean;
};
type Inventory = { product_id: number; quantity: string; average_unit_cost: string };
type Batch = {
    id: number;
    product_id: number;
    product_name: string;
    sku: string;
    batch_number: string | null;
    expires_on: string | null;
    quantity: string;
};
type Movement = {
    id: number;
    product_id: number;
    kind: string;
    quantity_before: string;
    quantity_change: string;
    quantity_after: string;
    reason: string | null;
    created_at: string;
};
type Outlet = { id: number; name: string };
type Props = {
    products: Product[];
    inventories: Inventory[];
    batches: Batch[];
    movements: Movement[];
    transferOutlets: Outlet[];
    canManage: boolean;
    errors: Record<string, string[]>;
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function InventoryIndex() {
    const { products, inventories, movements, batches, transferOutlets, canManage, errors } = usePage<Props>().props;
    const [sheet, setSheet] = useState<'adjust' | 'transfer' | 'opname' | null>(null);
    const form = useForm({
        product_id: '',
        kind: 'in',
        quantity: '',
        unit_cost: 0,
        reason: '',
        batch_number: '',
        expires_on: '',
    });
    const transferForm = useForm({ destination_outlet_id: '', product_id: '', quantity: '', reason: '' });
    const opnameForm = useForm({
        reason: '',
        items: [{ product_id: '', quantity: '', batch_number: '', expires_on: '' }],
    });
    const byProduct = new Map(products.map((product) => [product.id, product]));
    const adjustmentProduct = byProduct.get(Number(form.data.product_id));
    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({ ...data, product_id: Number(data.product_id) }));
        form.post('/inventory/movements', {
            onSuccess: () => {
                form.reset('quantity', 'reason', 'batch_number', 'expires_on');
                setSheet(null);
            },
        });
    }
    function submitTransfer(event: FormEvent) {
        event.preventDefault();
        transferForm.transform((data) => ({
            destination_outlet_id: Number(data.destination_outlet_id),
            reason: data.reason,
            items: [{ product_id: Number(data.product_id), quantity: data.quantity }],
        }));
        transferForm.post('/inventory/transfers', {
            onSuccess: () => {
                transferForm.reset('product_id', 'quantity', 'reason');
                setSheet(null);
            },
        });
    }
    function submitOpname(event: FormEvent) {
        event.preventDefault();
        opnameForm.transform((data) => ({
            reason: data.reason,
            items: data.items.map((item) => ({
                product_id: Number(item.product_id),
                quantity: item.quantity,
                batch_number: item.batch_number,
                expires_on: item.expires_on,
            })),
        }));
        opnameForm.post('/inventory/opnames', {
            onSuccess: () => {
                opnameForm.reset();
                setSheet(null);
            },
        });
    }
    return (
        <AppLayout title="Stok & pergerakan">
            <Head title="Stok & pergerakan" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Stok outlet</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Setiap penyesuaian ditulis sebagai ledger agar saldo dapat ditelusuri.
                    </p>
                </div>
                {canManage && (
                    <div className="flex flex-wrap gap-2">
                        <button type="button" onClick={() => setSheet('adjust')} className="pos-button">
                            Catat pergerakan
                        </button>
                        <button
                            type="button"
                            onClick={() => setSheet('opname')}
                            className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-2 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                        >
                            Stock opname
                        </button>
                        {transferOutlets.length > 0 && (
                            <button
                                type="button"
                                onClick={() => setSheet('transfer')}
                                className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-2 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                            >
                                Transfer
                            </button>
                        )}
                    </div>
                )}
            </div>
            {canManage && (
                <SideSheet
                    open={sheet === 'adjust'}
                    onClose={() => setSheet(null)}
                    title="Catat pergerakan stok"
                    description="Stok masuk memperbarui biaya rata-rata tertimbang. Stok keluar tidak boleh membuat saldo negatif."
                >
                    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
                        <Field label="Produk" error={errors.product_id?.[0]}>
                            <select
                                className="pos-input"
                                value={form.data.product_id}
                                onChange={(e) => {
                                    const product = byProduct.get(Number(e.target.value));
                                    form.setData({
                                        ...form.data,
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
                        <Field label="Jenis">
                            <select
                                className="pos-input"
                                value={form.data.kind}
                                onChange={(e) => form.setData('kind', e.target.value)}
                            >
                                <option value="in">Stok masuk</option>
                                <option value="out">Stok keluar</option>
                            </select>
                        </Field>
                        <Field label="Kuantitas" error={errors.quantity?.[0] || form.errors.quantity}>
                            <input
                                className="pos-input"
                                type="number"
                                min="0.001"
                                step="0.001"
                                value={form.data.quantity}
                                onChange={(e) => form.setData('quantity', e.target.value)}
                                required
                            />
                        </Field>
                        <Field label="Biaya per unit (Rp)" error={errors.unit_cost?.[0]}>
                            <RupiahInput
                                className="pos-input"
                                value={form.data.unit_cost}
                                onValueChange={(amount) => form.setData('unit_cost', amount)}
                            />
                        </Field>
                        <Field label="Alasan" error={errors.reason?.[0] || form.errors.reason}>
                            <input
                                className="pos-input"
                                value={form.data.reason}
                                onChange={(e) => form.setData('reason', e.target.value)}
                                maxLength={500}
                                required
                            />
                        </Field>
                        {adjustmentProduct?.tracks_expiry && form.data.kind === 'in' && (
                            <div className="grid gap-4 sm:col-span-2 sm:grid-cols-2">
                                <Field label="Nomor batch (opsional)" error={form.errors.batch_number}>
                                    <input
                                        className="pos-input"
                                        maxLength={100}
                                        value={form.data.batch_number}
                                        onChange={(event) => form.setData('batch_number', event.target.value)}
                                    />
                                </Field>
                                <Field
                                    label="Tanggal kedaluwarsa"
                                    error={errors.expires_on?.[0] || form.errors.expires_on}
                                >
                                    <input
                                        className="pos-input"
                                        type="date"
                                        value={form.data.expires_on}
                                        onChange={(event) => form.setData('expires_on', event.target.value)}
                                        required
                                    />
                                </Field>
                            </div>
                        )}
                        <button disabled={form.processing} className="pos-button w-full sm:col-span-2">
                            {form.processing ? 'Menyimpan…' : 'Catat pergerakan'}
                        </button>
                    </form>
                </SideSheet>
            )}
            {canManage && transferOutlets.length > 0 && (
                <SideSheet
                    open={sheet === 'transfer'}
                    onClose={() => setSheet(null)}
                    title="Transfer stok antar-outlet"
                    description="Stok keluar dan masuk dicatat beserta biaya rata-rata kedua outlet."
                >
                    <form onSubmit={submitTransfer} className="grid gap-4 sm:grid-cols-2">
                        <Field
                            label="Outlet tujuan"
                            error={errors.destination_outlet_id?.[0] || transferForm.errors.destination_outlet_id}
                        >
                            <select
                                className="pos-input"
                                value={transferForm.data.destination_outlet_id}
                                onChange={(event) => transferForm.setData('destination_outlet_id', event.target.value)}
                                required
                            >
                                <option value="">Pilih outlet</option>
                                {transferOutlets.map((outlet) => (
                                    <option key={outlet.id} value={outlet.id}>
                                        {outlet.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field label="Produk" error={errors.items?.[0]}>
                            <select
                                className="pos-input"
                                value={transferForm.data.product_id}
                                onChange={(event) => transferForm.setData('product_id', event.target.value)}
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
                        <Field label="Kuantitas" error={errors.quantity?.[0] || transferForm.errors.quantity}>
                            <input
                                className="pos-input"
                                type="number"
                                min="0.001"
                                step="0.001"
                                value={transferForm.data.quantity}
                                onChange={(event) => transferForm.setData('quantity', event.target.value)}
                                required
                            />
                        </Field>
                        <Field label="Alasan transfer" error={transferForm.errors.reason}>
                            <input
                                className="pos-input"
                                value={transferForm.data.reason}
                                onChange={(event) => transferForm.setData('reason', event.target.value)}
                                minLength={5}
                                maxLength={500}
                                required
                            />
                        </Field>
                        <button disabled={transferForm.processing} className="pos-button w-full sm:col-span-2">
                            {transferForm.processing ? 'Memindahkan…' : 'Transfer stok'}
                        </button>
                    </form>
                </SideSheet>
            )}
            {canManage && (
                <SideSheet
                    open={sheet === 'opname'}
                    onClose={() => setSheet(null)}
                    title="Stock opname"
                    description="Catat jumlah fisik. Saldo dan ledger diperbarui bersama dalam satu transaksi."
                >
                    <form onSubmit={submitOpname} className="space-y-4">
                        {opnameForm.data.items.map((item, index) => (
                            <div key={index} className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_12rem_auto]">
                                <Field
                                    label={`Produk ${index + 1}`}
                                    error={errors.items?.[0] || opnameForm.errors.items}
                                >
                                    <select
                                        className="pos-input"
                                        value={item.product_id}
                                        onChange={(event) => {
                                            const items = [...opnameForm.data.items];
                                            items[index] = { ...items[index], product_id: event.target.value };
                                            opnameForm.setData('items', items);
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
                                <Field label="Jumlah fisik" error={opnameForm.errors.items}>
                                    <input
                                        className="pos-input"
                                        type="number"
                                        min="0"
                                        step="0.001"
                                        value={item.quantity}
                                        onChange={(event) => {
                                            const items = [...opnameForm.data.items];
                                            items[index] = { ...items[index], quantity: event.target.value };
                                            opnameForm.setData('items', items);
                                        }}
                                        required
                                    />
                                </Field>
                                {byProduct.get(Number(item.product_id))?.tracks_expiry && (
                                    <div className="grid gap-3 sm:col-span-3 sm:grid-cols-2">
                                        <Field label="Nomor batch tambahan (opsional)">
                                            <input
                                                className="pos-input"
                                                value={item.batch_number}
                                                onChange={(event) => {
                                                    const items = [...opnameForm.data.items];
                                                    items[index] = {
                                                        ...items[index],
                                                        batch_number: event.target.value,
                                                    };
                                                    opnameForm.setData('items', items);
                                                }}
                                            />
                                        </Field>
                                        <Field label="Tanggal kedaluwarsa batch tambahan">
                                            <input
                                                className="pos-input"
                                                type="date"
                                                value={item.expires_on}
                                                onChange={(event) => {
                                                    const items = [...opnameForm.data.items];
                                                    items[index] = { ...items[index], expires_on: event.target.value };
                                                    opnameForm.setData('items', items);
                                                }}
                                            />
                                        </Field>
                                    </div>
                                )}
                                <button
                                    type="button"
                                    className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-2 text-sm font-semibold text-[var(--pos-ink)] hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-accent)] self-end"
                                    onClick={() =>
                                        opnameForm.setData(
                                            'items',
                                            opnameForm.data.items.length === 1
                                                ? [{ product_id: '', quantity: '', batch_number: '', expires_on: '' }]
                                                : opnameForm.data.items.filter((_, itemIndex) => itemIndex !== index),
                                        )
                                    }
                                    aria-label={`Hapus baris produk ${index + 1}`}
                                >
                                    Hapus
                                </button>
                            </div>
                        ))}
                        <button
                            type="button"
                            className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-2 text-sm font-semibold text-[var(--pos-ink)] hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-accent)]"
                            onClick={() =>
                                opnameForm.setData('items', [
                                    ...opnameForm.data.items,
                                    { product_id: '', quantity: '', batch_number: '', expires_on: '' },
                                ])
                            }
                            disabled={opnameForm.data.items.length >= 100}
                        >
                            Tambah produk
                        </button>
                        <div className="grid gap-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end">
                            <Field label="Alasan / catatan opname" error={opnameForm.errors.reason}>
                                <input
                                    className="pos-input"
                                    value={opnameForm.data.reason}
                                    onChange={(event) => opnameForm.setData('reason', event.target.value)}
                                    minLength={5}
                                    maxLength={500}
                                    required
                                />
                            </Field>
                            <button disabled={opnameForm.processing} className="pos-button">
                                {opnameForm.processing ? 'Menyimpan…' : 'Simpan hasil opname'}
                            </button>
                        </div>
                    </form>
                </SideSheet>
            )}
            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Saldo per produk</h3>
                </div>
                <div className="grid gap-3 p-3 sm:hidden">
                    {inventories.map((inventory) => {
                        const product = byProduct.get(inventory.product_id);
                        return (
                            <article
                                key={inventory.product_id}
                                className="rounded-lg border border-[var(--pos-border)] p-4"
                            >
                                <h4 className="break-words font-semibold">{product?.name ?? 'Produk diarsipkan'}</h4>
                                <p className="mt-1 font-mono text-xs text-[var(--pos-muted)]">{product?.sku}</p>
                                <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                    <div>
                                        <dt className="text-xs text-[var(--pos-muted)]">Stok</dt>
                                        <dd className="mt-0.5 font-semibold tabular-nums">
                                            {Number(inventory.quantity).toLocaleString('id-ID')}
                                        </dd>
                                    </div>
                                    <div className="text-right">
                                        <dt className="text-xs text-[var(--pos-muted)]">Minimum</dt>
                                        <dd className="mt-0.5 tabular-nums">
                                            {Number(product?.minimum_stock ?? 0).toLocaleString('id-ID')}
                                        </dd>
                                    </div>
                                    <div className="col-span-2">
                                        <dt className="text-xs text-[var(--pos-muted)]">Biaya rata-rata</dt>
                                        <dd className="mt-0.5 tabular-nums">
                                            {money.format(Number(inventory.average_unit_cost))}
                                        </dd>
                                    </div>
                                </dl>
                            </article>
                        );
                    })}
                    {inventories.length === 0 && (
                        <p className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-8 text-center text-sm text-[var(--pos-secondary)]">
                            Belum ada saldo stok di outlet ini. Catat stok awal melalui penyesuaian masuk atau
                            penerimaan pembelian.
                        </p>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[640px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Produk</th>
                                <th className="px-4 py-3 text-right">Stok</th>
                                <th className="px-4 py-3 text-right">Minimum</th>
                                <th className="px-5 py-3 text-right">Biaya rata-rata</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {inventories.map((inventory) => {
                                const product = byProduct.get(inventory.product_id);
                                return (
                                    <tr key={inventory.product_id}>
                                        <td className="px-5 py-3">
                                            <p className="font-semibold">{product?.name ?? 'Produk diarsipkan'}</p>
                                            <p className="font-mono text-xs text-[var(--pos-muted)]">{product?.sku}</p>
                                        </td>
                                        <td className="px-4 py-3 text-right font-semibold tabular-nums">
                                            {Number(inventory.quantity).toLocaleString('id-ID')}
                                        </td>
                                        <td className="px-4 py-3 text-right tabular-nums">
                                            {Number(product?.minimum_stock ?? 0).toLocaleString('id-ID')}
                                        </td>
                                        <td className="px-5 py-3 text-right tabular-nums">
                                            {money.format(Number(inventory.average_unit_cost))}
                                        </td>
                                    </tr>
                                );
                            })}
                            {inventories.length === 0 && (
                                <tr>
                                    <td
                                        colSpan={4}
                                        className="px-5 py-12 text-center text-sm text-[var(--pos-secondary)]"
                                    >
                                        Belum ada saldo stok di outlet ini. Catat stok awal melalui penyesuaian masuk
                                        atau penerimaan pembelian.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
            <section className="mt-6 overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Batch dan kedaluwarsa</h3>
                    <p className="mt-1 text-xs text-[var(--pos-secondary)]">
                        Checkout memakai lot yang tanggal kedaluwarsanya paling dekat lebih dahulu.
                    </p>
                </div>
                <div className="grid gap-3 p-3 sm:hidden">
                    {batches.map((batch) => {
                        const state = expiryStatus(batch.expires_on);
                        return (
                            <article key={batch.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                                <h4 className="break-words font-semibold">{batch.product_name}</h4>
                                <p className="mt-1 font-mono text-xs text-[var(--pos-muted)]">{batch.sku}</p>
                                <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                    <div>
                                        <dt className="text-xs text-[var(--pos-muted)]">Nomor batch</dt>
                                        <dd className="mt-0.5 break-words font-mono">{batch.batch_number || '—'}</dd>
                                    </div>
                                    <div className="text-right">
                                        <dt className="text-xs text-[var(--pos-muted)]">Kuantitas</dt>
                                        <dd className="mt-0.5 font-semibold tabular-nums">
                                            {Number(batch.quantity).toLocaleString('id-ID')}
                                        </dd>
                                    </div>
                                    <div className="col-span-2">
                                        <dt className="text-xs text-[var(--pos-muted)]">Kedaluwarsa</dt>
                                        <dd className="mt-0.5">
                                            {formatDateOnly(batch.expires_on)}{' '}
                                            <span className={`ml-1 text-xs font-medium ${state.tone}`}>
                                                {state.label}
                                            </span>
                                        </dd>
                                    </div>
                                </dl>
                            </article>
                        );
                    })}
                    {batches.length === 0 && (
                        <p className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-8 text-center text-sm text-[var(--pos-secondary)]">
                            Belum ada batch aktif untuk produk yang melacak kedaluwarsa.
                        </p>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[640px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Produk / SKU</th>
                                <th className="px-4 py-3">Nomor batch</th>
                                <th className="px-4 py-3">Kedaluwarsa</th>
                                <th className="px-5 py-3 text-right">Kuantitas</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {batches.map((batch) => {
                                const state = expiryStatus(batch.expires_on);
                                return (
                                    <tr key={batch.id}>
                                        <td className="px-5 py-3">
                                            <p className="font-semibold">{batch.product_name}</p>
                                            <p className="font-mono text-xs text-[var(--pos-muted)]">{batch.sku}</p>
                                        </td>
                                        <td className="px-4 py-3 font-mono">{batch.batch_number || '—'}</td>
                                        <td className="px-4 py-3">
                                            <span>{formatDateOnly(batch.expires_on)}</span>
                                            <span className={`ml-2 text-xs font-medium ${state.tone}`}>
                                                {state.label}
                                            </span>
                                        </td>
                                        <td className="px-5 py-3 text-right font-semibold tabular-nums">
                                            {Number(batch.quantity).toLocaleString('id-ID')}
                                        </td>
                                    </tr>
                                );
                            })}
                            {batches.length === 0 && (
                                <tr>
                                    <td
                                        colSpan={4}
                                        className="px-5 py-10 text-center text-sm text-[var(--pos-secondary)]"
                                    >
                                        Belum ada batch aktif untuk produk yang melacak kedaluwarsa.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
            <section className="mt-6 overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Ledger pergerakan terbaru</h3>
                </div>
                <div className="grid gap-3 p-3 sm:hidden">
                    {movements.map((movement) => (
                        <article key={movement.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <h4 className="break-words font-semibold">
                                {byProduct.get(movement.product_id)?.name ?? 'Produk diarsipkan'}
                            </h4>
                            <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                {new Date(movement.created_at).toLocaleString('id-ID')}
                            </p>
                            <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Jenis</dt>
                                    <dd className="mt-0.5">{movement.kind.replaceAll('_', ' ')}</dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Perubahan</dt>
                                    <dd className="mt-0.5 tabular-nums">
                                        {Number(movement.quantity_change).toLocaleString('id-ID')}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Saldo sesudah</dt>
                                    <dd className="mt-0.5 tabular-nums">
                                        {Number(movement.quantity_after).toLocaleString('id-ID')}
                                    </dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Alasan</dt>
                                    <dd className="mt-0.5 break-words">{movement.reason ?? '—'}</dd>
                                </div>
                            </dl>
                        </article>
                    ))}
                    {movements.length === 0 && (
                        <p className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-8 text-center text-sm text-[var(--pos-secondary)]">
                            Belum ada pergerakan stok.
                        </p>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[640px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Waktu / produk</th>
                                <th className="px-4 py-3">Jenis</th>
                                <th className="px-4 py-3 text-right">Perubahan</th>
                                <th className="px-4 py-3 text-right">Saldo</th>
                                <th className="px-5 py-3">Alasan</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {movements.map((movement) => (
                                <tr key={movement.id}>
                                    <td className="px-5 py-3">
                                        <p className="font-semibold">
                                            {byProduct.get(movement.product_id)?.name ?? 'Produk diarsipkan'}
                                        </p>
                                        <p className="text-xs text-[var(--pos-muted)]">
                                            {new Date(movement.created_at).toLocaleString('id-ID')}
                                        </p>
                                    </td>
                                    <td className="px-4 py-3">{movement.kind.replaceAll('_', ' ')}</td>
                                    <td className="px-4 py-3 text-right tabular-nums">
                                        {Number(movement.quantity_change).toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums">
                                        {Number(movement.quantity_after).toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-5 py-3 text-[var(--pos-secondary)]">{movement.reason ?? '—'}</td>
                                </tr>
                            ))}
                            {movements.length === 0 && (
                                <tr>
                                    <td
                                        colSpan={5}
                                        className="px-5 py-10 text-center text-sm text-[var(--pos-secondary)]"
                                    >
                                        Belum ada pergerakan stok.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
        </AppLayout>
    );
}

function formatDateOnly(value: string | null) {
    if (!value) return '—';
    const [year, month, day] = value.slice(0, 10).split('-').map(Number);
    return new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeZone: 'UTC' }).format(
        new Date(Date.UTC(year, month - 1, day, 12)),
    );
}

function expiryStatus(value: string | null) {
    if (!value) return { label: 'Tanggal tidak tersedia', tone: 'text-[var(--pos-secondary)]' };
    const dateKey = value.slice(0, 10);
    const todayKey = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta' }).format(new Date());
    const days = (Date.parse(`${dateKey}T00:00:00Z`) - Date.parse(`${todayKey}T00:00:00Z`)) / 86_400_000;
    if (days < 0) return { label: 'Kedaluwarsa', tone: 'text-red-700' };
    if (days <= 30) return { label: 'Segera', tone: 'text-amber-800' };
    return { label: 'Aman', tone: 'text-[var(--pos-secondary)]' };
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
