import { Link, usePage } from '@inertiajs/react';

import { primaryButton, secondaryButton, textLink } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { PresetRow, RateView, Workspace } from '../types';

interface Props {
    presets: PresetRow[];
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

export default function Presets({ presets }: Props) {
    const { workspace, is_admin: isAdmin } = usePage<{ workspace: Workspace; is_admin: boolean }>().props;
    const base = `/w/${workspace.id}`;

    return (
        <WorkspaceLayout title="Presets">
            <p className="text-sm text-muted">
                Los presets son tasas de la competencia con su fuente y fecha. Sirven de punto de partida cuando no hay
                liquidación: siempre se muestran como estimados. Los gestores los ven y los pueden corregir al armar una
                propuesta, pero no editar acá.
            </p>

            {isAdmin && (
                <Link href={`${base}/presets/new`} className={primaryButton}>
                    Nuevo preset
                </Link>
            )}

            {presets.length === 0 ? (
                <p role="status" className="rounded-3xl bg-white px-4 py-3">
                    {isAdmin
                        ? 'Todavía no hay presets cargados. Cargá uno con la fuente y la fecha de las tasas.'
                        : 'Todavía no hay presets cargados. Pedile a un admin que cargue uno.'}
                </p>
            ) : (
                <ul className="space-y-4">
                    {presets.map((preset) => (
                        <li key={preset.id} className="rounded-3xl bg-white p-4">
                            <div className="flex flex-wrap items-baseline justify-between gap-x-4">
                                <h2 className="text-lg font-semibold wrap-anywhere">{preset.competitor}</h2>
                                <p className="text-sm text-muted">
                                    Abono mensual: <span className="tabular-nums">{preset.terminal_fee_label}</span>
                                    {!preset.active && ' · Archivado'}
                                </p>
                            </div>
                            <p className="mt-1 text-sm text-muted wrap-anywhere">
                                Fuente: {preset.source} · {preset.dated_on_label}
                            </p>
                            {preset.stale_warning && (
                                <p
                                    role="alert"
                                    className="mt-2 rounded-lg border border-danger/40 bg-surface px-3 py-2 text-sm text-danger"
                                >
                                    {preset.stale_warning}
                                </p>
                            )}
                            <div className="mt-3">
                                <RateList rates={preset.rates} />
                            </div>
                            {isAdmin && (
                                <details className="mt-3">
                                    <summary className="py-2 font-medium">Administrar preset</summary>
                                    <div className="mt-4 flex flex-wrap items-center gap-3">
                                        <Link
                                            href={`${base}/presets/${preset.id}/edit`}
                                            className={`${textLink} inline-flex min-h-11 items-center text-sm`}
                                        >
                                            Editar
                                        </Link>
                                        <Link
                                            href={`${base}/presets/${preset.id}/duplicate`}
                                            method="post"
                                            as="button"
                                            className={`${secondaryButton} min-h-10 px-3 text-sm`}
                                        >
                                            Duplicar
                                        </Link>
                                        {preset.active ? (
                                            <Link
                                                href={`${base}/presets/${preset.id}/archive`}
                                                method="post"
                                                as="button"
                                                className={`${secondaryButton} min-h-10 px-3 text-sm text-danger`}
                                            >
                                                Archivar
                                            </Link>
                                        ) : (
                                            <Link
                                                href={`${base}/presets/${preset.id}/restore`}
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
                    Un preset con más de 90 días avisa para que lo revises. Archivar un preset no cambia las propuestas
                    que ya lo usaron.
                </p>
            )}
        </WorkspaceLayout>
    );
}
