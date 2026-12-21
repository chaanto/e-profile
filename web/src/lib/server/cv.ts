import { chromium, type Browser, type Route } from 'playwright';
import { forward } from './forward.ts';
import { renderPage } from './page.ts';

// The page is served to Chromium from here instead of over the network. A URL built from the
// request would let a forged Host header choose which page gets printed.
const PRINT_ORIGIN = 'http://cv.invalid';
const LAYOUT_TIMEOUT_MS = 20_000;

let running: Promise<Browser> | undefined;

/** One Chromium for every print, started by the first and again if it ever stops. */
async function printer(): Promise<Browser> {
  const current = await running?.catch(() => undefined);
  if (!current?.isConnected()) running = chromium.launch();
  return running!;
}

async function answerPrint(route: Route, page: string): Promise<void> {
  const { pathname } = new URL(route.request().url());
  if (pathname === '/') return route.fulfill({ contentType: 'text/html; charset=utf-8', body: page });
  if (pathname !== '/photo') return route.fulfill({ status: 404 });
  const photo = await forward('CV: loading the photo', '/photo');
  return route.fulfill({ status: photo.status, contentType: photo.headers.get('content-type') ?? undefined, body: Buffer.from(await photo.arrayBuffer()) });
}

/** Prints the CV in language as an A4 PDF with selectable text. */
export async function printCv(language: 'en' | 'ja'): Promise<Uint8Array<ArrayBuffer>> {
  const html = await renderPage();
  const tab = await (await printer()).newPage();
  try {
    await tab.route(`${PRINT_ORIGIN}/**`, route => answerPrint(route, html));
    await tab.goto(`${PRINT_ORIGIN}/?print=cv&lang=${language}`);
    await tab.waitForSelector('html[data-print=ready], html[data-print=failed]', { state: 'attached', timeout: LAYOUT_TIMEOUT_MS });
    if ((await tab.locator('html').getAttribute('data-print')) !== 'ready') throw new Error(`the ${language} CV could not be laid out`);
    return new Uint8Array(await tab.pdf({ preferCSSPageSize: true, printBackground: true }));
  } finally {
    await tab.close();
  }
}
