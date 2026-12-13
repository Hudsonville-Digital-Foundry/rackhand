import { router } from '@inertiajs/react';
import { useState } from 'react';

type Method = 'post' | 'put' | 'delete';

/**
 * Sends a form to the app as an Inertia visit and keeps its errors, for forms whose fields need
 * converting first (numbers, blanks as null) so they don't fit useForm.
 */
export function useSend() {
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [processing, setProcessing] = useState(false);

    const send = (method: Method, url: string, data: Record<string, unknown>, onSuccess?: () => void) => {
        setProcessing(true);
        const options = {
            preserveScroll: true,
            onError: (next: Record<string, string>) => setErrors(next),
            onSuccess: () => {
                setErrors({});
                onSuccess?.();
            },
            onFinish: () => setProcessing(false),
        };
        if (method === 'delete') router.delete(url, options);
        else router[method](url, data as never, options);
    };

    return { errors, processing, send, reset: () => setErrors({}) };
}
