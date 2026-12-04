import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';

type Supplier = {
    id: number;
    name: string;
    contact_name: string | null;
    email: string | null;
    phone: string | null;
    address: string | null;
    payment_terms: string | null;
    is_active: boolean;
};
type Props = {
    suppliers: { data: Supplier[]; links: { url: string | null; label: string; active: boolean }[]; total: number };
    canManage: boolean;
    errors: Record<string, string[]>;
};
type FormData = {
    name: string;
    contact_name: string;
    email: string;
    phone: string;
    address: string;
    payment_terms: string;
    is_active: boolean;
};
const blank: FormData = {
    name: '',
    contact_name: '',
    email: '',
    phone: '',
    address: '',
    payment_terms: '',
    is_active: true,
};

export default function SuppliersIndex() {
    const { suppliers, canManage, errors } = usePage<Props>().props;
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
        const values = {
            ...form.data,
            contact_name: form.data.contact_name || null,
            email: form.data.email || null,
            phone: form.data.phone || null,
            address: form.data.address || null,
            payment_terms: form.data.payment_terms || null,
        };
        if (editing)
            router.put(`/suppliers/${editing}`, values, {
                onSuccess: closeSheet,
            });
        else form.post('/suppliers', { onSuccess: closeSheet });
    }
    function edit(supplier: Supplier) {
        setEditing(supplier.id);
        form.setData({
            name: supplier.name,
            contact_name: supplier.contact_name ?? '',
            email: supplier.email ?? '',
            phone: supplier.phone ?? '',
            address: supplier.address ?? '',
            payment_terms: supplier.payment_terms ?? '',
            is_active: supplier.is_active,
        });
        setSheetOpen(true);
    }
    return (
        <AppLayout title="Supplier">
            <Head title="Supplier" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Supplier</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Kontak pemasok yang dapat dipilih saat membuat purchase order.
                    </p>
                </div>
                {canManage && (
                    <button
                        type="button"
                        onClick={() => {
                            setEditing(null);
                            form.reset();
                            setSheetOpen(true);
                        }}
                        className="pos-button"
                    >
                        Tambah supplier
                    </button>
                )}
            </div>
            {canManage && (
                <SideSheet
                    open={sheetOpen}
                    onClose={closeSheet}
                    title={editing ? 'Ubah supplier' : 'Tambah supplier'}
                    description="Simpan detail kontak dan ketentuan pembayaran."
                >
                    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
                        <Field label="Nama perusahaan" error={errors.name?.[0] || form.errors.name}>
                            <input
                                className="pos-input"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                required
                                maxLength={255}
                            />
                        </Field>
                        <Field label="Nama kontak">
                            <input
                                className="pos-input"
                                value={form.data.contact_name}
                                onChange={(e) => form.setData('contact_name', e.target.value)}
                            />
                        </Field>
                        <Field label="Email" error={errors.email?.[0]}>
                            <input
                                className="pos-input"
                                type="email"
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                            />
                        </Field>
                        <Field label="Telepon">
                            <input
                                className="pos-input"
                                value={form.data.phone}
                                onChange={(e) => form.setData('phone', e.target.value)}
                            />
                        </Field>
                        <Field label="Ketentuan pembayaran">
                            <input
                                className="pos-input"
                                placeholder="Contoh: 14 hari"
                                value={form.data.payment_terms}
                                onChange={(e) => form.setData('payment_terms', e.target.value)}
                            />
                        </Field>
                        <Field label="Alamat">
                            <input
                                className="pos-input"
                                value={form.data.address}
                                onChange={(e) => form.setData('address', e.target.value)}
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
                                Supplier aktif
                            </label>
                        )}
                        <div className="flex items-center justify-end sm:col-span-2">
                            <button disabled={form.processing} className="pos-button w-full">
                                {form.processing ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Tambah supplier'}
                            </button>
                        </div>
                    </form>
                </SideSheet>
            )}
            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="grid gap-3 p-3 sm:hidden">
                    {suppliers.data.map((supplier) => (
                        <article key={supplier.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex items-start justify-between gap-3">
                                <div className="min-w-0">
                                    <h3 className="break-words font-semibold">{supplier.name}</h3>
                                    <p className="mt-1 break-words text-sm text-[var(--pos-secondary)]">
                                        {supplier.address || 'Alamat belum dicatat'}
                                    </p>
                                </div>
                                <span
                                    className={`shrink-0 text-xs font-semibold ${supplier.is_active ? 'text-green-800' : 'text-[var(--pos-muted)]'}`}
                                >
                                    {supplier.is_active ? 'Aktif' : 'Nonaktif'}
                                </span>
                            </div>
                            <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Kontak</dt>
                                    <dd className="mt-0.5 break-words">{supplier.contact_name || '—'}</dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Telepon / email</dt>
                                    <dd className="mt-0.5 break-all">
                                        {supplier.phone || supplier.email || 'Belum dicatat'}
                                    </dd>
                                </div>
                                <div className="col-span-2">
                                    <dt className="text-xs text-[var(--pos-muted)]">Ketentuan pembayaran</dt>
                                    <dd className="mt-0.5 break-words">{supplier.payment_terms || '—'}</dd>
                                </div>
                            </dl>
                            {canManage && (
                                <div className="mt-3 flex flex-wrap gap-2 border-t border-[var(--pos-border)] pt-3">
                                    <button
                                        type="button"
                                        onClick={() => edit(supplier)}
                                        className="pos-button min-h-11"
                                    >
                                        {supplier.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                    </button>
                                    {supplier.is_active && (
                                        <button
                                            type="button"
                                            onClick={() => {
                                                if (window.confirm(`Nonaktifkan ${supplier.name}?`))
                                                    router.delete(`/suppliers/${supplier.id}`);
                                            }}
                                            className="min-h-11 rounded-lg px-3 font-semibold text-red-800 hover:bg-red-50"
                                        >
                                            Nonaktifkan
                                        </button>
                                    )}
                                </div>
                            )}
                        </article>
                    ))}
                    {suppliers.data.length === 0 && (
                        <div className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-10 text-center">
                            <p className="font-semibold">Belum ada supplier</p>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Tambahkan kontak supplier sebelum membuat purchase order.
                            </p>
                        </div>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[680px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Perusahaan</th>
                                <th className="px-4 py-3">Kontak</th>
                                <th className="px-4 py-3">Ketentuan</th>
                                <th className="px-4 py-3">Status</th>
                                {canManage && <th className="px-5 py-3 text-right">Aksi</th>}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {suppliers.data.map((supplier) => (
                                <tr key={supplier.id}>
                                    <td className="px-5 py-4">
                                        <p className="font-semibold">{supplier.name}</p>
                                        <p className="mt-0.5 text-xs text-[var(--pos-muted)]">
                                            {supplier.address || 'Alamat belum dicatat'}
                                        </p>
                                    </td>
                                    <td className="px-4 py-4">
                                        <p>{supplier.contact_name || '—'}</p>
                                        <p className="text-xs text-[var(--pos-muted)]">
                                            {supplier.phone || supplier.email || 'Kontak belum dicatat'}
                                        </p>
                                    </td>
                                    <td className="px-4 py-4">{supplier.payment_terms || '—'}</td>
                                    <td className="px-4 py-4">{supplier.is_active ? 'Aktif' : 'Nonaktif'}</td>
                                    {canManage && (
                                        <td className="px-5 py-4 text-right">
                                            <button
                                                onClick={() => edit(supplier)}
                                                className="rounded px-2 py-1.5 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)]"
                                            >
                                                {supplier.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                            </button>
                                            {supplier.is_active && (
                                                <button
                                                    onClick={() => {
                                                        if (window.confirm(`Nonaktifkan ${supplier.name}?`))
                                                            router.delete(`/suppliers/${supplier.id}`);
                                                    }}
                                                    className="rounded px-2 py-1.5 font-semibold text-red-800 hover:bg-red-50"
                                                >
                                                    Nonaktifkan
                                                </button>
                                            )}
                                        </td>
                                    )}
                                </tr>
                            ))}
                            {suppliers.data.length === 0 && (
                                <tr>
                                    <td colSpan={canManage ? 5 : 4} className="px-5 py-14 text-center">
                                        <p className="font-semibold">Belum ada supplier</p>
                                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                            Tambahkan kontak supplier sebelum membuat purchase order.
                                        </p>
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {suppliers.links.length > 3 && (
                    <nav
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] p-3"
                        aria-label="Halaman supplier"
                    >
                        {suppliers.links.map((link, index) => (
                            <button
                                key={index}
                                disabled={!link.url || link.active}
                                onClick={() => link.url && router.get(link.url)}
                                className={`min-h-9 min-w-9 rounded px-3 text-sm ${link.active ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'hover:bg-[var(--pos-raised)]'}`}
                                dangerouslySetInnerHTML={{ __html: link.label }}
                            />
                        ))}
                    </nav>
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
