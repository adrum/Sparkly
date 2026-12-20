import { Head, Link, usePage } from '@inertiajs/react';
import {
  Button,
  Container,
  SimpleGrid,
  Stack,
  Text,
  ThemeIcon,
  Title,
} from '@mantine/core';
import { IconBell, IconDeviceMobile, IconDownload } from '@tabler/icons-react';
import type { Icon } from '@tabler/icons-react';

import AppLogo from '@/components/app-logo';
import AppLogoIcon from '@/components/app-logo-icon';
import { ProviderButton } from '@/components/login-providers';
import { login, register } from '@/routes';

const features: { icon: Icon; title: string; body: string }[] = [
  {
    icon: IconDownload,
    title: 'Install in a tap',
    body: 'Put the newest build of every app on your iPhone, iPad or Android phone straight from the browser, or send it to a Simulator or Emulator.',
  },
  {
    icon: IconBell,
    title: 'Hear about new builds',
    body: 'Watch the apps you test and get a notification as soon as a new build lands, with its release notes.',
  },
  {
    icon: IconDeviceMobile,
    title: 'Add your iPhone once',
    body: 'Install a short profile so your device can be added to ad hoc builds, with no hunting for a UDID.',
  },
];

/** The landing page for people who haven't signed in. */
export default function Welcome() {
  const { name, canRegister, loginProviders, passwordLogin } = usePage().props;

  return (
    <>
      <Head title="Development builds for your team" />

      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <header className="mx-auto flex w-full max-w-[1140px] items-center justify-between px-6 py-5">
          <AppLogo />
          <Button
            component={Link}
            href={login()}
            variant="subtle"
            color="fuchsia"
          >
            Sign in
          </Button>
        </header>

        <main className="flex flex-1 flex-col">
          <Container size="sm" className="py-16 text-center sm:py-24">
            <Stack align="center" gap="lg">
              <div className="flex size-20 items-center justify-center rounded-[22px] bg-linear-to-b from-[#5c1c8c] to-[#d92678] shadow-lg shadow-[#d92678]/25">
                <AppLogoIcon
                  className="size-12 fill-current text-white"
                  aria-hidden="true"
                />
              </div>

              <Title
                order={1}
                className="text-4xl font-semibold tracking-tight text-balance sm:text-5xl"
              >
                Your team's development builds, ready to install
              </Title>

              <Text size="lg" c="dimmed" className="max-w-xl text-pretty">
                {name} lists every iOS and Android build your team publishes, so
                testers can install the right one and know when there's a new
                one.
              </Text>

              <Stack gap="sm" className="w-full max-w-xs pt-2">
                {loginProviders.map((provider) => (
                  <ProviderButton
                    variant="gradient"
                    gradient={{ from: '#5c1c8c', to: '#d92678', deg: 180 }}
                    key={provider.name}
                    provider={provider}
                    size="md"
                  />
                ))}

                {passwordLogin && (
                  <Button
                    component={Link}
                    href={login()}
                    size="md"
                    fullWidth
                    variant={loginProviders.length > 0 ? 'default' : 'gradient'}
                    gradient={{ from: '#5c1c8c', to: '#d92678', deg: 180 }}
                  >
                    {loginProviders.length > 0
                      ? 'Sign in with email'
                      : 'Sign in'}
                  </Button>
                )}

                {canRegister && (
                  <Text size="sm" c="dimmed">
                    New here?{' '}
                    <Link
                      href={register()}
                      className="font-medium text-foreground underline-offset-4 hover:underline"
                    >
                      Create an account
                    </Link>
                  </Text>
                )}
              </Stack>
            </Stack>
          </Container>

          <Container size="lg" className="w-full pb-20">
            <SimpleGrid cols={{ base: 1, md: 3 }} spacing="lg">
              {features.map(({ icon: FeatureIcon, title, body }) => (
                <div
                  key={title}
                  className="rounded-xl border border-border bg-card p-6"
                >
                  <ThemeIcon
                    size={40}
                    radius="md"
                    variant="light"
                    color="fuchsia"
                  >
                    <FeatureIcon className="size-5" aria-hidden="true" />
                  </ThemeIcon>
                  <Title order={3} size="h5" className="mt-4">
                    {title}
                  </Title>
                  <Text size="sm" c="dimmed" className="mt-1.5">
                    {body}
                  </Text>
                </div>
              ))}
            </SimpleGrid>
          </Container>
        </main>

        <footer className="py-8 text-center text-sm text-muted-foreground">
          Powered by{' '}
          <a
            href="https://github.com/adrum/Sparkly"
            className="underline-offset-4 hover:text-foreground hover:underline"
          >
            Sparkly
          </a>
        </footer>
      </div>
    </>
  );
}
