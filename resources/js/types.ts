export interface Workspace {
    id: number;
    name: string;
    logo_url: string | null;
    color: string;
    text_color: string;
}

export type Role = 'admin' | 'agent';

export const roleNames: Record<Role, string> = { admin: 'Admin', agent: 'Gestor' };
