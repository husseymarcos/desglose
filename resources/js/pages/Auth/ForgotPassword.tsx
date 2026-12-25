import { Form, Link } from '@inertiajs/react';

import { Field, primaryButton, textLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function ForgotPassword() {
    return (
        <AuthLayout
            title="Recuperá tu contraseña"
            footer={
                <Link href="/login" className={textLink}>
                    Volver a ingresar
                </Link>
            }
        >
            <Form action="/forgot-password" method="post" className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <Field name="email" label="Correo" type="email" autoComplete="username" error={errors.email} />
                        <button type="submit" disabled={processing} className={`${primaryButton} w-full`}>
                            Mandame el link
                        </button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
