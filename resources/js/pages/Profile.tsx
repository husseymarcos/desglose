import { Form, usePage } from '@inertiajs/react';

import { Field, primaryButton } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { Workspace } from '../types';

export default function Profile({ whatsapp }: { whatsapp: string }) {
    const { workspace } = usePage<{ workspace: Workspace }>().props;

    return (
        <WorkspaceLayout title="Mi WhatsApp">
            <Form
                key={whatsapp}
                action={`/w/${workspace.id}/profile`}
                method="post"
                options={{ preserveScroll: true }}
                className="max-w-md space-y-5"
            >
                {({ errors, processing }) => (
                    <>
                        <Field
                            name="whatsapp"
                            label="Número"
                            type="tel"
                            autoComplete="tel"
                            hint="Los comercios te van a escribir acá. Ponelo con código de área, por ejemplo 11 5555 0142."
                            defaultValue={whatsapp}
                            error={errors.whatsapp}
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
