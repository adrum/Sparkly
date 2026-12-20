import { Form, Head, usePage } from '@inertiajs/react';
import { Link } from '@inertiajs/react';
import { Button, TextInput } from '@mantine/core';

import DeleteUser from '@/components/delete-user';

import Heading from '@/components/heading';
import { edit, update } from '@/routes/profile';
import type { Auth } from '@/types';
import { send } from '@/routes/verification';

type PageProps = {
  auth: Auth;
};

export default function Profile({
  mustVerifyEmail,
  status,
}: {
  mustVerifyEmail: boolean;
  status?: string;
}) {
  const { auth, passwordLogin } = usePage<PageProps>().props;

  return (
    <>
      <Head title="Profile settings" />

      <h1 className="sr-only">Profile settings</h1>

      <div className="space-y-6">
        <Heading
          variant="small"
          title="Profile"
          description="Update your name and email address"
        />

        <Form
          {...update.form()}
          options={{
            preserveScroll: true,
          }}
          className="space-y-6"
        >
          {({ processing, errors }) => (
            <>
              <div className="grid gap-2">
                <TextInput
                  id="name"
                  className="mt-1 block w-full"
                  label="Name"
                  name="name"
                  defaultValue={auth.user.name}
                  error={errors.name}
                  required
                  autoComplete="name"
                  placeholder="Full name"
                />
              </div>

              <div className="grid gap-2">
                <TextInput
                  id="email"
                  type="email"
                  className="mt-1 block w-full"
                  label="Email address"
                  defaultValue={auth.user.email}
                  name="email"
                  error={errors.email}
                  required
                  autoComplete="username"
                  placeholder="Email address"
                />
              </div>

              {mustVerifyEmail && auth.user.email_verified_at === null && (
                <div>
                  <p className="-mt-4 text-sm text-muted-foreground">
                    Your email address is unverified.{' '}
                    <Link
                      href={send()}
                      as="button"
                      className="text-foreground underline decoration-neutral-300 underline-offset-4 transition-colors duration-300 ease-out hover:decoration-current! dark:decoration-neutral-500"
                    >
                      Click here to re-send the verification email.
                    </Link>
                  </p>

                  {status === 'verification-link-sent' && (
                    <div className="mt-2 text-sm font-medium text-green-600">
                      A new verification link has been sent to your email
                      address.
                    </div>
                  )}
                </div>
              )}

              <div className="flex items-center gap-4">
                <Button
                  type="submit"
                  disabled={processing}
                  data-test="update-profile-button"
                >
                  Save
                </Button>
              </div>
            </>
          )}
        </Form>
      </div>

      {passwordLogin && <DeleteUser />}
    </>
  );
}

Profile.layout = {
  breadcrumbs: [
    {
      title: 'Profile settings',
      href: edit(),
    },
  ],
};
