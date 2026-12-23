export type Profile = 'siswa' | 'guru' | 'admin';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    role: string;
}

export interface HotspotUser {
    id: number;
    mikrotik_id: string | null;
    name: string;
    profile: Profile;
    disabled: boolean;
    active: boolean;
    uptime: string;
    address: string;
    mac_address: string;
    source: 'both' | 'mikrotik' | 'database';
    suggestion?: string;
}

export interface SharedProps {
    name: string;
    status?: string | null;
    auth?: {
        user: AuthUser | null;
    };
    errors?: Record<string, string>;
}

export interface FlashProps {
    flash?: {
        toast?: unknown;
    };
}

export interface PageProps extends SharedProps, FlashProps {
    [key: string]: unknown;
}

export const profileLabels: Record<Profile, string> = {
    siswa: 'Siswa',
    guru: 'Guru',
    admin: 'Admin',
};

export const profileBadgeClasses: Record<Profile, string> = {
    siswa: 'bg-blue-100 text-blue-800 ring-blue-600/20',
    guru: 'bg-green-100 text-green-800 ring-green-600/20',
    admin: 'bg-purple-100 text-purple-800 ring-purple-600/20',
};
