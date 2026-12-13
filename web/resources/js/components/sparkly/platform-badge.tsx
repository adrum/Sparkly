import { IconBrandAndroid, IconBrandApple } from '@tabler/icons-react';
import { platformLabels, variantLabels } from '@/lib/sparkly';
import { Badge } from '@mantine/core';

/**
 * Platform plus variant in one chip — the distinction testers actually care
 * about is "can this land on my phone", not the platform alone.
 */
export function PlatformBadge({
  platform,
  variant,
  size = 'sm',
}: {
  platform: App.Enums.Platform;
  variant?: App.Enums.BuildVariant;
  size?: string;
}) {
  return (
    <Badge
      size={size}
      variant="light"
      color={platform === 'ios' ? 'gray' : 'teal'}
      leftSection={
        platform === 'ios' ? (
          <IconBrandApple className="size-3" />
        ) : (
          <IconBrandAndroid className="size-3" />
        )
      }
    >
      {platformLabels[platform]}
      {variant ? ` ${variantLabels[variant]}` : ''}
    </Badge>
  );
}
