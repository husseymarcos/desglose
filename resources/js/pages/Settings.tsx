import { Form, Link, usePage } from '@inertiajs/react';

import { Field, primaryButton, textLink } from '../components/ui';
import WorkspaceMark from '../components/WorkspaceMark';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { Workspace } from '../types';

interface Props {
    whatsapp: string;
    validity_days: number;
    reference_rate: string;
}

export default function Settings({ whatsapp, validity_days: validityDays, reference_rate: referenceRate }: Props) {
    const { workspace } = usePage<{ workspace: Workspace }>().props;
    const path = `/w/${workspace.id}/settings`;

    return (
        <WorkspaceLayout title="Ajustes">
            <section aria-label="Así se ve tu marca">
                <p className="text-sm font-medium">Así se ve tu marca</p>
                <div className="mt-2 flex flex-wrap items-center gap-4 rounded-lg border border-muted/30 bg-white p-4">
                    <WorkspaceMark workspace={workspace} />
                    <span className="min-w-0 font-semibold wrap-anywhere">{workspace.name}</span>
                    <span
                        className="rounded-lg px-4 py-2.5 text-sm font-medium"
                        style={{ backgroundColor: workspace.color, color: workspace.text_color }}
                    >
                        Avanzar por WhatsApp
                    </span>
                </div>
                {workspace.logo_url && (
                    <Link
                        href={`${path}/logo`}
                        method="delete"
                        as="button"
                        preserveScroll
                        className={`${textLink} min-h-11 text-sm`}
                    >
                        Quitar logo
                    </Link>
                )}
            </section>

            <Form
                key={`${whatsapp} ${referenceRate}`}
                action={path}
                method="post"
                options={{ preserveScroll: true }}
                resetOnSuccess={['logo']}
                className="max-w-md space-y-5"
            >
                {({ errors, processing }) => (
                    <>
                        <Field name="name" label="Nombre" defaultValue={workspace.name} error={errors.name} />
                        <Field
                            name="logo"
                            label="Logo"
                            type="file"
                            accept="image/png,image/jpeg,image/webp"
                            hint="PNG, JPG o WebP, hasta 2 MB."
                            error={errors.logo}
                        />
                        <Field
                            name="brand_color"
                            label="Color"
                            type="color"
                            defaultValue={workspace.color}
                            hint="Si es muy claro para texto blanco, usamos texto negro."
                            error={errors.brand_color}
                        />
                        <Field
                            name="whatsapp"
                            label="WhatsApp de la red"
                            type="tel"
                            defaultValue={whatsapp}
                            hint="Se usa cuando el gestor no tiene número."
                            error={errors.whatsapp}
                        />
                        <Field
                            name="validity_days"
                            label="Validez de las propuestas, en días"
                            type="number"
                            min={1}
                            max={365}
                            defaultValue={validityDays}
                            error={errors.validity_days}
                        />
                        <Field
                            name="reference_rate"
                            label="TNA de referencia, en %"
                            inputMode="decimal"
                            defaultValue={referenceRate}
                            hint="Con esta tasa se calcula lo que cuesta esperar la acreditación."
                            error={errors.reference_rate}
                        />
                        <button type="submit" disabled={processing} className={primaryButton}>
                            Guardar
                        </button>
                    </>
                )}
            </Form>
        </WorkspaceLayout>
    );
}
