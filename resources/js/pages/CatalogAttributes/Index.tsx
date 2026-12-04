import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { useState } from 'react';
import SideSheet from '../../components/SideSheet';
import AppLayout from '../../layouts/AppLayout';

type Brand = { id: number; name: string; is_active: boolean };
type Unit = { id: number; name: string; abbreviation: string; is_active: boolean };
type Props = { brands: Brand[]; units: Unit[]; canManage: boolean; errors: Record<string, string[]> };
type Editing = { kind: 'brand' | 'unit'; id: number } | null;

export default function CatalogAttributesIndex() {
    const { brands, units, canManage, errors } = usePage<Props>().props;
    const [editing, setEditing] = useState<Editing>(null);
    const [kind, setKind] = useState<'brand' | 'unit'>('brand');
    const [open, setOpen] = useState(false);
    const brandForm = useForm({ name: '', is_active: true });
    const unitForm = useForm({ name: '', abbreviation: '', is_active: true });

    function close() {
        setOpen(false);
        setEditing(null);
        brandForm.reset();
        unitForm.reset();
        brandForm.clearErrors();
        unitForm.clearErrors();
    }

    function add(nextKind: 'brand' | 'unit') {
        setKind(nextKind);
        setEditing(null);
        brandForm.setData({ name: '', is_active: true });
        unitForm.setData({ name: '', abbreviation: '', is_active: true });
        brandForm.clearErrors();
        unitForm.clearErrors();
        setOpen(true);
    }

    function editBrand(brand: Brand) {
        setKind('brand');
        setEditing({ kind: 'brand', id: brand.id });
        brandForm.setData({ name: brand.name, is_active: brand.is_active });
        brandForm.clearErrors();
        setOpen(true);
    }

    function editUnit(unit: Unit) {
        setKind('unit');
        setEditing({ kind: 'unit', id: unit.id });
        unitForm.setData({ name: unit.name, abbreviation: unit.abbreviation, is_active: unit.is_active });
        unitForm.clearErrors();
        setOpen(true);
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const options = { onSuccess: close };
        if (kind === 'brand') {
            if (editing?.kind === 'brand') brandForm.put(`/brands/${editing.id}`, options);
            else brandForm.post('/brands', options);
            return;
        }
        if (editing?.kind === 'unit') unitForm.put(`/units/${editing.id}`, options);
        else unitForm.post('/units', options);
    }

    const busy = kind === 'brand' ? brandForm.processing : unitForm.processing;

    return (
        <AppLayout title="Merek dan satuan">
            <Head title="Merek dan satuan" />
            <div className="mb-7 flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h2 className="font-display text-2xl font-semibold tracking-[-0.025em]">Merek dan satuan</h2>
                    <p className="mt-1 max-w-[65ch] text-sm leading-6 text-[var(--pos-secondary)]">
                        Kelola pilihan yang dipakai pada data produk. Data nonaktif tetap tersedia untuk histori dan
                        bisa diaktifkan kembali.
                    </p>
                </div>
                {canManage && (
                    <div className="flex flex-wrap gap-2">
                        <button type="button" className="pos-button" onClick={() => add('brand')}>
                            Tambah merek
                        </button>
                        <button type="button" className="pos-button-secondary" onClick={() => add('unit')}>
                            Tambah satuan
                        </button>
                    </div>
                )}
            </div>

            <div className="grid gap-6 xl:grid-cols-2">
                <AttributeTable title="Merek" count={brands.length} headers={['Nama merek']} canManage={canManage}>
                    {brands.map((brand) => (
                        <tr key={brand.id} className="hover:bg-[var(--pos-page)]">
                            <td className="px-5 py-4 font-semibold">{brand.name}</td>
                            <td className="px-4 py-4">
                                <Status active={brand.is_active} />
                            </td>
                            {canManage && (
                                <td className="px-5 py-4 text-right">
                                    <EditButton active={brand.is_active} onClick={() => editBrand(brand)} />
                                </td>
                            )}
                        </tr>
                    ))}
                    {brands.length === 0 && <EmptyRow columns={canManage ? 3 : 2} />}
                </AttributeTable>
                <AttributeTable
                    title="Satuan"
                    count={units.length}
                    headers={['Nama satuan', 'Singkatan']}
                    canManage={canManage}
                >
                    {units.map((unit) => (
                        <tr key={unit.id} className="hover:bg-[var(--pos-page)]">
                            <td className="px-5 py-4 font-semibold">{unit.name}</td>
                            <td className="px-4 py-4 font-mono text-xs">{unit.abbreviation}</td>
                            <td className="px-4 py-4">
                                <Status active={unit.is_active} />
                            </td>
                            {canManage && (
                                <td className="px-5 py-4 text-right">
                                    <EditButton active={unit.is_active} onClick={() => editUnit(unit)} />
                                </td>
                            )}
                        </tr>
                    ))}
                    {units.length === 0 && <EmptyRow columns={canManage ? 4 : 3} />}
                </AttributeTable>
            </div>

            {canManage && (
                <SideSheet
                    open={open}
                    onClose={close}
                    title={`${editing ? 'Ubah' : 'Tambah'} ${kind === 'brand' ? 'merek' : 'satuan'}`}
                    description="Nonaktifkan pilihan tanpa menghapusnya dari catatan produk lama."
                >
                    <form onSubmit={submit} className="grid gap-4">
                        <Field
                            label={kind === 'brand' ? 'Nama merek' : 'Nama satuan'}
                            error={
                                errors.name?.[0] || (kind === 'brand' ? brandForm.errors.name : unitForm.errors.name)
                            }
                        >
                            <input
                                autoFocus
                                required
                                maxLength={255}
                                className="pos-input"
                                value={kind === 'brand' ? brandForm.data.name : unitForm.data.name}
                                onChange={(event) =>
                                    kind === 'brand'
                                        ? brandForm.setData('name', event.target.value)
                                        : unitForm.setData('name', event.target.value)
                                }
                            />
                        </Field>
                        {kind === 'unit' && (
                            <Field label="Singkatan" error={errors.abbreviation?.[0] || unitForm.errors.abbreviation}>
                                <input
                                    required
                                    maxLength={16}
                                    className="pos-input uppercase"
                                    value={unitForm.data.abbreviation}
                                    onChange={(event) =>
                                        unitForm.setData('abbreviation', event.target.value.toUpperCase())
                                    }
                                    placeholder="Contoh: PCS, KG, L"
                                />
                            </Field>
                        )}
                        {editing && (
                            <label className="flex items-start gap-3 rounded-lg border border-[var(--pos-border)] p-3 text-sm">
                                <input
                                    type="checkbox"
                                    checked={kind === 'brand' ? brandForm.data.is_active : unitForm.data.is_active}
                                    onChange={(event) =>
                                        kind === 'brand'
                                            ? brandForm.setData('is_active', event.target.checked)
                                            : unitForm.setData('is_active', event.target.checked)
                                    }
                                    className="mt-0.5 size-4 accent-[var(--pos-primary)]"
                                />
                                <span>
                                    <strong className="block">Aktif</strong>
                                    <span className="text-[var(--pos-secondary)]">
                                        Pilihan aktif dapat digunakan pada produk.
                                    </span>
                                </span>
                            </label>
                        )}
                        <div className="mt-2 flex justify-end gap-2 border-t border-[var(--pos-border)] pt-4">
                            <button type="button" className="pos-button-secondary" onClick={close}>
                                Batal
                            </button>
                            <button type="submit" disabled={busy} className="pos-button disabled:opacity-60">
                                {busy ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Tambah'}
                            </button>
                        </div>
                    </form>
                </SideSheet>
            )}
        </AppLayout>
    );
}

function AttributeTable({
    title,
    count,
    headers,
    canManage,
    children,
}: {
    title: string;
    count: number;
    headers: string[];
    canManage: boolean;
    children: ReactNode;
}) {
    return (
        <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
            <header className="border-b border-[var(--pos-border)] px-5 py-4">
                <h3 className="font-semibold">
                    {title} <span className="ml-1 text-sm font-normal text-[var(--pos-muted)]">{count}</span>
                </h3>
            </header>
            <div className="overflow-x-auto">
                <table className="w-full min-w-[440px] text-left text-sm">
                    <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                        <tr>
                            {headers.map((header) => (
                                <th key={header} className="px-4 py-3 first:pl-5">
                                    {header}
                                </th>
                            ))}
                            <th className="px-4 py-3">Status</th>
                            {canManage && <th className="px-5 py-3 text-right">Aksi</th>}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-[var(--pos-border)]">{children}</tbody>
                </table>
            </div>
        </section>
    );
}

function Status({ active }: { active: boolean }) {
    return (
        <span className={active ? 'text-emerald-800' : 'text-[var(--pos-muted)]'}>{active ? 'Aktif' : 'Nonaktif'}</span>
    );
}

function EditButton({ active, onClick }: { active: boolean; onClick: () => void }) {
    return (
        <button
            type="button"
            onClick={onClick}
            className="min-h-9 rounded px-2 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)]"
        >
            {active ? 'Ubah' : 'Ubah / aktifkan'}
        </button>
    );
}

function EmptyRow({ columns }: { columns: number }) {
    return (
        <tr>
            <td colSpan={columns} className="px-5 py-12 text-center text-sm text-[var(--pos-secondary)]">
                Belum ada data.
            </td>
        </tr>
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
