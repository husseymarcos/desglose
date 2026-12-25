import { Link } from '@inertiajs/react';

export default function Brand() {
    return (
        <Link href="/" className="inline-flex items-center gap-2.5 text-lg font-semibold">
            <img src="/icon-192.png" alt="" width={36} height={36} className="rounded-lg" />
            Desglose
        </Link>
    );
}
