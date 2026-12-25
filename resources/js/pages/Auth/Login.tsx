import { Form, Link } from '@inertiajs/react';

import { Field, primaryButton, textLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout
            title="Ingresá"
            footer={
                <>
                    ¿No tenés cuenta?{' '}
                    <Link href="/register" className={textLink}>
                        Creá una
                    </Link>
                </>
            }
        >
            <Form action="/login" method="post" resetOnError={['password']} className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <Field name="email" label="Correo" type="email" autoComplete="username" error={errors.email} />
                        <Field
                            name="password"
                            label="Contraseña"
                            type="password"
                            autoComplete="current-password"
                            error={errors.password}
                        />
                        <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
                            <label className="flex min-h-11 items-center gap-2">
                                <input type="checkbox" name="remember" value="1" className="size-4 accent-brand" />
                                Recordarme
                            </label>
                            <Link href="/forgot-password" className={textLink}>
                                Olvidé mi contraseña
                            </Link>
                        </div>
                        <button type="submit" disabled={processing} className={`${primaryButton} w-full`}>
                            Ingresar
                        </button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
