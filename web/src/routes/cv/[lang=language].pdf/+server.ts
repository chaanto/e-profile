import { printCv } from '#lib/server/cv.ts';

export async function GET({ params }) {
  return new Response(await printCv(params.lang), {
    headers: {
      'content-type': 'application/pdf',
      'content-disposition': `attachment; filename="Charlie-Aprilianto-CV-${params.lang}.pdf"`,
    },
  });
}
