import { Form, Link } from '@inertiajs/react';

import { Field, primaryButton, textLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function ResetPassword({ token, email }: { token: string; email: string }) {
    return (
        <AuthLayout
            title="Elegí una contraseña nueva"
            footer={
                <>
                    ¿El link no anda?{' '}
                    <Link href="/forgot-password" className={textLink}>
                        Pedí otro
                    </Link>
                </>
            }
        >
            <Form
                action="/reset-password"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="space-y-5"
            >
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <Field
                            name="email"
                            label="Correo"
                            type="email"
                            autoComplete="username"
                            defaultValue={email}
                            readOnly
                            error={errors.email}
                        />
                        <Field
                            name="password"
                            label="Contraseña nueva (mínimo 8 caracteres)"
                            type="password"
                            autoComplete="new-password"
                            error={errors.password}
                        />
                        <Field
                            name="password_confirmation"
                            label="Repetí la contraseña"
                            type="password"
                            autoComplete="new-password"
                        />
                        <button type="submit" disabled={processing} className={`${primaryButton} w-full`}>
                            Guardar contraseña
                        </button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
