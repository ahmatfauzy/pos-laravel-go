import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';

type Outlet = {
    id: number;
    code: string;
    name: string;
    phone: string | null;
    address: string | null;
    is_active: boolean;
};
type Props = { outlets: Outlet[]; activeOutletID: number; canManage: boolean; errors: Record<string, string[]> };
type FormData = { code: string; name: string; phone: string; address: string; is_active: boolean };
const blank: FormData = { code: '', name: '', phone: '', address: '', is_active: true };

export default function OutletsIndex() {
    const { outlets, activeOutletID, canManage, errors } = usePage<Props>().props;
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
        const data = { ...form.data, phone: form.data.phone || null, address: form.data.address || null };
        const done = () => {
            closeSheet();
        };
        if (editing) router.put(`/outlets/${editing}`, data, { onSuccess: done });
        else form.post('/outlets', { onSuccess: done });
    }

    function edit(outlet: Outlet) {
        setEditing(outlet.id);
        form.setData({
            code: outlet.code,
            name: outlet.name,
            phone: outlet.phone ?? '',
            address: outlet.address ?? '',
            is_active: outlet.is_active,
        });
        setSheetOpen(true);
    }

    return (
        <AppLayout title="Outlet">
            <Head title="Outlet" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Outlet</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Kelola lokasi operasional dalam satu bisnis. Outlet aktif tersedia di pemilih outlet.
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
                        Tambah outlet
                    </button>
                )}
            </div>
            {canManage && (
                <SideSheet
                    open={sheetOpen}
                    onClose={closeSheet}
                    title={editing ? 'Ubah outlet' : 'Tambah outlet'}
                    description="Kode outlet harus unik di dalam bisnis."
                >
                    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
                        <Field label="Kode outlet" error={errors.code?.[0] || form.errors.code}>
                            <input
                                className="pos-input uppercase"
                                value={form.data.code}
                                onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                                maxLength={32}
                                required
                            />
                        </Field>
                        <Field label="Nama outlet" error={errors.name?.[0] || form.errors.name}>
                            <input
                                className="pos-input"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                maxLength={255}
                                required
                            />
                        </Field>
                        <Field label="Telepon" error={errors.phone?.[0] || form.errors.phone}>
                            <input
                                className="pos-input"
                                type="tel"
                                value={form.data.phone}
                                onChange={(event) => form.setData('phone', event.target.value)}
                                maxLength={32}
                            />
                        </Field>
                        <Field label="Alamat" error={errors.address?.[0] || form.errors.address}>
                            <input
                                className="pos-input"
                                value={form.data.address}
                                onChange={(event) => form.setData('address', event.target.value)}
                                maxLength={2000}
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
                                Outlet aktif
                            </label>
                        )}
                        <div className="flex justify-end sm:col-span-2">
                            <button disabled={form.processing} className="pos-button w-full">
                                {form.processing ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Tambah outlet'}
                            </button>
                        </div>
                    </form>
                </SideSheet>
            )}
            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="grid gap-3 p-3 sm:hidden">
                    {outlets.map((outlet) => (
                        <article key={outlet.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex items-start justify-between gap-3">
                                <div className="min-w-0">
                                    <p className="font-mono text-xs text-[var(--pos-muted)]">{outlet.code}</p>
                                    <h3 className="mt-1 break-words font-semibold">{outlet.name}</h3>
                                    {outlet.id === activeOutletID && (
                                        <p className="mt-0.5 text-xs text-[var(--pos-secondary)]">Outlet aktif</p>
                                    )}
                                </div>
                                <span
                                    className={`shrink-0 text-xs font-semibold ${outlet.is_active ? 'text-green-800' : 'text-[var(--pos-muted)]'}`}
                                >
                                    {outlet.is_active ? 'Aktif' : 'Nonaktif'}
                                </span>
                            </div>
                            <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Alamat</dt>
                                    <dd className="mt-0.5 break-words">{outlet.address || 'Belum diisi'}</dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Telepon</dt>
                                    <dd className="mt-0.5 break-words">{outlet.phone || '—'}</dd>
                                </div>
                            </dl>
                            {(canManage || (outlet.is_active && outlet.id !== activeOutletID)) && (
                                <div className="mt-3 flex flex-wrap gap-2 border-t border-[var(--pos-border)] pt-3">
                                    {canManage && (
                                        <button
                                            type="button"
                                            onClick={() => edit(outlet)}
                                            className="pos-button min-h-11"
                                        >
                                            {outlet.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                        </button>
                                    )}
                                    {outlet.is_active && outlet.id !== activeOutletID && (
                                        <button
                                            type="button"
                                            onClick={() => router.post('/outlet', { outlet_id: outlet.id })}
                                            className="pos-button-secondary min-h-11"
                                        >
                                            Pilih outlet
                                        </button>
                                    )}
                                </div>
                            )}
                        </article>
                    ))}
                    {outlets.length === 0 && (
                        <p className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-8 text-center text-sm text-[var(--pos-secondary)]">
                            Belum ada outlet.
                        </p>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[680px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Kode</th>
                                <th className="px-4 py-3">Outlet</th>
                                <th className="px-4 py-3">Kontak</th>
                                <th className="px-4 py-3">Status</th>
                                <th className="px-5 py-3 text-right">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {outlets.map((outlet) => (
                                <tr key={outlet.id} className="hover:bg-[var(--pos-page)]">
                                    <td className="px-5 py-4 font-mono text-xs">{outlet.code}</td>
                                    <td className="px-4 py-4">
                                        <p className="font-semibold">
                                            {outlet.name}
                                            {outlet.id === activeOutletID && (
                                                <span className="ml-2 text-xs font-normal text-[var(--pos-muted)]">
                                                    Outlet aktif
                                                </span>
                                            )}
                                        </p>
                                        <p className="mt-0.5 text-xs text-[var(--pos-secondary)]">
                                            {outlet.address || 'Alamat belum diisi'}
                                        </p>
                                    </td>
                                    <td className="px-4 py-4">{outlet.phone || '—'}</td>
                                    <td className="px-4 py-4">{outlet.is_active ? 'Aktif' : 'Nonaktif'}</td>
                                    <td className="px-5 py-4 text-right">
                                        {canManage && (
                                            <button
                                                type="button"
                                                onClick={() => edit(outlet)}
                                                className="min-h-9 rounded px-3 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)]"
                                            >
                                                {outlet.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                            </button>
                                        )}
                                        {outlet.is_active && outlet.id !== activeOutletID && (
                                            <button
                                                type="button"
                                                onClick={() => router.post('/outlet', { outlet_id: outlet.id })}
                                                className="min-h-9 rounded px-3 font-semibold hover:bg-[var(--pos-raised)]"
                                            >
                                                Pilih
                                            </button>
                                        )}
                                    </td>
                                </tr>
                            ))}
                            {outlets.length === 0 && (
                                <tr>
                                    <td colSpan={5} className="px-5 py-12 text-center text-[var(--pos-secondary)]">
                                        Belum ada outlet.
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
