import { Link } from '@inertiajs/react';

import { textLink } from '../components/ui';
import WorkspaceMark from '../components/WorkspaceMark';
import AuthLayout from '../layouts/AuthLayout';
import type { Workspace } from '../types';

export default function Workspaces({ workspaces }: { workspaces: Workspace[] }) {
    return (
        <AuthLayout
            title={workspaces.length ? 'Elegí una red' : 'No tenés acceso a ninguna red'}
            footer={
                <Link href="/logout" method="post" as="button" className={textLink}>
                    Cerrar sesión
                </Link>
            }
        >
            {workspaces.length ? (
                <ul className="space-y-3">
                    {workspaces.map((workspace) => (
                        <li key={workspace.id}>
                            <Link
                                href={`/w/${workspace.id}`}
                                className="flex min-h-14 items-center gap-3 rounded-lg border border-muted/40 bg-white px-4 py-2 font-medium hover:border-ink"
                            >
                                <WorkspaceMark workspace={workspace} />
                                <span className="min-w-0 wrap-anywhere">{workspace.name}</span>
                            </Link>
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="text-muted">Pedile a un admin de tu red que te invite o que reactive tu acceso.</p>
            )}
        </AuthLayout>
    );
}
