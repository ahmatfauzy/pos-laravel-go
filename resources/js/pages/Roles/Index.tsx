import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';

type Permission = { id: number; name: string; key: string; description: string | null };
type Role = {
    id: number;
    name: string;
    slug: string;
    description: string | null;
    is_system: boolean;
    permission_ids: number[];
    user_count: number;
};
type Props = { roles: Role[]; permissions: Permission[]; errors: Record<string, string[]> };
type FormData = { name: string; slug: string; description: string; permission_ids: number[] };
const blank: FormData = { name: '', slug: '', description: '', permission_ids: [] };
const permissionGroups: Record<string, string> = {
    dashboard: 'Ringkasan',
    pos: 'Kasir',
    sales: 'Penjualan',
    products: 'Produk',
    categories: 'Kategori',
    inventory: 'Persediaan',
    purchasing: 'Pembelian',
    suppliers: 'Supplier',
    customers: 'Pelanggan',
    promotions: 'Promosi',
    shifts: 'Shift kasir',
    cash: 'Kas',
    expenses: 'Pengeluaran',
    outlets: 'Outlet',
    users: 'Pengguna',
    roles: 'Role dan izin',
    reports: 'Laporan',
    settings: 'Pengaturan',
    audit: 'Audit log',
};

export default function RolesIndex() {
    const { roles, permissions, errors } = usePage<Props>().props;
    const [sheetOpen, setSheetOpen] = useState(false);
    const [editing, setEditing] = useState<Role | null>(null);
    const form = useForm<FormData>(blank);
    const groupedPermissions = permissions.reduce<Record<string, Permission[]>>((groups, permission) => {
        const key = permission.key.split('.')[0];
        (groups[key] ??= []).push(permission);
        return groups;
    }, {});

    function closeSheet() {
        setSheetOpen(false);
        setEditing(null);
        form.reset();
        form.clearErrors();
    }

    function create() {
        setEditing(null);
        form.setData(blank);
        form.clearErrors();
        setSheetOpen(true);
    }

    function edit(role: Role) {
        setEditing(role);
        form.setData({
            name: role.name,
            slug: role.slug,
            description: role.description ?? '',
            permission_ids: role.permission_ids,
        });
        form.clearErrors();
        setSheetOpen(true);
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const options = { onSuccess: closeSheet };
        if (editing) form.put(`/roles/${editing.id}`, options);
        else form.post('/roles', options);
    }

    function togglePermission(permissionID: number, checked: boolean) {
        const current = form.data.permission_ids;
        form.setData(
            'permission_ids',
            checked ? [...new Set([...current, permissionID])] : current.filter((id) => id !== permissionID),
        );
    }

    return (
        <AppLayout title="Role dan izin">
            <Head title="Role dan izin" />
            <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h2 className="font-display text-2xl font-semibold tracking-[-0.025em]">Role dan izin</h2>
                    <p className="mt-1 max-w-[65ch] text-sm leading-6 text-[var(--pos-secondary)]">
                        Atur akses berdasarkan tugas tim. Izin diperiksa kembali oleh server pada setiap tindakan.
                    </p>
                </div>
                <button type="button" onClick={create} className="pos-button shrink-0">
                    Tambah role
                </button>
            </div>

            <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Daftar role</h3>
                    <p className="text-sm text-[var(--pos-secondary)]">{roles.length.toLocaleString('id-ID')} role</p>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[700px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Role</th>
                                <th className="px-4 py-3">Izin</th>
                                <th className="px-4 py-3 text-right">Pengguna</th>
                                <th className="px-5 py-3 text-right">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {roles.map((role) => (
                                <tr key={role.id} className="align-top">
                                    <td className="px-5 py-4">
                                        <p className="font-semibold">{role.name}</p>
                                        <p className="mt-0.5 font-mono text-xs text-[var(--pos-muted)]">{role.slug}</p>
                                        {role.description && (
                                            <p className="mt-2 max-w-[48ch] text-xs leading-5 text-[var(--pos-secondary)]">
                                                {role.description}
                                            </p>
                                        )}
                                        {role.is_system && (
                                            <span className="mt-2 inline-block text-xs text-[var(--pos-muted)]">
                                                Role bawaan · terkunci
                                            </span>
                                        )}
                                    </td>
                                    <td className="px-4 py-4 text-[var(--pos-secondary)]">
                                        {role.permission_ids.length.toLocaleString('id-ID')} izin
                                    </td>
                                    <td className="px-4 py-4 text-right tabular-nums">
                                        {role.user_count.toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-5 py-4 text-right">
                                        {!role.is_system && (
                                            <div className="inline-flex flex-wrap justify-end gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() => edit(role)}
                                                    className="min-h-9 rounded-lg px-3 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                                                >
                                                    Ubah izin
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        if (
                                                            window.confirm(
                                                                `Hapus role ${role.name}? Role hanya bisa dihapus jika belum dipakai pengguna.`,
                                                            )
                                                        )
                                                            router.delete(`/roles/${role.id}`);
                                                    }}
                                                    className="min-h-9 rounded-lg px-3 font-semibold text-red-800 hover:bg-red-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-700"
                                                >
                                                    Hapus
                                                </button>
                                            </div>
                                        )}
                                    </td>
                                </tr>
                            ))}
                            {roles.length === 0 && (
                                <tr>
                                    <td colSpan={4} className="px-5 py-14 text-center text-[var(--pos-secondary)]">
                                        Belum ada role.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>

            <SideSheet
                open={sheetOpen}
                onClose={closeSheet}
                title={editing ? 'Ubah role' : 'Tambah role'}
                description="Role bawaan seperti Owner, Admin, Manager, Kasir, dan Staf Gudang tetap terkunci."
            >
                <form onSubmit={submit} className="space-y-6">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="Nama role" error={errors.name?.[0] || form.errors.name}>
                            <input
                                className="pos-input"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                maxLength={120}
                                required
                            />
                        </Field>
                        <Field label="Slug" error={errors.slug?.[0] || form.errors.slug}>
                            <input
                                className="pos-input font-mono"
                                value={form.data.slug}
                                onChange={(event) =>
                                    form.setData('slug', event.target.value.toLowerCase().replaceAll(' ', '-'))
                                }
                                maxLength={80}
                                pattern="[a-z0-9]+(-[a-z0-9]+)*"
                                required
                            />
                        </Field>
                        <Field label="Deskripsi (opsional)" error={errors.description?.[0] || form.errors.description}>
                            <textarea
                                className="pos-input min-h-20 resize-y"
                                value={form.data.description}
                                onChange={(event) => form.setData('description', event.target.value)}
                                maxLength={500}
                            />
                        </Field>
                    </div>

                    <fieldset className="border-t border-[var(--pos-border)] pt-5">
                        <legend className="font-semibold">Izin akses</legend>
                        <p className="mt-1 text-sm leading-5 text-[var(--pos-secondary)]">
                            Pilih hanya izin yang dibutuhkan role ini. Perubahan langsung berlaku pada pemeriksaan
                            server.
                        </p>
                        {form.errors.permission_ids && (
                            <p role="alert" className="mt-2 text-sm text-red-800">
                                {form.errors.permission_ids}
                            </p>
                        )}
                        <div className="mt-4 space-y-5">
                            {Object.entries(groupedPermissions).map(([group, grouped]) => (
                                <div key={group}>
                                    <h4 className="text-sm font-semibold">{permissionGroups[group] ?? group}</h4>
                                    <div className="mt-2 grid gap-x-4 gap-y-2 sm:grid-cols-2">
                                        {grouped.map((permission) => (
                                            <label
                                                key={permission.id}
                                                className="flex min-h-10 items-start gap-2.5 rounded-lg px-2 py-2 text-sm hover:bg-[var(--pos-raised)]"
                                            >
                                                <input
                                                    type="checkbox"
                                                    checked={form.data.permission_ids.includes(permission.id)}
                                                    onChange={(event) =>
                                                        togglePermission(permission.id, event.target.checked)
                                                    }
                                                    className="mt-0.5 size-4 shrink-0 accent-[var(--pos-primary)]"
                                                />
                                                <span className="min-w-0">
                                                    <span className="block font-medium">{permission.name}</span>
                                                    <span className="block break-all font-mono text-[11px] text-[var(--pos-muted)]">
                                                        {permission.key}
                                                    </span>
                                                </span>
                                            </label>
                                        ))}
                                    </div>
                                </div>
                            ))}
                        </div>
                    </fieldset>
                    <div className="sticky bottom-0 flex justify-end border-t border-[var(--pos-border)] bg-[var(--pos-surface)] py-4">
                        <button disabled={form.processing} className="pos-button min-w-40 disabled:opacity-60">
                            {form.processing ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Buat role'}
                        </button>
                    </div>
                </form>
            </SideSheet>
        </AppLayout>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="block text-sm font-semibold">
            {label}
            <div className="mt-1.5 font-normal">{children}</div>
            {error && (
                <span role="alert" className="mt-1 block text-xs font-normal text-red-800">
                    {error}
                </span>
            )}
        </label>
    );
}
