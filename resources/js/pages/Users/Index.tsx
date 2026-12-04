import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';

type Outlet = { id: number; name: string };
type Role = { name: string; slug: string };
type User = {
    id: number;
    name: string;
    email: string;
    is_active: boolean;
    roles: string[];
    role_slug: string;
    outlets: string[];
    outlet_ids: number[];
};
type Page<T> = { data: T[]; links: { url: string | null; label: string; active: boolean }[]; total: number };
type Props = {
    users: Page<User>;
    outlets: Outlet[];
    roles: Role[];
    canManage: boolean;
    errors: Record<string, string[]>;
};
type FormData = {
    name: string;
    email: string;
    password: string;
    role_slug: string;
    outlet_ids: number[];
    is_active: boolean;
};
const blank: FormData = { name: '', email: '', password: '', role_slug: '', outlet_ids: [], is_active: true };

export default function UsersIndex() {
    const { users, outlets, roles, canManage, errors } = usePage<Props>().props;
    const [editing, setEditing] = useState<number | null>(null);
    const [sheetOpen, setSheetOpen] = useState(false);
    const form = useForm<FormData>({ ...blank, role_slug: roles[0]?.slug ?? '' });

    function closeSheet() {
        setSheetOpen(false);
        setEditing(null);
        form.reset();
        form.setData('role_slug', roles[0]?.slug ?? '');
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        const done = () => {
            closeSheet();
        };
        if (editing) router.put(`/users/${editing}`, form.data, { onSuccess: done });
        else form.post('/users', { onSuccess: done });
    }

    function edit(user: User) {
        setEditing(user.id);
        form.setData({
            name: user.name,
            email: user.email,
            password: '',
            role_slug: user.role_slug,
            outlet_ids: user.outlet_ids,
            is_active: user.is_active,
        });
        setSheetOpen(true);
    }

    return (
        <AppLayout title="Pengguna">
            <Head title="Pengguna" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Pengguna</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Akun dibatasi pada outlet terpilih dan izin yang diberikan melalui rolenya.
                    </p>
                </div>
                {canManage && (
                    <button
                        type="button"
                        disabled={outlets.length === 0 || roles.length === 0}
                        onClick={() => {
                            setEditing(null);
                            form.reset();
                            form.setData('role_slug', roles[0]?.slug ?? '');
                            setSheetOpen(true);
                        }}
                        className="pos-button"
                    >
                        Tambah pengguna
                    </button>
                )}
            </div>
            {canManage && (
                <SideSheet
                    open={sheetOpen}
                    onClose={closeSheet}
                    title={editing ? 'Ubah pengguna' : 'Tambah pengguna'}
                    description="Password baru minimal 12 karakter. Saat mengubah akun, kosongkan password untuk mempertahankan password saat ini."
                >
                    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
                        <Field label="Nama" error={errors.name?.[0] || form.errors.name}>
                            <input
                                className="pos-input"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                maxLength={255}
                                required
                            />
                        </Field>
                        <Field label="Email" error={errors.email?.[0] || form.errors.email}>
                            <input
                                className="pos-input"
                                type="email"
                                value={form.data.email}
                                onChange={(event) => form.setData('email', event.target.value)}
                                maxLength={255}
                                required
                            />
                        </Field>
                        <Field
                            label={editing ? 'Password baru (opsional)' : 'Password awal'}
                            error={errors.password?.[0] || form.errors.password}
                        >
                            <input
                                className="pos-input"
                                type="password"
                                value={form.data.password}
                                onChange={(event) => form.setData('password', event.target.value)}
                                minLength={12}
                                autoComplete="new-password"
                                required={!editing}
                            />
                        </Field>
                        <Field label="Role" error={errors.role_slug?.[0] || form.errors.role_slug}>
                            <select
                                className="pos-input"
                                value={form.data.role_slug}
                                onChange={(event) => form.setData('role_slug', event.target.value)}
                                required
                            >
                                <option value="">Pilih role</option>
                                {roles.map((role) => (
                                    <option key={role.slug} value={role.slug}>
                                        {role.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <fieldset className="sm:col-span-2">
                            <legend className="text-sm font-semibold">Akses outlet</legend>
                            <div className="mt-2 flex flex-wrap gap-x-5 gap-y-2">
                                {outlets.map((outlet) => (
                                    <label key={outlet.id} className="flex min-h-9 items-center gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            checked={form.data.outlet_ids.includes(outlet.id)}
                                            onChange={(event) =>
                                                form.setData(
                                                    'outlet_ids',
                                                    event.target.checked
                                                        ? [...form.data.outlet_ids, outlet.id]
                                                        : form.data.outlet_ids.filter((id) => id !== outlet.id),
                                                )
                                            }
                                            className="size-4 accent-[var(--pos-primary)]"
                                        />
                                        {outlet.name}
                                    </label>
                                ))}
                            </div>
                            {(errors.outlet_ids?.[0] || form.errors.outlet_ids) && (
                                <p role="alert" className="mt-1 text-xs text-red-700">
                                    {errors.outlet_ids?.[0] || form.errors.outlet_ids}
                                </p>
                            )}
                        </fieldset>
                        {editing && (
                            <label className="flex items-center gap-2 text-sm sm:col-span-2">
                                <input
                                    type="checkbox"
                                    checked={form.data.is_active}
                                    onChange={(event) => form.setData('is_active', event.target.checked)}
                                    className="size-4 accent-[var(--pos-primary)]"
                                />
                                Akun aktif
                            </label>
                        )}
                        <div className="flex justify-end sm:col-span-2">
                            <button
                                disabled={form.processing || outlets.length === 0 || roles.length === 0}
                                className="pos-button min-w-44"
                            >
                                {form.processing ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Buat akun'}
                            </button>
                        </div>
                    </form>
                </SideSheet>
            )}
            <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[780px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Pengguna</th>
                                <th className="px-4 py-3">Role</th>
                                <th className="px-4 py-3">Outlet</th>
                                <th className="px-4 py-3">Status</th>
                                {canManage && <th className="px-5 py-3 text-right">Aksi</th>}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {users.data.map((user) => (
                                <tr key={user.id} className="hover:bg-[var(--pos-page)]">
                                    <td className="px-5 py-4">
                                        <p className="font-semibold">{user.name}</p>
                                        <p className="text-xs text-[var(--pos-secondary)]">{user.email}</p>
                                    </td>
                                    <td className="px-4 py-4">{user.roles.join(', ') || '—'}</td>
                                    <td className="px-4 py-4">{user.outlets.join(', ') || '—'}</td>
                                    <td className="px-4 py-4">{user.is_active ? 'Aktif' : 'Nonaktif'}</td>
                                    {canManage && (
                                        <td className="px-5 py-4 text-right">
                                            <button
                                                type="button"
                                                onClick={() => edit(user)}
                                                className="min-h-9 rounded px-3 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)]"
                                            >
                                                {user.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                            </button>
                                        </td>
                                    )}
                                </tr>
                            ))}
                            {users.data.length === 0 && (
                                <tr>
                                    <td
                                        colSpan={canManage ? 5 : 4}
                                        className="px-5 py-12 text-center text-[var(--pos-secondary)]"
                                    >
                                        Belum ada pengguna pada outlet yang dapat Anda kelola.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {users.links.length > 3 && (
                    <nav
                        aria-label="Halaman pengguna"
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] px-4 py-3"
                    >
                        {users.links.map((link, index) => (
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
