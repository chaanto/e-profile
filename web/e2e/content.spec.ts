import { execFileSync } from 'node:child_process';
import { expect, type APIRequestContext, type Page } from '@playwright/test';
import type { RoleRecord } from '../src/lib/server/content.ts';
import type { Admin } from './backend.ts';
import { test } from './stack.ts';

const roles = async (admin: Admin) => (await admin.get<{ items: RoleRecord[] }>('/portfolio/roles')).items;
const roleAt = async (admin: Admin, company: string) => (await roles(admin)).find(role => role.company_en === company)!;
const save = (admin: Admin, role: RoleRecord) => admin.send('PUT', `/portfolio/roles/${role.id}`, role);

const experience = (page: Page) => page.locator('#xpPanel');

/** Downloads a CV, and reads its text and how many A4 pages it has. */
async function downloadCv(request: APIRequestContext, language: 'en' | 'ja') {
  const answer = await request.get(`/cv/${language}.pdf`);
  expect(answer.headers()['content-type']).toBe('application/pdf');
  const input = await answer.body();
  const facts = execFileSync('pdfinfo', ['-'], { input, encoding: 'utf8' });
  const text = execFileSync('pdftotext', ['-layout', '-', '-'], { input, encoding: 'utf8' }).normalize('NFKC');
  return { pages: Number(/Pages:\s+(\d+)/.exec(facts)![1]), isA4: /A4/.test(facts), text, flat: text.replace(/\s+/g, '') };
}

test('a role added in the backoffice shows on the page and in both CVs', async ({ page, request, stack }) => {
  // Given a new current role
  const created = await stack.admin.send('POST', '/portfolio/roles', {
    company_en: 'Example Co', company_ja: '例示株式会社', title_en: 'Backend Engineer', title_ja: 'バックエンド職',
    start_month: '2027-01', visible: true, highlights_en: ['Building examples'], highlights_ja: ['例を開発'],
  });
  const { id } = (await created.json()) as { id: string };
  try {
    // When a guest opens the page and downloads both CVs
    await page.goto('/');
    const [english, japanese] = [await downloadCv(request, 'en'), await downloadCv(request, 'ja')];

    // Then the role is first in Experience with "Present", and both CVs have it
    const first = experience(page).getByRole('article').first();
    await expect(first).toContainText('Example Co');
    await expect(first).toContainText('Present');
    expect(english.flat).toContain('ExampleCo');
    expect(japanese.flat).toContain('例示株式会社');
  } finally {
    await stack.admin.send('DELETE', `/portfolio/roles/${id}`);
  }
});

test('a hidden role leaves the page, its source and both CVs, and shortens the years', async ({ page, request, stack }) => {
  // Given Tigernix hidden
  const role = await roleAt(stack.admin, 'Tigernix');
  await save(stack.admin, { ...role, visible: false });
  try {
    // When a guest opens the page and downloads both CVs
    await page.emulateMedia({ reducedMotion: 'reduce' }); // The years show at once instead of counting up
    await page.goto('/');
    const [english, japanese] = [await downloadCv(request, 'en'), await downloadCv(request, 'ja')];

    // Then Experience and the CVs lack it, and the years count from the next role
    await expect(experience(page).getByRole('article')).toHaveCount(4);
    await expect(experience(page)).not.toContainText('Tigernix');
    const years = Math.floor((Date.now() - Date.UTC(2022, 5, 1)) / (365.25 * 24 * 3600 * 1000));
    await expect(page.locator('#bigYears')).toHaveText(`${years}+`);
    expect(english.text).not.toContain('Tigernix');
    expect(japanese.text).not.toContain('Tigernix');
  } finally {
    await save(stack.admin, { ...(await roleAt(stack.admin, 'Tigernix')), visible: true });
  }
});

test('a Japanese text changed in the backoffice leaves the English one as it was', async ({ page, stack }) => {
  // Given a new Japanese text on the Migrations service
  type Card = { id: string; section: string; title_en: string; text_en: string; text_ja: string };
  const { items } = await stack.admin.get<{ items: Card[] }>('/portfolio/cards?page_size=100');
  const card = items.find(item => item.section === 'services' && item.title_en === 'Migrations')!;
  await stack.admin.send('PUT', `/portfolio/cards/${card.id}`, { ...card, text_ja: 'テスト用の説明' });
  await page.goto('/');
  await expect(page.locator('#svc')).toContainText(card.text_en);

  // When a guest switches to Japanese
  await page.getByRole('button', { name: 'Show this page in Japanese' }).click();

  // Then the new text shows
  await expect(page.locator('#svc')).toContainText('テスト用の説明');
});

test('the English CV is two A4 pages with searchable text', async ({ request }) => {
  // Given today's content

  // When a guest downloads the English CV
  const cv = await downloadCv(request, 'en');

  // Then it has two A4 pages, and FastAPI can be found
  expect(cv).toMatchObject({ pages: 2, isA4: true });
  expect(cv.text).toContain('FastAPI');
});

test('the Japanese CV is three A4 pages with its title', async ({ request }) => {
  // Given today's content

  // When a guest downloads the Japanese CV
  const cv = await downloadCv(request, 'ja');

  // Then it has three A4 pages, and its title can be found
  expect(cv).toMatchObject({ pages: 3, isA4: true });
  expect(cv.flat).toContain('職務経歴書');
});

test('the last page of a CV is white below its text', async ({ request }) => {
  // Given today's content, which leaves the last page part empty

  // When a guest downloads the English CV
  const input = await (await request.get('/cv/en.pdf')).body();

  // Then a point near the last page's bottom edge is white
  const picture = execFileSync('pdftoppm', ['-r', '20', '-f', '2', '-l', '2', '-'], { input });
  const nearBottom = Math.floor(picture.length * 0.95);
  expect([...picture.subarray(nearBottom, nearBottom + 3)]).toEqual([255, 255, 255]);
});

test('a CV bullet changed in the backoffice is in the next download', async ({ request, stack }) => {
  // Given a changed Terra bullet
  const role = await roleAt(stack.admin, 'Terra Charge');
  await save(stack.admin, { ...role, cv_bullets_en: ['Built the charger reports page', ...role.cv_bullets_en.slice(1)] });

  // When a guest downloads the English CV
  const cv = await downloadCv(request, 'en');

  // Then it has the new bullet
  expect(cv.text).toContain('Built the charger reports page');
});

test('the uploaded photo replaces the placeholder on the page and in the CV', async ({ page, request, stack }) => {
  // Given the placeholder, until Charlie uploads a photo
  await page.goto('/');
  await expect(page.getByAltText('Illustrated avatar, a placeholder for a photo')).toBeVisible();
  const photo = new FormData();
  photo.append('file', new Blob([new Uint8Array(await page.screenshot({ type: 'jpeg' }))], { type: 'image/jpeg' }), 'charlie.jpg');
  await stack.admin.send('POST', '/portfolio/photo', photo);

  // When a guest opens the page and downloads the English CV
  await page.goto('/');
  const cv = await (await request.get('/cv/en.pdf')).body();

  // Then both show the photo. The placeholder is a drawing, so a picture in the PDF is the photo.
  await expect(page.getByAltText('Charlie Aprilianto')).toBeVisible();
  expect(execFileSync('pdfimages', ['-list', '-'], { input: cv, encoding: 'utf8' })).toMatch(/\bimage\b.*\bjpeg\b/);
});

test("the site's key reaches no browser", async ({ page, stack }) => {
  // Given a guest's browser, with every answer and request it sees kept
  const seen: string[] = [];
  page.on('request', request => seen.push(request.url(), JSON.stringify(request.headers()), request.postData() ?? ''));
  page.on('response', async response => seen.push(JSON.stringify(response.headers()), await response.text().catch(() => '')));

  // When the guest opens the page and it has loaded everything
  await page.goto('/', { waitUntil: 'networkidle' });

  // Then the page was seen, and the key is in none of it
  expect(seen.join('\n')).toContain('Charlie Aprilianto');
  expect(seen.join('\n')).not.toContain(stack.key);
});
