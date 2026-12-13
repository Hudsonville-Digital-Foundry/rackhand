import { Form } from '@inertiajs/react';

import { Button, Card, CardContent, Field, inputClass } from '@/components/ui';
import GuestLayout from '@/layouts/GuestLayout';

export default function Start() {
    return (
        <GuestLayout title="Set up Rackhand" heading="Set up Rackhand">
            <p className="-mt-3 mb-6 text-center text-sm text-muted-foreground">
                Make the first login. You can add more people, sites and single sign-on later.
            </p>
            <Card>
                <CardContent>
                    <Form action="/start" method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <Field label="Your name" error={errors.name}>
                                    <input name="name" autoComplete="name" autoFocus className={inputClass} />
                                </Field>
                                <Field label="Email" error={errors.email}>
                                    <input type="email" name="email" autoComplete="username" className={inputClass} />
                                </Field>
                                <Field label="Password" hint="At least 12 characters." error={errors.password}>
                                    <input
                                        type="password"
                                        name="password"
                                        autoComplete="new-password"
                                        className={inputClass}
                                    />
                                </Field>
                                <Field
                                    label="Where's your lab?"
                                    hint="The first site, such as Home or Basement."
                                    error={errors.site}
                                >
                                    <input name="site" defaultValue="Home" className={inputClass} />
                                </Field>
                                <Button type="submit" disabled={processing} className="w-full">
                                    Set up
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </GuestLayout>
    );
}
