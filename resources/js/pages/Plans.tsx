import { Link, usePage } from '@inertiajs/react';

import { dangerButton, primaryButton, secondaryButton, textLink } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { PlanRow, RateView, Workspace } from '../types';

interface Props {
    plans: PlanRow[];
}

function RateList({ rates }: { rates: RateView[] }) {
    if (rates.length === 0) {
        return <p className="text-sm text-muted">Sin tasas cargadas.</p>;
    }
    return (
        <ul className="space-y-1 text-sm tabular-nums">
            {rates.map((rate, index) => (
                <li key={index}>
                    <span className="font-medium">{rate.method_label}</span> · {rate.settlement_label} ·{' '}
                    {rate.fee_label}
                    {rate.financing_label && ` + ${rate.financing_label} financiero`}
                </li>
            ))}
        </ul>
    );
}

export default function Plans({ plans }: Props) {
    const { workspace, is_admin: isAdmin } = usePage<{ workspace: Workspace; is_admin: boolean }>().props;
    const base = `/w/${workspace.id}`;

    return (
        <WorkspaceLayout title="Planes">
            <p className="text-sm text-muted">
                Los planes son lo que ofrece tu red. Los gestores los eligen al armar una propuesta y no los editan.
            </p>

            {isAdmin && (
                <Link href={`${base}/plans/new`} className={primaryButton}>
                    Nuevo plan
                </Link>
            )}

            {plans.length === 0 ? (
                <p role="status" className="rounded-3xl bg-white px-4 py-3">
                    {isAdmin
                        ? 'Todavía no hay planes. Creá el primero para armar propuestas.'
                        : 'Todavía no hay planes cargados. Pedile a un admin que cargue uno.'}
                </p>
            ) : (
                <ul className="space-y-4">
                    {plans.map((plan) => (
                        <li key={plan.id} className="rounded-3xl bg-white p-4">
                            <div className="flex flex-wrap items-baseline justify-between gap-x-4">
                                <h2 className="text-lg font-semibold wrap-anywhere">{plan.name}</h2>
                                <p className="text-sm text-muted">
                                    Abono mensual: <span className="tabular-nums">{plan.terminal_fee_label}</span>
                                    {!plan.active && ' · Archivado'}
                                </p>
                            </div>
                            <div className="mt-3">
                                <RateList rates={plan.rates} />
                            </div>
                            {isAdmin && (
                                <details className="mt-3">
                                    <summary className="py-2 font-medium">Administrar plan</summary>
                                    <div className="mt-4 flex flex-wrap items-center gap-3">
                                        <Link
                                            href={`${base}/plans/${plan.id}/edit`}
                                            className={`${textLink} inline-flex min-h-11 items-center text-sm`}
                                        >
                                            Editar
                                        </Link>
                                        <Link
                                            href={`${base}/plans/${plan.id}/duplicate`}
                                            method="post"
                                            as="button"
                                            className={`${secondaryButton} min-h-10 px-3 text-sm`}
                                        >
                                            Duplicar
                                        </Link>
                                        {plan.active ? (
                                            <Link
                                                href={`${base}/plans/${plan.id}/archive`}
                                                method="post"
                                                as="button"
                                                className={`${dangerButton} min-h-10 px-4 text-sm`}
                                            >
                                                Archivar
                                            </Link>
                                        ) : (
                                            <Link
                                                href={`${base}/plans/${plan.id}/restore`}
                                                method="post"
                                                as="button"
                                                className={`${secondaryButton} min-h-10 px-3 text-sm`}
                                            >
                                                Reactivar
                                            </Link>
                                        )}
                                    </div>
                                </details>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            {isAdmin && (
                <p className="text-sm text-muted">
                    Archivar un plan no cambia las propuestas que ya lo usaron ni los links compartidos.
                </p>
            )}
        </WorkspaceLayout>
    );
}
