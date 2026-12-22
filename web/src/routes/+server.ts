import { renderPage } from '#lib/server/page.ts';

export async function GET() {
  return new Response(await renderPage(), { headers: { 'content-type': 'text/html; charset=utf-8' } });
}
