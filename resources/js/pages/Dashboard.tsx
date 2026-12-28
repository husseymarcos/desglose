import { Link, usePage } from '@inertiajs/react';

import ProposalDeck from '../components/ProposalDeck';
import { primaryButton, textLink } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { ProposalListRow, Workspace } from '../types';

interface Props {
    has_whatsapp: boolean;
    proposals: ProposalListRow[];
}

export default function Dashboard({ has_whatsapp: hasWhatsapp, proposals }: Props) {
    const { workspace } = usePage<{ workspace: Workspace }>().props;

    return (
        <WorkspaceLayout
            title="Propuestas"
            action={
                <Link
                    href={`/w/${workspace.id}/proposals/new`}
                    className={`${primaryButton} ml-auto shrink-0 gap-2 text-sm`}
                >
                    Nueva propuesta{' '}
                    <span aria-hidden="true" className="text-xl">
                        +
                    </span>
                </Link>
            }
        >
            {proposals.length ? (
                <ProposalDeck proposals={proposals} base={`/w/${workspace.id}/proposals`} />
            ) : (
                <p className="text-muted">Todavía no hay propuestas.</p>
            )}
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
