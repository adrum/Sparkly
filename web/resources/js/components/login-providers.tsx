import { usePage } from '@inertiajs/react';
import { Button, Divider, Stack } from '@mantine/core';
import type { ButtonProps } from '@mantine/core';
import { IconLogin2 } from '@tabler/icons-react';

type Provider = { name: string; label: string; logo: string };

/**
 * A sign-in button for one OpenID Connect provider: {NAME}_LABEL is its whole
 * text and {NAME}_LOGO its icon. A plain link, not an Inertia visit, because
 * the browser has to leave for the provider.
 */
export function ProviderButton({
  provider,
  ...props
}: { provider: Provider } & ButtonProps) {
  return (
    <Button
      component="a"
      href={`/auth/${encodeURIComponent(provider.name)}/redirect`}
      fullWidth
      leftSection={
        provider.logo ? (
          <img
            src={provider.logo}
            alt=""
            aria-hidden="true"
            className="size-5 object-contain"
          />
        ) : (
          <IconLogin2 className="size-4" aria-hidden="true" />
        )
      }
      {...props}
    >
      <span className="truncate">{provider.label}</span>
    </Button>
  );
}

/**
 * The provider buttons, above the email form and divided from it. Renders
 * nothing when OIDC_PROVIDERS is empty.
 */
export function LoginProviders() {
  const { loginProviders, passwordLogin } = usePage().props;

  if (loginProviders.length === 0) {
    return null;
  }

  return (
    <Stack gap="sm">
      {loginProviders.map((provider) => (
        <ProviderButton
          key={provider.name}
          provider={provider}
          variant="default"
          size="md"
        />
      ))}
      {passwordLogin && (
        <Divider
          label="Or continue with email"
          labelPosition="center"
          mt="xs"
        />
      )}
    </Stack>
  );
}
