import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import AdminLayout from '../../layouts/AdminLayout';
import type { PageProps, Profile } from '../../types';

interface FormData {
    name: string;
    password: string;
    profile: Profile;
    disabled: boolean;
}

export default function Create() {
    const { data, setData, post, processing, errors } = useForm<FormData>({
        name: '',
        password: '',
        profile: 'siswa',
        disabled: false,
    });
    const { props } = usePage<PageProps>();
    const generalError = props.errors?.mikrotik;

    function submit(event: FormEvent) {
        event.preventDefault();
        post('/users');
    }

    return (
        <>
            <Head title="Tambah User Hotspot" />

            <AdminLayout title="Tambah User Hotspot">
                <div className="mx-auto max-w-2xl rounded-xl bg-white p-6 shadow-sm">
                    {generalError && (
                        <div className="mb-5 rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
                            {generalError}
                        </div>
                    )}

                    <form onSubmit={submit} className="space-y-5">
                        <div>
                            <label htmlFor="name" className="mb-1 block text-sm font-medium text-gray-700">
                                Nama
                            </label>
                            <input
                                id="name"
                                type="text"
                                value={data.name}
                                onChange={(event) => setData('name', event.target.value)}
                                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm text-gray-900 shadow-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-200"
                                placeholder="contoh: siswa-001"
                                required
                            />
                            {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
                        </div>

                        <div>
                            <label htmlFor="password" className="mb-1 block text-sm font-medium text-gray-700">
                                Password
                            </label>
                            <input
                                id="password"
                                type="password"
                                value={data.password}
                                onChange={(event) => setData('password', event.target.value)}
                                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm text-gray-900 shadow-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-200"
                                placeholder="Password user hotspot"
                                required
                            />
                            {errors.password && <p className="mt-1 text-sm text-red-600">{errors.password}</p>}
                        </div>

                        <div>
                            <label htmlFor="profile" className="mb-1 block text-sm font-medium text-gray-700">
                                Profil
                            </label>
                            <select
                                id="profile"
                                value={data.profile}
                                onChange={(event) => setData('profile', event.target.value as Profile)}
                                className="w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm text-gray-900 shadow-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-200"
                            >
                                <option value="siswa">Siswa</option>
                                <option value="guru">Guru</option>
                                <option value="admin">Admin</option>
                            </select>
                            {errors.profile && <p className="mt-1 text-sm text-red-600">{errors.profile}</p>}
                        </div>

                        <label className="flex items-center gap-2 text-sm text-gray-700">
                            <input
                                type="checkbox"
                                checked={data.disabled}
                                onChange={(event) => setData('disabled', event.target.checked)}
                                className="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                            />
                            Nonaktifkan user
                        </label>

                        <div className="flex items-center justify-end gap-3 border-t border-gray-100 pt-5">
                            <Link
                                href="/users"
                                className="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 transition hover:bg-gray-50"
                            >
                                Batal
                            </Link>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60"
                            >
                                {processing ? 'Menyimpan...' : 'Simpan'}
                            </button>
                        </div>
                    </form>
                </div>
            </AdminLayout>
        </>
    );
}
