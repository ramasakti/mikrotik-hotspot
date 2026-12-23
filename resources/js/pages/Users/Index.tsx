import { Head, Link, router, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';

import AdminLayout from '../../layouts/AdminLayout';
import type { HotspotUser, PageProps, Profile } from '../../types';
import { profileBadgeClasses, profileLabels } from '../../types';

interface Props {
    users: HotspotUser[];
    filters: {
        search: string;
        profile: string;
    };
}

export default function Index({ users, filters }: Props) {
    const { errors } = usePage<PageProps>().props;
    const [search, setSearch] = useState(filters.search ?? '');
    const [profile, setProfile] = useState(filters.profile ?? '');

    function applySearch(event: FormEvent) {
        event.preventDefault();
        router.get('/users', { search, profile }, { preserveState: true, replace: true });
    }

    function applyProfile(value: string) {
        setProfile(value);
        router.get('/users', { search, profile: value }, { preserveState: true, replace: true });
    }

    function destroy(user: HotspotUser) {
        if (window.confirm(`Hapus user hotspot "${user.name}"?`)) {
            router.delete(`/users/${user.id}`, { preserveScroll: true });
        }
    }

    return (
        <>
            <Head title="User Hotspot" />

            <AdminLayout title="User Hotspot">
                {errors?.mikrotik && (
                    <div className="mb-5 rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
                        {errors.mikrotik}
                    </div>
                )}

                <div className="mb-5 flex flex-col gap-3 rounded-xl bg-white p-4 shadow-sm sm:flex-row sm:items-center sm:justify-between">
                    <form onSubmit={applySearch} className="flex flex-col gap-2 sm:flex-row">
                        <input
                            type="text"
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                            placeholder="Cari nama user..."
                            className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm text-gray-900 shadow-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-200 sm:w-64"
                        />

                        <select
                            value={profile}
                            onChange={(event) => applyProfile(event.target.value)}
                            className="rounded-md border border-gray-300 bg-white px-3 py-2 text-sm text-gray-900 shadow-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-200"
                        >
                            <option value="">Semua profil</option>
                            <option value="siswa">Siswa</option>
                            <option value="guru">Guru</option>
                            <option value="admin">Admin</option>
                        </select>

                        <button
                            type="submit"
                            className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-gray-800"
                        >
                            Cari
                        </button>
                    </form>

                    <Link
                        href="/users/create"
                        className="inline-flex items-center justify-center rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-blue-700"
                    >
                        + Tambah User
                    </Link>
                </div>

                <div className="overflow-hidden rounded-xl bg-white shadow-sm">
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-gray-200">
                            <thead className="bg-gray-50">
                                <tr>
                                    <th className="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500">
                                        Nama
                                    </th>
                                    <th className="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500">
                                        Profil
                                    </th>
                                    <th className="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500">
                                        Status
                                    </th>
                                    <th className="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500">
                                        Koneksi
                                    </th>
                                    <th className="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500">
                                        Lama Aktif
                                    </th>
                                    <th className="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500">
                                        Sinkronisasi
                                    </th>
                                    <th className="px-6 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-500">
                                        Aksi
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-200 bg-white">
                                {users.length === 0 ? (
                                    <tr>
                                        <td colSpan={7} className="px-6 py-10 text-center text-sm text-gray-500">
                                            Belum ada user hotspot.
                                        </td>
                                    </tr>
                                ) : (
                                    users.map((user) => (
                                        <tr
                                            key={`${user.source}-${user.mikrotik_id ?? user.id}-${user.name}`}
                                            className="hover:bg-gray-50"
                                        >
                                            <td className="whitespace-nowrap px-6 py-4 text-sm font-medium text-gray-900">
                                                {user.name}
                                            </td>
                                            <td className="whitespace-nowrap px-6 py-4">
                                                <span
                                                    className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-semibold ring-1 ring-inset ${profileBadgeClasses[user.profile as Profile] ?? 'bg-gray-100 text-gray-800 ring-gray-600/20'}`}
                                                >
                                                    {profileLabels[user.profile as Profile] ?? user.profile}
                                                </span>
                                            </td>
                                            <td className="whitespace-nowrap px-6 py-4">
                                                <span
                                                    className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-semibold ring-1 ring-inset ${
                                                        user.disabled
                                                            ? 'bg-red-100 text-red-800 ring-red-600/20'
                                                            : 'bg-green-100 text-green-800 ring-green-600/20'
                                                    }`}
                                                >
                                                    {user.disabled ? 'Nonaktif' : 'Aktif'}
                                                </span>
                                            </td>
                                            <td className="whitespace-nowrap px-6 py-4 text-sm">
                                                <span
                                                    className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-semibold ring-1 ring-inset ${
                                                        user.active
                                                            ? 'bg-emerald-100 text-emerald-800 ring-emerald-600/20'
                                                            : 'bg-gray-100 text-gray-700 ring-gray-500/20'
                                                    }`}
                                                >
                                                    {user.active ? 'Online' : 'Offline'}
                                                </span>
                                                {user.active && (user.address || user.mac_address) && (
                                                    <div className="mt-1 text-xs text-gray-500">
                                                        {[user.address, user.mac_address].filter(Boolean).join(' · ')}
                                                    </div>
                                                )}
                                            </td>
                                            <td className="whitespace-nowrap px-6 py-4 text-sm text-gray-700">
                                                {user.active && user.uptime ? user.uptime : '-'}
                                            </td>
                                            <td className="px-6 py-4 text-sm">
                                                <span
                                                    className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-semibold ring-1 ring-inset ${
                                                        user.source === 'both'
                                                            ? 'bg-green-100 text-green-800 ring-green-600/20'
                                                            : user.source === 'mikrotik'
                                                              ? 'bg-blue-100 text-blue-800 ring-blue-600/20'
                                                              : 'bg-yellow-100 text-yellow-800 ring-yellow-600/20'
                                                    }`}
                                                >
                                                    {user.source === 'both'
                                                        ? 'Sinkron'
                                                        : user.source === 'mikrotik'
                                                          ? 'MikroTik'
                                                          : 'Database'}
                                                </span>
                                                {user.suggestion && (
                                                    <div className="mt-1 text-xs text-gray-500">{user.suggestion}</div>
                                                )}
                                            </td>
                                            <td className="whitespace-nowrap px-6 py-4 text-right text-sm">
                                                {user.id > 0 ? (
                                                    <div className="flex justify-end gap-2">
                                                        <Link
                                                            href={`/users/${user.id}/edit`}
                                                            className="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 transition hover:bg-gray-50"
                                                        >
                                                            Edit
                                                        </Link>
                                                        <button
                                                            type="button"
                                                            onClick={() => destroy(user)}
                                                            className="rounded-md border border-red-200 bg-red-50 px-3 py-1.5 text-sm font-medium text-red-700 transition hover:bg-red-100"
                                                        >
                                                            Hapus
                                                        </button>
                                                    </div>
                                                ) : (
                                                    <span className="text-xs text-gray-500">Belum tersinkron</span>
                                                )}
                                            </td>
                                        </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>
            </AdminLayout>
        </>
    );
}
