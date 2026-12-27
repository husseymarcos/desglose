import { useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import RatesEditor, { emptyRate } from '../components/RatesEditor';
import { Field, primaryButton } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { PlanEdit, RateDraft, Workspace } from '../types';

interface Props {
    plan: PlanEdit | null;
    rates: RateDraft[];
}

export default function PlanForm({ plan, rates }: Props) {
    const { workspace } = usePage<{ workspace: Workspace }>().props;
    const action = plan ? `/w/${workspace.id}/plans/${plan.id}` : `/w/${workspace.id}/plans`;
    const { data, setData, post, processing, errors } = useForm({
        name: plan?.name ?? '',
        terminal_fee: plan?.terminal_fee ?? '',
        rates: rates.length > 0 ? rates : ([emptyRate] as RateDraft[]),
    });
    const formErrors = errors as unknown as Record<string, string | undefined>;

    function submit(event: FormEvent) {
        event.preventDefault();
        post(action, { preserveScroll: true });
    }

    return (
        <WorkspaceLayout title={plan ? 'Editar plan' : 'Nuevo plan'}>
            <form onSubmit={submit} className="max-w-2xl space-y-6">
                <Field
                    name="name"
                    label="Nombre"
                    value={data.name}
                    onChange={(event) => setData('name', event.target.value)}
                    required
                    error={errors.name}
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
                    Guardar plan
                </button>
            </form>
        </WorkspaceLayout>
    );
}
