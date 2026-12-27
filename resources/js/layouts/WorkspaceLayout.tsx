import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Status, textLink } from '../components/ui';
import WorkspaceMark from '../components/WorkspaceMark';
import type { Workspace } from '../types';

interface Props {
    title: string;
    children: ReactNode;
}

export default function WorkspaceLayout({ title, children }: Props) {
    const { props, url } = usePage<{ workspace: Workspace; is_admin: boolean; status?: string | null }>();
    const { workspace, is_admin: isAdmin, status } = props;
    const base = `/w/${workspace.id}`;
    const links = [
        { href: base, label: 'Inicio' },
        { href: `${base}/plans`, label: 'Planes' },
        { href: `${base}/presets`, label: 'Presets' },
        ...(isAdmin
            ? [
                  { href: `${base}/members`, label: 'Gestores' },
                  { href: `${base}/settings`, label: 'Ajustes' },
              ]
            : []),
        { href: `${base}/profile`, label: 'Mi WhatsApp' },
    ];

    return (
        <>
            <Head title={`${title} · Desglose`} />
            <div className="mx-auto w-full max-w-3xl px-5 py-6">
                <header className="space-y-4">
                    <div className="flex items-center justify-between gap-4">
                        <Link href={base} className="flex min-w-0 items-center gap-2.5 font-semibold">
                            <WorkspaceMark workspace={workspace} />
                            <span className="truncate">{workspace.name}</span>
                        </Link>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className={`${textLink} min-h-11 shrink-0 text-sm`}
                        >
                            Cerrar sesión
                        </Link>
                    </div>
                    <nav aria-label="Principal" className="flex flex-wrap gap-x-5 border-b border-muted/25">
                        {links.map(({ href, label }) => (
                            <Link
                                key={href}
                                href={href}
                                aria-current={url.split('?')[0] === href ? 'page' : undefined}
                                className="-mb-px flex min-h-11 items-center border-b-2 border-transparent text-sm text-muted hover:text-ink aria-[current=page]:border-brand aria-[current=page]:font-medium aria-[current=page]:text-ink"
                            >
                                {label}
                            </Link>
                        ))}
                    </nav>
                </header>
                <main className="py-8">
                    <h1 className="text-3xl font-semibold tracking-tight wrap-anywhere">{title}</h1>
                    <div className="mt-6 space-y-6">
                        <Status>{status}</Status>
                        {children}
                    </div>
                </main>
            </div>
        </>
    );
}
