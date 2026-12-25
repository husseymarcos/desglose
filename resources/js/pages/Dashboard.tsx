import { Link, usePage } from '@inertiajs/react';

import { textLink } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { Workspace } from '../types';

export default function Dashboard({ has_whatsapp: hasWhatsapp }: { has_whatsapp: boolean }) {
    const { workspace } = usePage<{ workspace: Workspace }>().props;

    return (
        <WorkspaceLayout title="Propuestas">
            <p className="text-muted">Todavía no hay propuestas.</p>
            {!hasWhatsapp && (
                <p>
                    <Link href={`/w/${workspace.id}/profile`} className={textLink}>
                        Cargá tu WhatsApp
                    </Link>{' '}
                    para que los comercios te respondan.
                </p>
            )}
        </WorkspaceLayout>
    );
}
