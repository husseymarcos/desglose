import { Form, Link } from '@inertiajs/react';

import { Field, primaryButton, textLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function Register() {
    return (
        <AuthLayout
            title="Creá tu cuenta"
            footer={
                <>
                    ¿Ya tenés cuenta?{' '}
                    <Link href="/login" className={textLink}>
                        Ingresá
                    </Link>
                </>
            }
        >
            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="space-y-5"
            >
                {({ errors, processing }) => (
                    <>
                        <Field name="name" label="Nombre" autoComplete="name" error={errors.name} />
                        <Field
                            name="workspace"
                            label="Nombre de tu red"
                            hint="Es la marca que van a ver los comercios. La podés cambiar después."
                            autoComplete="organization"
                            error={errors.workspace}
                        />
                        <Field name="email" label="Correo" type="email" autoComplete="username" error={errors.email} />
                        <Field
                            name="password"
                            label="Contraseña (mínimo 8 caracteres)"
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
                            Crear cuenta
                        </button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
