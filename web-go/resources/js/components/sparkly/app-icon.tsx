import { cn } from '@/lib/utils';

/**
 * An app's icon, falling back to its initials when the bucket has no
 * `icon.png` — most apps will not have one on day one.
 */
export function AppIcon({
  name,
  iconUrl,
  size = 48,
  className,
}: {
  name: string;
  iconUrl: string | null;
  size?: number;
  className?: string;
}) {
  const initials = name
    .replace(/^com\.[^.]+\./, '')
    .split(/[\s.\-_]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0]?.toUpperCase())
    .join('');

  if (iconUrl) {
    return (
      <img
        src={iconUrl}
        alt=""
        width={size}
        height={size}
        loading="lazy"
        className={cn(
          'shrink-0 rounded-[22%] border border-border object-cover',
          className,
        )}
        style={{ width: size, height: size }}
      />
    );
  }

  return (
    <div
      aria-hidden
      className={cn(
        'flex shrink-0 items-center justify-center rounded-[22%] border border-border bg-muted font-semibold text-muted-foreground',
        className,
      )}
      style={{ width: size, height: size, fontSize: size * 0.34 }}
    >
      {initials || '?'}
    </div>
  );
}
