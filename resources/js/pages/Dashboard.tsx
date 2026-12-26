import { Link, usePage } from '@inertiajs/react';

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
        <WorkspaceLayout title="Propuestas">
            <p>
                <Link href={`/w/${workspace.id}/proposals/new`} className={primaryButton}>
                    Nueva propuesta
                </Link>
            </p>

            {proposals.length === 0 ? (
                <p className="text-muted">Todavía no hay propuestas.</p>
            ) : (
                <ul className="space-y-3">
                    {proposals.map((proposal) => (
                        <li key={proposal.id}>
                            <Link
                                href={`/w/${workspace.id}/proposals/${proposal.id}`}
                                className="block rounded-lg border border-muted/30 bg-white px-4 py-3 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
                            >
                                <span className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                                    <span className="min-w-0 font-medium wrap-anywhere">{proposal.merchant_name}</span>
                                    <span className="tabular-nums">
                                        Ahorro por mes: <span className="font-semibold">{proposal.monthly_label}</span>
                                    </span>
                                </span>
                                <span className="mt-0.5 block text-sm text-muted">
                                    {proposal.status_label} · Actualizada el {proposal.updated_label}
                                    {proposal.activity_label ? ` · ${proposal.activity_label}` : ''}
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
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
