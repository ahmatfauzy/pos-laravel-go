import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

type Props = { token: string; email: string; errors: Record<string, string> };

export default function ResetPassword() {
    const { token, email, errors } = usePage<Props>().props;
    const form = useForm({ token, email, password: '', password_confirmation: '' });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.post('/reset-password', { onFinish: () => form.reset('password', 'password_confirmation') });
    }

    return (
        <>
            <Head title="Buat kata sandi baru" />
            <main className="flex min-h-screen items-center justify-center bg-[var(--pos-page)] px-5 py-12 sm:px-10">
                <section className="w-full max-w-[440px] rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-6 sm:p-8">
                    <Link href="/login" className="text-sm font-semibold text-[var(--pos-primary)] hover:underline">
                        ← Kembali ke masuk
                    </Link>
                    <h1 className="mt-7 text-2xl font-semibold tracking-[-0.025em]">Buat kata sandi baru</h1>
                    <p className="mt-2 text-sm leading-6 text-[var(--pos-secondary)]">
                        Pilih kata sandi minimal 12 karakter. Tautan reset hanya bisa digunakan satu kali.
                    </p>
                    <form onSubmit={submit} className="mt-7 space-y-5" noValidate>
                        <div>
                            <label htmlFor="email" className="mb-2 block text-sm font-semibold">
                                Email
                            </label>
                            <input
                                id="email"
                                type="email"
                                readOnly
                                autoComplete="username"
                                value={form.data.email}
                                className="pos-input bg-[var(--pos-raised)]"
                            />
                            {errors.email && (
                                <p role="alert" className="mt-1.5 text-sm text-red-700">
                                    {errors.email}
                                </p>
                            )}
                        </div>
                        <div>
                            <label htmlFor="password" className="mb-2 block text-sm font-semibold">
                                Kata sandi baru
                            </label>
                            <input
                                id="password"
                                type="password"
                                autoComplete="new-password"
                                minLength={12}
                                required
                                value={form.data.password}
                                onChange={(event) => form.setData('password', event.target.value)}
                                className="pos-input"
                            />
                            {errors.password && (
                                <p role="alert" className="mt-1.5 text-sm text-red-700">
                                    {errors.password}
                                </p>
                            )}
                        </div>
                        <div>
                            <label htmlFor="password_confirmation" className="mb-2 block text-sm font-semibold">
                                Ulangi kata sandi
                            </label>
                            <input
                                id="password_confirmation"
                                type="password"
                                autoComplete="new-password"
                                minLength={12}
                                required
                                value={form.data.password_confirmation}
                                onChange={(event) => form.setData('password_confirmation', event.target.value)}
                                className="pos-input"
                            />
                            {errors.password_confirmation && (
                                <p role="alert" className="mt-1.5 text-sm text-red-700">
                                    {errors.password_confirmation}
                                </p>
                            )}
                        </div>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="pos-button w-full disabled:cursor-wait disabled:opacity-60"
                        >
                            {form.processing ? 'Menyimpan…' : 'Simpan kata sandi baru'}
                        </button>
                    </form>
                </section>
            </main>
        </>
    );
}
