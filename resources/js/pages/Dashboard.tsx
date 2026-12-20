import { Head, usePage } from '@inertiajs/react';

import AdminLayout from '../layouts/AdminLayout';
import type { PageProps } from '../types';

interface Counts {
    siswa: number;
    guru: number;
    admin: number;
}

interface Props {
    counts: Counts;
}

const cards = [
    {
        key: 'siswa',
        label: 'Siswa',
        description: 'Total user hotspot profil siswa',
        className: 'border-blue-200 bg-blue-50',
        valueClassName: 'text-blue-700',
    },
    {
        key: 'guru',
        label: 'Guru',
        description: 'Total user hotspot profil guru',
        className: 'border-green-200 bg-green-50',
        valueClassName: 'text-green-700',
    },
    {
        key: 'admin',
        label: 'Admin',
        description: 'Total user hotspot profil admin',
        className: 'border-purple-200 bg-purple-50',
        valueClassName: 'text-purple-700',
    },
] as const;

export default function Dashboard({ counts }: Props) {
    const { auth } = usePage<PageProps>().props;
    const user = auth?.user;

    return (
        <>
            <Head title="Dashboard" />

            <AdminLayout title="Dashboard">
                <div className="mb-6">
                    <h2 className="text-xl font-semibold text-gray-900">
                        Selamat datang, {user?.name ?? 'Administrator'}
                    </h2>
                    <p className="mt-1 text-sm text-gray-500">Ringkasan user hotspot berdasarkan profil.</p>
                </div>

                <div className="grid gap-5 sm:grid-cols-3">
                    {cards.map((card) => (
                        <div key={card.key} className={`rounded-xl border p-5 shadow-sm ${card.className}`}>
                            <p className="text-sm font-medium text-gray-600">{card.label}</p>
                            <p className={`mt-2 text-3xl font-bold ${card.valueClassName}`}>{counts[card.key]}</p>
                            <p className="mt-2 text-xs text-gray-500">{card.description}</p>
                        </div>
                    ))}
                </div>
            </AdminLayout>
        </>
    );
}
