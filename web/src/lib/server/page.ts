import { error } from '@sveltejs/kit';
import page from '#lib/page.html?raw';
import { fillPage, pageContent } from './content.ts';
import { readPortfolio } from './plaguin.ts';

const UNAVAILABLE = 503;

/** The whole page with today's content, or a 503 when the portfolio app can't be read. */
export async function renderPage(): Promise<string> {
  try {
    return fillPage(page, pageContent(await readPortfolio()));
  } catch (cause) {
    console.error('Page: reading the content failed', { cause });
    error(UNAVAILABLE, 'This page is not available right now. Please try again in a few minutes.');
  }
}
