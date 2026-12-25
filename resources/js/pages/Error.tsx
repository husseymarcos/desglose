import { Head } from '@inertiajs/react';

import Brand from '../components/Brand';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    const message = error.status === 404 ? 'No encontramos esa página.' : error.message;

    return (
        <>
            <Head title={`${error.status} · Desglose`} />
            <div className="mx-auto w-full max-w-md px-5 py-8">
                <Brand />
                <main className="py-12">
                    <h1 className="text-3xl font-semibold tracking-tight">{message}</h1>
                    <p className="mt-3 text-muted">Error {error.status}</p>
                </main>
            </div>
        </>
    );
}
