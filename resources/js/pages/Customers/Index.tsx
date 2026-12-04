import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';

type Customer = {
    id: number;
    name: string;
    email: string | null;
    phone: string | null;
    membership_number: string | null;
    loyalty_points: number;
    is_active: boolean;
    transaction_count: number;
    total_spent: number;
    average_spent: number;
    segment: 'prospect' | 'new' | 'returning';
};
type Page<T> = { data: T[]; links: { url: string | null; label: string; active: boolean }[]; total: number };
type Props = { customers: Page<Customer>; search: string; canManage: boolean; errors: Record<string, string[]> };
type FormData = { name: string; email: string; phone: string; membership_number: string; is_active: boolean };
const blank: FormData = { name: '', email: '', phone: '', membership_number: '', is_active: true };
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function CustomersIndex() {
    const { customers, search, canManage, errors } = usePage<Props>().props;
    const [term, setTerm] = useState(search);
    const [editing, setEditing] = useState<number | null>(null);
    const [sheetOpen, setSheetOpen] = useState(false);
    const form = useForm<FormData>(blank);

    function closeSheet() {
        setSheetOpen(false);
        setEditing(null);
        form.reset();
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        const data = {
            ...form.data,
            email: form.data.email || null,
            phone: form.data.phone || null,
            membership_number: form.data.membership_number || null,
        };
        const done = () => {
            closeSheet();
        };
        if (editing) router.put(`/customers/${editing}`, data, { onSuccess: done });
        else form.post('/customers', { onSuccess: done });
    }

    function edit(customer: Customer) {
        setEditing(customer.id);
        form.setData({
            name: customer.name,
            email: customer.email ?? '',
            phone: customer.phone ?? '',
            membership_number: customer.membership_number ?? '',
            is_active: customer.is_active,
        });
        setSheetOpen(true);
    }

    return (
        <AppLayout title="Pelanggan">
            <Head title="Pelanggan" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Pelanggan</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Kontak pelanggan dan saldo poin tersimpan pada setiap bisnis.
                    </p>
                </div>
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        router.get('/customers', { q: term });
                    }}
                    className="flex gap-2"
                >
                    <label className="sr-only" htmlFor="customer-search">
                        Cari pelanggan
                    </label>
                    <input
                        id="customer-search"
                        className="pos-input min-h-10 w-full sm:w-64"
                        value={term}
                        onChange={(event) => setTerm(event.target.value)}
                        placeholder="Nama, telepon, atau member"
                    />
                    <button className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 text-sm font-semibold hover:bg-[var(--pos-raised)]">
                        Cari
                    </button>
                </form>
                {canManage && (
                    <button
                        type="button"
                        onClick={() => {
                            setEditing(null);
                            form.reset();
                            setSheetOpen(true);
                        }}
                        className="pos-button shrink-0"
                    >
                        Tambah pelanggan
                    </button>
                )}
            </div>
            {canManage && (
                <SideSheet
                    open={sheetOpen}
                    onClose={closeSheet}
                    title={editing ? 'Ubah data pelanggan' : 'Tambah pelanggan'}
                    description="Saldo poin hanya berubah melalui transaksi loyalti yang tercatat."
                >
                    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
                        <Field label="Nama pelanggan" error={errors.name?.[0] || form.errors.name}>
                            <input
                                className="pos-input"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                required
                                maxLength={255}
                            />
                        </Field>
                        <Field label="Nomor telepon" error={errors.phone?.[0] || form.errors.phone}>
                            <input
                                className="pos-input"
                                type="tel"
                                value={form.data.phone}
                                onChange={(event) => form.setData('phone', event.target.value)}
                                maxLength={32}
                            />
                        </Field>
                        <Field label="Email" error={errors.email?.[0] || form.errors.email}>
                            <input
                                className="pos-input"
                                type="email"
                                value={form.data.email}
                                onChange={(event) => form.setData('email', event.target.value)}
                                maxLength={255}
                            />
                        </Field>
                        <Field
                            label="Nomor member"
                            error={errors.membership_number?.[0] || form.errors.membership_number}
                        >
                            <input
                                className="pos-input"
                                value={form.data.membership_number}
                                onChange={(event) => form.setData('membership_number', event.target.value)}
                                maxLength={64}
                            />
                        </Field>
                        {editing && (
                            <label className="flex items-center gap-2 text-sm sm:col-span-2">
                                <input
                                    type="checkbox"
                                    checked={form.data.is_active}
                                    onChange={(event) => form.setData('is_active', event.target.checked)}
                                    className="size-4 accent-[var(--pos-primary)]"
                                />
                                Akun pelanggan aktif
                            </label>
                        )}
                        <div className="flex justify-end sm:col-span-2">
                            <button disabled={form.processing} className="pos-button min-w-44">
                                {form.processing ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Tambah pelanggan'}
                            </button>
                        </div>
                    </form>
                </SideSheet>
            )}
            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="grid gap-3 p-3 sm:hidden">
                    {customers.data.map((customer) => (
                        <article key={customer.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex items-start justify-between gap-3">
                                <div className="min-w-0">
                                    <h3 className="break-words font-semibold">{customer.name}</h3>
                                    <p className="mt-1 break-words text-sm text-[var(--pos-secondary)]">
                                        {customer.phone || 'Tanpa nomor telepon'}
                                    </p>
                                    {customer.email && (
                                        <p className="mt-0.5 break-all text-xs text-[var(--pos-muted)]">
                                            {customer.email}
                                        </p>
                                    )}
                                </div>
                                <span
                                    className={`shrink-0 text-xs font-semibold ${customer.is_active ? 'text-green-800' : 'text-[var(--pos-muted)]'}`}
                                >
                                    {customer.is_active ? 'Aktif' : 'Nonaktif'}
                                </span>
                            </div>
                            <dl className="mt-3 grid grid-cols-2 gap-x-4 gap-y-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Nomor member</dt>
                                    <dd className="mt-0.5 break-all font-mono text-xs">
                                        {customer.membership_number || '—'}
                                    </dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Segmen</dt>
                                    <dd className="mt-0.5">{segmentLabel(customer.segment)}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Transaksi</dt>
                                    <dd className="mt-0.5 tabular-nums">
                                        {customer.transaction_count.toLocaleString('id-ID')}
                                    </dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Poin</dt>
                                    <dd className="mt-0.5 tabular-nums">
                                        {customer.loyalty_points.toLocaleString('id-ID')}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Total belanja</dt>
                                    <dd className="mt-0.5 font-semibold tabular-nums">
                                        {money.format(customer.total_spent)}
                                    </dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Rata-rata transaksi</dt>
                                    <dd className="mt-0.5 tabular-nums">{money.format(customer.average_spent)}</dd>
                                </div>
                            </dl>
                            <div className="mt-3 flex flex-wrap gap-2 border-t border-[var(--pos-border)] pt-3">
                                <Link
                                    href={`/customers/${customer.id}/loyalty`}
                                    className="pos-button-secondary min-h-11"
                                >
                                    Riwayat poin
                                </Link>
                                {canManage && (
                                    <button
                                        type="button"
                                        onClick={() => edit(customer)}
                                        className="pos-button min-h-11"
                                    >
                                        {customer.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                    </button>
                                )}
                                {canManage && customer.is_active && (
                                    <button
                                        type="button"
                                        onClick={() => {
                                            if (
                                                window.confirm(
                                                    `Nonaktifkan ${customer.name}? Riwayat transaksinya tetap disimpan.`,
                                                )
                                            )
                                                router.delete(`/customers/${customer.id}`);
                                        }}
                                        className="min-h-11 rounded-lg px-3 font-semibold text-red-800 hover:bg-red-50"
                                    >
                                        Nonaktifkan
                                    </button>
                                )}
                            </div>
                        </article>
                    ))}
                    {customers.data.length === 0 && (
                        <div className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-10 text-center">
                            <p className="font-semibold">Belum ada pelanggan</p>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Tambahkan pelanggan, atau lanjutkan transaksi sebagai pelanggan umum.
                            </p>
                        </div>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[1100px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Pelanggan</th>
                                <th className="px-4 py-3">Kontak</th>
                                <th className="px-4 py-3">Nomor member</th>
                                <th className="px-4 py-3 text-right">Transaksi</th>
                                <th className="px-4 py-3">Segmen</th>
                                <th className="px-4 py-3 text-right">Total belanja</th>
                                <th className="px-4 py-3 text-right">Rata-rata</th>
                                <th className="px-4 py-3 text-right">Poin</th>
                                <th className="px-4 py-3">Status</th>
                                <th className="px-4 py-3">Riwayat</th>
                                {canManage && <th className="px-5 py-3 text-right">Aksi</th>}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {customers.data.map((customer) => (
                                <tr key={customer.id} className="hover:bg-[var(--pos-page)]">
                                    <td className="px-5 py-4 font-semibold">{customer.name}</td>
                                    <td className="px-4 py-4">
                                        <p>{customer.phone || '—'}</p>
                                        <p className="text-xs text-[var(--pos-muted)]">{customer.email || ''}</p>
                                    </td>
                                    <td className="px-4 py-4 font-mono text-xs">{customer.membership_number || '—'}</td>
                                    <td className="px-4 py-4 text-right tabular-nums">
                                        {customer.transaction_count.toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-4 py-4 text-[var(--pos-secondary)]">
                                        {segmentLabel(customer.segment)}
                                    </td>
                                    <td className="px-4 py-4 text-right tabular-nums">
                                        {money.format(customer.total_spent)}
                                    </td>
                                    <td className="px-4 py-4 text-right tabular-nums">
                                        {money.format(customer.average_spent)}
                                    </td>
                                    <td className="px-4 py-4 text-right tabular-nums">
                                        {customer.loyalty_points.toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-4 py-4">{customer.is_active ? 'Aktif' : 'Nonaktif'}</td>
                                    <td className="px-4 py-4">
                                        <Link
                                            href={`/customers/${customer.id}/loyalty`}
                                            className="font-semibold text-[var(--pos-primary)] hover:underline"
                                        >
                                            Riwayat poin
                                        </Link>
                                    </td>
                                    {canManage && (
                                        <td className="px-5 py-4 text-right">
                                            <button
                                                type="button"
                                                onClick={() => edit(customer)}
                                                className="min-h-9 rounded px-2 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)]"
                                            >
                                                {customer.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                            </button>
                                            {customer.is_active && (
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        if (
                                                            window.confirm(
                                                                `Nonaktifkan ${customer.name}? Riwayat transaksinya tetap disimpan.`,
                                                            )
                                                        )
                                                            router.delete(`/customers/${customer.id}`);
                                                    }}
                                                    className="min-h-9 rounded px-2 font-semibold text-red-800 hover:bg-red-50"
                                                >
                                                    Nonaktifkan
                                                </button>
                                            )}
                                        </td>
                                    )}
                                </tr>
                            ))}
                            {customers.data.length === 0 && (
                                <tr>
                                    <td colSpan={canManage ? 11 : 10} className="px-5 py-14 text-center">
                                        <p className="font-semibold">Belum ada pelanggan</p>
                                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                            Tambahkan pelanggan, atau lanjutkan transaksi sebagai pelanggan umum.
                                        </p>
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {customers.links.length > 3 && (
                    <nav
                        aria-label="Halaman pelanggan"
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] px-4 py-3"
                    >
                        {customers.links.map((link, index) => (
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

function segmentLabel(segment: Customer['segment']) {
    return { prospect: 'Belum bertransaksi', new: 'Pelanggan baru', returning: 'Pelanggan berulang' }[segment];
}

function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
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
