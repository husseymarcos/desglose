import { useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import RatesEditor, { emptyRate } from '../components/RatesEditor';
import { Field, primaryButton } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { PresetEdit, RateDraft, Workspace } from '../types';

interface Props {
    preset: PresetEdit | null;
    rates: RateDraft[];
    competitor_suggestions: string[];
    stale_warning?: string | null;
}

export default function PresetForm({
    preset,
    rates,
    competitor_suggestions: suggestions,
    stale_warning: warning,
}: Props) {
    const { workspace } = usePage<{ workspace: Workspace }>().props;
    const action = preset ? `/w/${workspace.id}/presets/${preset.id}` : `/w/${workspace.id}/presets`;
    const { data, setData, post, processing, errors } = useForm({
        competitor: preset?.competitor ?? '',
        terminal_fee: preset?.terminal_fee ?? '',
        source: preset?.source ?? '',
        dated_on: preset?.dated_on ?? '',
        rates: rates.length > 0 ? rates : ([emptyRate] as RateDraft[]),
    });
    const formErrors = errors as unknown as Record<string, string | undefined>;

    function submit(event: FormEvent) {
        event.preventDefault();
        post(action, { preserveScroll: true });
    }

    return (
        <WorkspaceLayout title={preset ? 'Editar preset' : 'Nuevo preset'}>
            <form onSubmit={submit} className="max-w-2xl space-y-6">
                {warning && (
                    <p
                        role="alert"
                        className="rounded-lg border border-danger/40 bg-surface px-4 py-3 text-sm text-danger"
                    >
                        {warning}
                    </p>
                )}
                <Field
                    name="competitor"
                    label="Competidor"
                    list="competitor-suggestions"
                    value={data.competitor}
                    onChange={(event) => setData('competitor', event.target.value)}
                    required
                    hint="Escribí el nombre o elegí una sugerencia."
                    error={errors.competitor}
                />
                <datalist id="competitor-suggestions">
                    {suggestions.map((name) => (
                        <option key={name} value={name} />
                    ))}
                </datalist>
                <Field
                    name="source"
                    label="Fuente de las tasas"
                    value={data.source}
                    onChange={(event) => setData('source', event.target.value)}
                    required
                    hint="Ej.: lista de precios de septiembre de 2026."
                    error={errors.source}
                />
                <Field
                    name="dated_on"
                    label="Fecha de la fuente"
                    type="date"
                    value={data.dated_on}
                    onChange={(event) => setData('dated_on', event.target.value)}
                    required
                    error={errors.dated_on}
                />
                <Field
                    name="terminal_fee"
                    label="Abono mensual de la terminal, en $"
                    inputMode="decimal"
                    value={data.terminal_fee}
                    onChange={(event) => setData('terminal_fee', event.target.value)}
                    hint="Dejalo vacío si no tiene abono."
                    error={errors.terminal_fee}
                />
                <RatesEditor rates={data.rates} onChange={(next) => setData('rates', next)} errors={formErrors} />
                <button type="submit" disabled={processing} className={primaryButton}>
                    Guardar preset
                </button>
            </form>
        </WorkspaceLayout>
    );
}
