import { Head, Link } from '@inertiajs/react';
import { Button, Text, Title } from '@mantine/core';
import { home } from '@/routes';

type Props = {
  error: {
    status: number;
    message: string;
  };
};

export default function Error({ error }: Props) {
  return (
    <>
      <Head title={`${error.status} ${error.message}`} />

      <div className="flex min-h-screen flex-col items-center justify-center gap-4 p-6 text-center">
        <Title order={1} className="text-6xl! font-semibold!">
          {error.status}
        </Title>
        <Text c="dimmed">{error.message}</Text>
        <Button component={Link} href={home().url} variant="default">
          Go home
        </Button>
      </div>
    </>
  );
}
