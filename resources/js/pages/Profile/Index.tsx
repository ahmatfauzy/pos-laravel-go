import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';

type SessionDevice = {
    ip_address: string | null;
    user_agent: string | null;
    last_activity: string;
    current: boolean;
};
type Props = {
    user: { name: string; email: string };
    sessions: SessionDevice[];
    sessionManagementAvailable: boolean;
    status?: string;
    errors: Record<string, string[]>;
};
type FormData = {
    name: string;
    email: string;
    current_password: string;
    new_password: string;
    confirm_password: string;
};

export default function ProfileIndex() {
    const { user, sessions, sessionManagementAvailable, status, errors } = usePage<Props>().props;
    const [sheetOpen, setSheetOpen] = useState(false);
    const form = useForm<FormData>({
        name: user.name,
        email: user.email,
        current_password: '',
        new_password: '',
        confirm_password: '',
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.put('/profile', {
            onSuccess: () => {
                form.reset('current_password', 'new_password', 'confirm_password');
                setSheetOpen(false);
            },
        });
    }

    return (
        <AppLayout title="Profil">
            <Head title="Profil" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Profil akun</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Perbarui identitas dan password akun Anda.
                    </p>
                </div>
                <button type="button" onClick={() => setSheetOpen(true)} className="pos-button">
                    Ubah profil
                </button>
            </div>
            <section className="max-w-3xl rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-5 sm:p-7">
                <h3 className="font-semibold">Informasi akun</h3>
                <dl className="mt-4 grid gap-4 sm:grid-cols-2">
                    <div>
                        <dt className="text-sm text-[var(--pos-secondary)]">Nama</dt>
                        <dd className="mt-1 font-semibold">{user.name}</dd>
                    </div>
                    <div>
                        <dt className="text-sm text-[var(--pos-secondary)]">Email</dt>
                        <dd className="mt-1 font-semibold">{user.email}</dd>
                    </div>
                </dl>
            </section>
            <section className="mt-6 max-w-3xl overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <header className="flex flex-col justify-between gap-3 border-b border-[var(--pos-border)] px-5 py-4 sm:flex-row sm:items-center sm:px-7">
                    <div>
                        <h3 className="font-semibold">Sesi aktif</h3>
                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                            Periksa perangkat yang masuk dan akhiri sesi di perangkat lain.
                        </p>
                    </div>
                    {sessionManagementAvailable && sessions.some((session) => !session.current) && (
                        <button
                            type="button"
                            onClick={() => {
                                if (window.confirm('Akhiri semua sesi akun di perangkat lain?')) {
                                    router.post('/profile/sessions/end-others', {}, { preserveScroll: true });
                                }
                            }}
                            className="min-h-11 shrink-0 rounded-lg border border-red-300 px-4 text-sm font-semibold text-red-800 hover:bg-red-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                        >
                            Keluar dari perangkat lain
                        </button>
                    )}
                </header>
                {status && (
                    <p
                        role="status"
                        className="border-b border-[var(--pos-border)] px-5 py-3 text-sm text-green-800 sm:px-7"
                    >
                        {status}
                    </p>
                )}
                {!sessionManagementAvailable ? (
                    <p className="px-5 py-5 text-sm leading-6 text-[var(--pos-secondary)] sm:px-7">
                        Daftar perangkat tersedia saat aplikasi memakai penyimpanan sesi database.
                    </p>
                ) : (
                    <ul className="divide-y divide-[var(--pos-border)]">
                        {sessions.map((session, index) => (
                            <li
                                key={`${session.last_activity}-${index}`}
                                className="grid gap-2 px-5 py-4 sm:px-7 md:grid-cols-[minmax(0,1fr)_auto] md:items-center"
                            >
                                <div className="min-w-0">
                                    <p className="font-semibold">
                                        {session.current ? 'Perangkat ini' : 'Perangkat lain'}
                                    </p>
                                    <p className="mt-1 break-words text-sm text-[var(--pos-secondary)]">
                                        {session.user_agent || 'Informasi browser tidak tersedia'}
                                    </p>
                                    <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                        IP {session.ip_address || 'tidak diketahui'}
                                    </p>
                                </div>
                                <time className="text-sm tabular-nums text-[var(--pos-secondary)]">
                                    Terakhir aktif {formatSessionDate(session.last_activity)}
                                </time>
                            </li>
                        ))}
                        {sessions.length === 0 && (
                            <li className="px-5 py-8 text-center text-sm text-[var(--pos-secondary)] sm:px-7">
                                Belum ada metadata sesi aktif yang tersedia.
                            </li>
                        )}
                    </ul>
                )}
            </section>
            <SideSheet
                open={sheetOpen}
                onClose={() => setSheetOpen(false)}
                title="Ubah profil"
                description="Perbarui identitas akun atau ganti password."
            >
                <form onSubmit={submit} className="space-y-6">
                    <div>
                        <h3 className="font-semibold">Informasi akun</h3>
                        <div className="mt-4 grid gap-4 sm:grid-cols-2">
                            <Field label="Nama" error={errors.name?.[0] || form.errors.name}>
                                <input
                                    className="pos-input"
                                    value={form.data.name}
                                    onChange={(event) => form.setData('name', event.target.value)}
                                    maxLength={255}
                                    required
                                    autoComplete="name"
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
                                    autoComplete="email"
                                />
                            </Field>
                        </div>
                    </div>
                    <div className="border-t border-[var(--pos-border)] pt-5">
                        <h3 className="font-semibold">Ubah password</h3>
                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                            Kosongkan bagian ini jika password tidak ingin diubah. Password baru minimal 12 karakter.
                        </p>
                        <div className="mt-4 grid gap-4 sm:grid-cols-2">
                            <Field
                                label="Password saat ini"
                                error={errors.current_password?.[0] || form.errors.current_password}
                            >
                                <input
                                    className="pos-input"
                                    type="password"
                                    value={form.data.current_password}
                                    onChange={(event) => form.setData('current_password', event.target.value)}
                                    autoComplete="current-password"
                                />
                            </Field>
                            <span className="hidden sm:block" aria-hidden="true" />
                            <Field label="Password baru" error={errors.new_password?.[0] || form.errors.new_password}>
                                <input
                                    className="pos-input"
                                    type="password"
                                    value={form.data.new_password}
                                    onChange={(event) => form.setData('new_password', event.target.value)}
                                    minLength={12}
                                    autoComplete="new-password"
                                />
                            </Field>
                            <Field
                                label="Konfirmasi password baru"
                                error={errors.confirm_password?.[0] || form.errors.confirm_password}
                            >
                                <input
                                    className="pos-input"
                                    type="password"
                                    value={form.data.confirm_password}
                                    onChange={(event) => form.setData('confirm_password', event.target.value)}
                                    autoComplete="new-password"
                                />
                            </Field>
                        </div>
                    </div>
                    <div className="flex justify-end border-t border-[var(--pos-border)] pt-5">
                        <button disabled={form.processing} className="pos-button min-w-44">
                            {form.processing ? 'Menyimpan…' : 'Simpan perubahan'}
                        </button>
                    </div>
                </form>
            </SideSheet>
        </AppLayout>
    );
}

function formatSessionDate(value: string) {
    return new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: 'Asia/Jakarta',
    }).format(new Date(value));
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
