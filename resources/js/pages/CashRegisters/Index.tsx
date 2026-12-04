import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import SideSheet from '../../components/SideSheet';
import AppLayout from '../../layouts/AppLayout';

type Register = { id: number; name: string; is_active: boolean; has_open_shift: boolean };
type Props = { registers: Register[]; outletName: string; canManage: boolean; errors: Record<string, string[]> };

export default function CashRegistersIndex() {
    const { registers, outletName, canManage, errors } = usePage<Props>().props;
    const [editing, setEditing] = useState<Register | null>(null);
    const [sheetOpen, setSheetOpen] = useState(false);
    const form = useForm({ name: '', is_active: true });

    function closeSheet() {
        setSheetOpen(false);
        setEditing(null);
        form.reset();
        form.clearErrors();
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        const done = () => closeSheet();
        if (editing) router.put(`/cash-registers/${editing.id}`, form.data, { onSuccess: done });
        else form.post('/cash-registers', { onSuccess: done });
    }

    return (
        <AppLayout title="Register kasir">
            <Head title="Register kasir" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Register kasir</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Kelola laci kas untuk {outletName}. Register yang memiliki shift aktif tidak dapat
                        dinonaktifkan.
                    </p>
                </div>
                {canManage && (
                    <button
                        type="button"
                        onClick={() => {
                            form.reset();
                            form.setData({ name: '', is_active: true });
                            setEditing(null);
                            setSheetOpen(true);
                        }}
                        className="pos-button"
                    >
                        Tambah register
                    </button>
                )}
            </div>
            {canManage && (
                <SideSheet
                    open={sheetOpen}
                    onClose={closeSheet}
                    title={editing ? 'Ubah register kasir' : 'Tambah register kasir'}
                    description="Nama register harus unik di outlet aktif. Register nonaktif tetap terlihat pada riwayat shift."
                >
                    <form onSubmit={submit} className="space-y-5">
                        <label className="block text-sm font-semibold">
                            Nama register
                            <input
                                className="pos-input mt-1.5"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                maxLength={120}
                                required
                                autoFocus
                            />
                            {(errors.name?.[0] || form.errors.name) && (
                                <span role="alert" className="mt-1 block text-xs font-normal text-red-700">
                                    {errors.name?.[0] || form.errors.name}
                                </span>
                            )}
                        </label>
                        {editing && (
                            <div>
                                <label className="flex items-center gap-2 text-sm">
                                    <input
                                        type="checkbox"
                                        checked={form.data.is_active}
                                        disabled={editing.has_open_shift}
                                        onChange={(event) => form.setData('is_active', event.target.checked)}
                                        className="size-4 accent-[var(--pos-primary)]"
                                    />
                                    Register aktif
                                </label>
                                {editing.has_open_shift && (
                                    <p className="mt-2 text-xs text-[var(--pos-secondary)]">
                                        Tutup shift aktif pada register ini sebelum menonaktifkannya.
                                    </p>
                                )}
                                {errors.is_active?.[0] && (
                                    <p role="alert" className="mt-2 text-xs text-red-700">
                                        {errors.is_active[0]}
                                    </p>
                                )}
                            </div>
                        )}
                        <button disabled={form.processing} className="pos-button w-full disabled:opacity-60">
                            {form.processing ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Tambah register'}
                        </button>
                    </form>
                </SideSheet>
            )}
            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="flex items-center justify-between border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Register outlet</h3>
                    <span className="text-sm tabular-nums text-[var(--pos-secondary)]">
                        {registers.length.toLocaleString('id-ID')}
                    </span>
                </div>
                {registers.length > 0 ? (
                    <>
                        <div className="grid gap-3 p-3 sm:hidden">
                            {registers.map((register) => (
                                <article key={register.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                                    <div className="flex items-start justify-between gap-3">
                                        <h4 className="break-words font-semibold">{register.name}</h4>
                                        <span
                                            className={`shrink-0 text-xs font-semibold ${register.is_active ? 'text-green-800' : 'text-[var(--pos-muted)]'}`}
                                        >
                                            {register.is_active ? 'Aktif' : 'Nonaktif'}
                                        </span>
                                    </div>
                                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                        Shift: {register.has_open_shift ? 'Sedang digunakan' : 'Tidak ada'}
                                    </p>
                                    {canManage && (
                                        <div className="mt-3 border-t border-[var(--pos-border)] pt-3">
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setEditing(register);
                                                    form.setData({
                                                        name: register.name,
                                                        is_active: register.is_active,
                                                    });
                                                    setSheetOpen(true);
                                                }}
                                                className="pos-button min-h-11"
                                            >
                                                {register.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                            </button>
                                        </div>
                                    )}
                                </article>
                            ))}
                        </div>
                        <div className="hidden overflow-x-auto sm:block">
                            <table className="w-full min-w-[560px] text-left text-sm">
                                <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                                    <tr>
                                        <th className="px-5 py-3">Register</th>
                                        <th className="px-4 py-3">Status</th>
                                        <th className="px-4 py-3">Shift aktif</th>
                                        {canManage && <th className="px-5 py-3 text-right">Aksi</th>}
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-[var(--pos-border)]">
                                    {registers.map((register) => (
                                        <tr key={register.id} className="hover:bg-[var(--pos-page)]">
                                            <td className="px-5 py-4 font-semibold">{register.name}</td>
                                            <td className="px-4 py-4">{register.is_active ? 'Aktif' : 'Nonaktif'}</td>
                                            <td className="px-4 py-4">
                                                {register.has_open_shift ? 'Sedang digunakan' : 'Tidak ada'}
                                            </td>
                                            {canManage && (
                                                <td className="px-5 py-4 text-right">
                                                    <button
                                                        type="button"
                                                        onClick={() => {
                                                            setEditing(register);
                                                            form.setData({
                                                                name: register.name,
                                                                is_active: register.is_active,
                                                            });
                                                            setSheetOpen(true);
                                                        }}
                                                        className="min-h-11 rounded px-3 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)]"
                                                    >
                                                        {register.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                                    </button>
                                                </td>
                                            )}
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </>
                ) : (
                    <p className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-5 py-10 text-sm text-[var(--pos-secondary)]">
                        Belum ada register. Shift pertama akan membuat “Kasir 1” otomatis.
                    </p>
                )}
            </section>
        </AppLayout>
    );
}
