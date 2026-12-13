import { useState } from 'react';

import { Button } from '@/components/ui';

/** A remove button that asks once more before it acts. */
export default function RemoveButton({
    onConfirm,
    label = 'Remove',
    disabled,
}: {
    onConfirm: () => void;
    label?: string;
    disabled?: boolean;
}) {
    const [asking, setAsking] = useState(false);

    if (asking) {
        return (
            <span className="mr-auto flex items-center gap-1">
                <Button variant="destructive" size="sm" onClick={onConfirm} disabled={disabled}>
                    Yes, {label.toLowerCase()}
                </Button>
                <Button variant="ghost" size="sm" onClick={() => setAsking(false)}>
                    Keep
                </Button>
            </span>
        );
    }

    return (
        <Button variant="ghost" size="sm" className="mr-auto text-destructive" onClick={() => setAsking(true)}>
            {label}
        </Button>
    );
}
