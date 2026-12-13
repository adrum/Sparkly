/**
 * Minimal JSON helper for the few endpoints that answer with data rather than
 * an Inertia page — installs and push subscriptions.
 */

function csrfToken(): string {
  const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

  return match ? decodeURIComponent(match[1]) : '';
}

export class HttpError extends Error {
  constructor(
    message: string,
    public readonly status: number,
  ) {
    super(message);
    this.name = 'HttpError';
  }
}

export async function sendJson<T>(
  method: string,
  url: string,
  body?: Record<string, unknown>,
): Promise<T> {
  const response = await fetch(url, {
    method,
    credentials: 'same-origin',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
      'X-Requested-With': 'XMLHttpRequest',
      'X-XSRF-TOKEN': csrfToken(),
    },
    body: body ? JSON.stringify(body) : undefined,
  });

  const payload = await response.json().catch(() => null);

  if (!response.ok) {
    throw new HttpError(
      (payload as { message?: string } | null)?.message ??
        'Something went wrong.',
      response.status,
    );
  }

  return payload as T;
}
