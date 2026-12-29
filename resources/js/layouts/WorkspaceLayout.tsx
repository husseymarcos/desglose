import { Head, Link, usePage } from '@inertiajs/react';
import { useEffect, useRef, type ReactNode } from 'react';

import { Status } from '../components/ui';
import WorkspaceMark from '../components/WorkspaceMark';
import type { Workspace } from '../types';

interface Props {
    title: string;
    action?: ReactNode;
    children: ReactNode;
}

export default function WorkspaceLayout({ title, children, action }: Props) {
    const { props, url } = usePage<{ workspace: Workspace; is_admin: boolean; status?: string | null }>();
    const { workspace, is_admin: isAdmin, status } = props;
    const base = `/w/${workspace.id}`;
    const links = [
        { href: base, label: 'Propuestas' },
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
    const menuRef = useRef<HTMLDetailsElement>(null);
    useEffect(() => {
        function onPointerDown(e: PointerEvent) {
            const el = menuRef.current;
            if (el?.open && !el.contains(e.target as Node)) el.open = false;
        }
        function onKeyDown(e: KeyboardEvent) {
            const el = menuRef.current;
            if (e.key === 'Escape' && el?.open) {
                el.open = false;
                el.querySelector<HTMLElement>('summary')?.focus();
            }
        }
        document.addEventListener('pointerdown', onPointerDown);
        document.addEventListener('keydown', onKeyDown);
        return () => {
            document.removeEventListener('pointerdown', onPointerDown);
            document.removeEventListener('keydown', onKeyDown);
        };
    }, []);

    return (
        <>
            <Head title={`${title} · Desglose`} />
            <div className="mx-auto w-full max-w-3xl px-4 py-5 sm:px-8">
                <header className="flex items-center justify-between gap-2">
                    <Link href={base} className="flex min-w-0 items-center gap-3 font-semibold">
                        {url.split('?')[0] !== base && (
                            <span aria-label="Volver a propuestas" className="text-2xl">
                                ←
                            </span>
                        )}
                        <WorkspaceMark workspace={workspace} />
                        <span className={action ? 'sr-only sm:not-sr-only sm:truncate' : 'truncate'}>
                            {workspace.name}
                        </span>
                    </Link>
                    {action}
                    <details
                        ref={menuRef}
                        className="relative"
                        onBlur={(e) => {
                            if (e.relatedTarget && !e.currentTarget.contains(e.relatedTarget))
                                e.currentTarget.open = false;
                        }}
                    >
                        <summary
                            aria-label="Menú"
                            className="btn-menu grid size-11 cursor-pointer list-none place-items-center rounded-full"
                        >
                            <svg
                                width="22"
                                height="22"
                                viewBox="0 0 24 24"
                                stroke="currentColor"
                                strokeWidth="1.8"
                                strokeLinecap="round"
                            >
                                <path d="M4 9h16M4 15h16" />
                            </svg>
                        </summary>
                        <nav
                            aria-label="Principal"
                            className="absolute right-0 z-30 mt-2 grid w-56 rounded-3xl bg-white p-3 shadow-xl"
                        >
                            {links.map(({ href, label }) => (
                                <Link
                                    key={href}
                                    href={href}
                                    aria-current={url.split('?')[0] === href ? 'page' : undefined}
                                    className="rounded-xl px-4 py-3 hover:bg-surface aria-[current=page]:bg-brand/10"
                                >
                                    {label}
                                </Link>
                            ))}
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="border-t border-ink/10 px-4 py-3 text-left text-muted"
                            >
                                Cerrar sesión
                            </Link>
                        </nav>
                    </details>
                </header>
                <main className={action ? 'py-4' : 'py-7'}>
                    <h1 className={action ? 'sr-only' : 'page-title'}>{title}</h1>
                    <div className={action ? 'space-y-5' : 'mt-6 space-y-6'}>
                        <Status>{status}</Status>
                        {children}
                    </div>
                </main>
            </div>
        </>
    );
}
