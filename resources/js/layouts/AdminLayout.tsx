import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { PageProps } from '../types';

interface Props {
    children: ReactNode;
    title?: string;
}

export default function AdminLayout({ children, title }: Props) {
    const { props, url } = usePage<PageProps>();
    const user = props.auth?.user ?? null;
    const toast = props.flash?.toast;

    return (
        <div className="min-h-screen bg-gray-100">
            <nav className="bg-white shadow-sm">
                <div className="mx-auto flex max-w-7xl flex-col gap-3 px-4 py-3 sm:px-6 lg:flex-row lg:items-center lg:justify-between lg:px-8">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:gap-8">
                        <Link href="/dashboard" className="flex items-center gap-2 text-lg font-semibold text-gray-900">
                            <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-blue-600 text-sm font-bold text-white">
                                MH
                            </span>
                            <span className="truncate">{props.name || 'Hotspot Manager'}</span>
                        </Link>

                        <div className="flex items-center gap-1">
                            <NavLink href="/dashboard" active={url.startsWith('/dashboard')}>
                                Dashboard
                            </NavLink>
                            <NavLink href="/users" active={url.startsWith('/users')}>
                                User
                            </NavLink>
                        </div>
                    </div>

                    <div className="flex items-center gap-4">
                        <span className="text-sm font-medium text-gray-700">{user?.name ?? 'Administrator'}</span>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 transition hover:bg-gray-50"
                        >
                            Logout
                        </Link>
                    </div>
                </div>
            </nav>

            <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
                {typeof toast === 'string' && (
                    <div className="mb-5 rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">
                        {toast}
                    </div>
                )}

                {title && <h1 className="mb-6 text-2xl font-bold text-gray-900">{title}</h1>}

                {children}
            </main>
        </div>
    );
}

function NavLink({ href, active, children }: { href: string; active: boolean; children: ReactNode }) {
    return (
        <Link
            href={href}
            className={`rounded-md px-3 py-2 text-sm font-medium transition ${
                active ? 'bg-blue-50 text-blue-700' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'
            }`}
        >
            {children}
        </Link>
    );
}
