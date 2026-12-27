import { Link, usePage } from '@inertiajs/react';

import ProposalTable from '../components/ProposalTable';
import { primaryButton, secondaryButton, textLink } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { ProposalActivityItem, ProposalSummary, ProposalView, Workspace } from '../types';

interface Props {
    proposal: ProposalSummary;
    view: ProposalView | null;
    error_label: string;
    activity: ProposalActivityItem[];
}

export default function ProposalDetail({ proposal, view, error_label: errorLabel, activity }: Props) {
    const { workspace, errors } = usePage<{ workspace: Workspace; errors?: { proposal?: string } }>().props;
    const base = `/w/${workspace.id}/proposals/${proposal.id}`;

    return (
        <WorkspaceLayout title="Propuesta">
            <p className="text-muted">
                <span className="font-medium text-ink">{proposal.merchant_name}</span> · {proposal.status_label} ·{' '}
                {proposal.tax_label}
            </p>

            {errors?.proposal && (
                <p role="alert" className="rounded-lg border border-danger/40 bg-white px-4 py-3 text-danger">
                    {errors.proposal}
                </p>
            )}
            {errorLabel && (
                <p role="alert" className="rounded-lg border border-danger/40 bg-white px-4 py-3 text-danger">
                    {errorLabel}
                </p>
            )}

            {view && (
                <>
                    <section aria-label="El ahorro" className="rounded-lg bg-mint px-5 py-4 text-ink">
                        <p className="text-sm font-medium">Ahorro por mes</p>
                        <p className="text-2xl font-semibold tabular-nums">{view.monthly_label}</p>
                        <p className="mt-1 text-sm">
                            {view.annual_label} · {view.days_label}
                        </p>
                    </section>
                    <p className="text-sm text-muted">
                        {view.situation_label}. {view.situation_detail} Plan: {view.plan_name}.
                    </p>
                    <ProposalTable view={view} disclaimer="No incluye retenciones ni percepciones." />
                </>
            )}

            {proposal.status === 'shared' && proposal.public_url && (
                <section
                    aria-label="Link público"
                    className="space-y-3 rounded-lg border border-muted/30 bg-white px-4 py-4"
                >
                    <p className="font-medium">Link para el comercio</p>
                    <p className="wrap-anywhere text-sm">
                        <a href={proposal.public_url} target="_blank" rel="noopener noreferrer" className={textLink}>
                            {proposal.public_url}
                        </a>
                    </p>
                    {proposal.expires_at_label && (
                        <p className="text-sm text-muted">Vence el {proposal.expires_at_label}.</p>
                    )}
                    <p className="flex flex-wrap gap-3">
                        {proposal.share_url && (
                            <a
                                href={proposal.share_url}
                                target="_blank"
                                rel="noopener noreferrer"
                                className={primaryButton}
                            >
                                Abrir WhatsApp
                            </a>
                        )}
                        <a href={`${base}/pdf`} className={secondaryButton}>
                            Bajar el PDF
                        </a>
                    </p>
                    <p className="text-sm text-muted">
                        Lo que ve el comercio no cambia aunque cambies el plan, el logo o la TNA. Para corregirla,
                        duplicá.
                    </p>
                </section>
            )}

            {proposal.status === 'shared' && (
                <section aria-label="Actividad" className="space-y-2">
                    <h2 className="font-medium">Actividad</h2>
                    {proposal.opens_count > 0 ? (
                        <p className="text-sm text-muted">
                            Se abrió {proposal.opens_count} {proposal.opens_count === 1 ? 'vez' : 'veces'}.
                        </p>
                    ) : (
                        <p className="text-sm text-muted">Todavía no se abrió.</p>
                    )}
                    {activity.length > 0 && (
                        <ol className="space-y-1 text-sm">
                            {activity.map((item, index) => (
                                <li key={index}>
                                    <span className="font-medium">{item.label}</span>{' '}
                                    <span className="text-muted">· {item.when_label}</span>
                                </li>
                            ))}
                        </ol>
                    )}
                </section>
            )}

            {proposal.status_label === 'Dada de baja' && (
                <p role="status" className="rounded-lg border border-muted/30 bg-white px-4 py-3">
                    El link está dado de baja y ya no abre. Duplicá para corregirla o ajustarla.
                </p>
            )}

            <div className="flex flex-wrap gap-3">
                {proposal.status === 'draft' && (
                    <Link href={`${base}/edit`} className={secondaryButton}>
                        Editar borrador
                    </Link>
                )}
                {proposal.status === 'draft' && proposal.can_share && (
                    <Link href={`${base}/share`} method="post" as="button" className={primaryButton}>
                        Compartir por WhatsApp
                    </Link>
                )}
                <Link href={`${base}/duplicate`} method="post" as="button" className={secondaryButton}>
                    Duplicar como borrador
                </Link>
                {proposal.can_revoke && (
                    <Link
                        href={`${base}/revoke`}
                        method="post"
                        as="button"
                        className={`${secondaryButton} text-danger`}
                        aria-label="Dar de baja el link de esta propuesta"
                    >
                        Dar de baja el link
                    </Link>
                )}
            </div>

            {proposal.status === 'shared' && (
                <p className="text-sm text-muted">Una propuesta compartida no se edita. Para corregirla se duplica.</p>
            )}
        </WorkspaceLayout>
    );
}
