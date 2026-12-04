import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';

type Category = { id: number; name: string; is_active: boolean };
type Props = {
    categories: { data: Category[]; links: { url: string | null; label: string; active: boolean }[]; total: number };
    canManage: boolean;
    errors: Record<string, string[]>;
};

export default function CategoriesIndex() {
    const { categories, canManage, errors } = usePage<Props>().props;
    const [editing, setEditing] = useState<number | null>(null);
    const [sheetOpen, setSheetOpen] = useState(false);
    const form = useForm({ name: '', is_active: true });

    function closeSheet() {
        setSheetOpen(false);
        setEditing(null);
        form.reset();
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        const done = () => {
            closeSheet();
        };
        if (editing) router.put(`/categories/${editing}`, form.data, { onSuccess: done });
        else form.post('/categories', { onSuccess: done });
    }

    return (
        <AppLayout title="Kategori produk">
            <Head title="Kategori produk" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Kategori produk</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Kelompok kategori digunakan untuk menyaring katalog kasir.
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
                        Tambah kategori
                    </button>
                )}
            </div>
            {canManage && (
                <SideSheet
                    open={sheetOpen}
                    onClose={closeSheet}
                    title={editing ? 'Ubah kategori' : 'Tambah kategori'}
                    description="Kategori yang dinonaktifkan tetap tertaut pada histori produk."
                >
                    <form onSubmit={submit} className="flex flex-col gap-5">
                        <label className="block flex-1 text-sm font-semibold">
                            Nama kategori
                            <input
                                className="pos-input mt-1.5"
                                required
                                maxLength={255}
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                            />
                            {(errors.name?.[0] || form.errors.name) && (
                                <span role="alert" className="mt-1 block text-xs font-normal text-red-700">
                                    {errors.name?.[0] || form.errors.name}
                                </span>
                            )}
                        </label>
                        {editing && (
                            <label className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={form.data.is_active}
                                    onChange={(event) => form.setData('is_active', event.target.checked)}
                                    className="size-4 accent-[var(--pos-primary)]"
                                />
                                Kategori aktif
                            </label>
                        )}
                        <button disabled={form.processing} className="pos-button min-h-10 w-full">
                            {form.processing ? 'Menyimpan…' : editing ? 'Simpan kategori' : 'Tambah kategori'}
                        </button>
                    </form>
                </SideSheet>
            )}
            <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <div className="flex items-center justify-between border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Semua kategori</h3>
                    <span className="text-sm tabular-nums text-[var(--pos-secondary)]">
                        {categories.total.toLocaleString('id-ID')}
                    </span>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[520px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Kategori</th>
                                <th className="px-4 py-3">Status</th>
                                {canManage && <th className="px-5 py-3 text-right">Aksi</th>}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {categories.data.map((category) => (
                                <tr key={category.id} className="hover:bg-[var(--pos-page)]">
                                    <td className="px-5 py-4 font-semibold">{category.name}</td>
                                    <td className="px-4 py-4">{category.is_active ? 'Aktif' : 'Nonaktif'}</td>
                                    {canManage && (
                                        <td className="px-5 py-4 text-right">
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setEditing(category.id);
                                                    form.setData({
                                                        name: category.name,
                                                        is_active: category.is_active,
                                                    });
                                                    setSheetOpen(true);
                                                }}
                                                className="min-h-9 rounded px-2 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)]"
                                            >
                                                {category.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                            </button>
                                            {category.is_active && (
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        if (window.confirm(`Nonaktifkan kategori ${category.name}?`))
                                                            router.delete(`/categories/${category.id}`);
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
                            {categories.data.length === 0 && (
                                <tr>
                                    <td
                                        colSpan={canManage ? 3 : 2}
                                        className="px-5 py-12 text-center text-sm text-[var(--pos-secondary)]"
                                    >
                                        Belum ada kategori produk.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {categories.links.length > 3 && (
                    <nav
                        aria-label="Halaman kategori"
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] p-3"
                    >
                        {categories.links.map((link, index) => (
                            <button
                                key={index}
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
