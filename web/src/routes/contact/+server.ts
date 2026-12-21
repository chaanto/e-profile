import { forward } from '#lib/server/forward.ts';

/** Passes a guest's message on, with their address, which the hourly limit counts by. */
export async function POST({ request, getClientAddress }) {
  return forward('Contact: sending a message', '/messages', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Idempotency-Key': request.headers.get('Idempotency-Key') ?? crypto.randomUUID(),
      'X-Forwarded-For': getClientAddress(),
    },
    body: await request.text(),
  });
}
