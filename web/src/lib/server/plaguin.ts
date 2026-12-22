// The one place that talks to the portfolio app in plaguin, with the site's backend key.
import { PLAGUIN_BACKEND_KEY, PLAGUIN_URL } from '$app/env/private';
import type { PortfolioRecords } from './content.ts';

const PAGE_SIZE = '100';
const TIMEOUT_MS = 10_000;

/** Sends a request to the portfolio app. Its answer is returned whatever the status. */
export function askPortfolio(path: string, init: RequestInit = {}): Promise<Response> {
  const headers = new Headers(init.headers);
  headers.set('Authorization', `Bearer ${PLAGUIN_BACKEND_KEY}`);
  return fetch(new URL(`/api/v1/portfolio${path}`, PLAGUIN_URL), { ...init, headers, signal: AbortSignal.timeout(TIMEOUT_MS) });
}

/** Every record of a content resource, page by page. */
async function listAll<Item>(resource: string): Promise<Item[]> {
  const items: Item[] = [];
  let after: string | undefined;
  do {
    const query = new URLSearchParams({ page_size: PAGE_SIZE, ...(after && { after }) });
    const answer = await askPortfolio(`/${resource}?${query}`);
    if (!answer.ok) throw new Error(`portfolio ${resource} answered ${answer.status}: ${await answer.text()}`);
    const page = (await answer.json()) as { items: Item[]; next?: string };
    items.push(...page.items);
    after = page.next || undefined;
  } while (after);
  return items;
}

/** Reads all the content the page and CVs show. */
export async function readPortfolio(): Promise<PortfolioRecords> {
  const [roles, roleProjects, events, cards, skillGroups, certificates, profiles] = await Promise.all([
    listAll<PortfolioRecords['roles'][number]>('roles'),
    listAll<PortfolioRecords['roleProjects'][number]>('role_projects'),
    listAll<PortfolioRecords['events'][number]>('events'),
    listAll<PortfolioRecords['cards'][number]>('cards'),
    listAll<PortfolioRecords['skillGroups'][number]>('skill_groups'),
    listAll<PortfolioRecords['certificates'][number]>('certificates'),
    listAll<PortfolioRecords['profile']>('profile'),
  ]);
  const [profile] = profiles;
  if (!profile) throw new Error('the portfolio app holds no profile record');
  return { roles, roleProjects, events, cards, skillGroups, certificates, profile };
}
