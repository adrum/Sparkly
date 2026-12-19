import { usePage } from '@inertiajs/react';
import { Button, Divider, Stack } from '@mantine/core';
import { IconLogin2 } from '@tabler/icons-react';

/**
 * One button per OpenID Connect provider in OIDC_PROVIDERS. A plain link,
 * not an Inertia visit: the browser has to leave for the provider.
 */
export function LoginProviders() {
  const { loginProviders } = usePage().props;

  if (loginProviders.length === 0) {
    return null;
  }

  return (
    <Stack gap="sm">
      <Divider label="or" labelPosition="center" />
      {loginProviders.map((provider) => (
        <Button
          key={provider.name}
          component="a"
          href={`/auth/${encodeURIComponent(provider.name)}/redirect`}
          variant="default"
          fullWidth
          leftSection={<IconLogin2 className="size-4" />}
        >
          Continue with {provider.label}
        </Button>
      ))}
    </Stack>
  );
}
