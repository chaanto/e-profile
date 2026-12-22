import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fillPage, pageContent, type PortfolioRecords, type RoleRecord } from './content.ts';

const role = (changes: Partial<RoleRecord>): RoleRecord => ({
  id: 'r1',
  company_en: 'Example Co',
  company_ja: '例社',
  title_en: 'Engineer',
  title_ja: 'エンジニア',
  official_en: '',
  official_ja: '',
  place_en: 'Tokyo, Japan',
  place_ja: '東京',
  mode: '',
  start_month: '2024-07',
  end_month: '',
  visible: true,
  logo: '',
  stack: [],
  highlights_en: [],
  highlights_ja: [],
  cv_bullets_en: [],
  cv_summary_ja: '',
  business_ja: '',
  ...changes,
});

const records = (changes: Partial<PortfolioRecords>): PortfolioRecords => ({
  roles: [],
  roleProjects: [],
  events: [],
  cards: [],
  skillGroups: [],
  certificates: [],
  profile: {
    languages: [],
    degree_name_en: '',
    degree_name_ja: '',
    degree_years_en: '',
    degree_years_ja: '',
    school: '',
    gpa: '',
    cv_summary_en: '',
    cv_skill_lines_en: [],
    strengths_ja: [],
    skill_levels_ja: [],
    self_pr_ja: [],
  },
  ...changes,
});

test('a hidden role is nowhere in the content, so the page source never holds it', () => {
  // Given a shown role, and a hidden one with a CV bullet and a project
  const hidden = role({ id: 'r2', company_en: 'Hidden Co', visible: false, cv_bullets_en: ['Secret bullet'] });
  const project = { role_id: 'r2', from_month: '2020-01', to_month: '', title: 'Secret project', items: [], phases: '', environment: '', member_role: '' };

  // When the content is built
  const content = JSON.stringify(pageContent(records({ roles: [role({}), hidden], roleProjects: [project] })));

  // Then only the shown role is in it
  assert.match(content, /Example Co/);
  assert.doesNotMatch(content, /Hidden Co|Secret/);
});

test('a highlight missing in one language falls back to the other', () => {
  // Given two English highlights and one Japanese
  const roles = [role({ highlights_en: ['Built A', 'Built B'], highlights_ja: ['Aを開発'] })];

  // When the content is built
  const [shown] = pageContent(records({ roles })).C.roles;

  // Then the second shows in English on the Japanese page too
  assert.deepEqual(shown.highlights, [
    { en: 'Built A', ja: 'Aを開発' },
    { en: 'Built B', ja: 'Built B' },
  ]);
});

test('cards go to their own section in position order', () => {
  // Given cards of two sections, out of order
  const card = (section: 'services' | 'problems', position: number, title: string) => ({
    section,
    position,
    icon: 'code',
    title_en: title,
    title_ja: title,
    text_en: '',
    text_ja: '',
  });

  // When the content is built
  const { C } = pageContent(records({ cards: [card('services', 2, 'Second'), card('problems', 1, 'Problem'), card('services', 1, 'First')] }));

  // Then each section holds its own, by position
  assert.deepEqual(
    [C.services, C.problems, C.leading].map(cards => cards.map(c => c.title.en)),
    [['First', 'Second'], ['Problem'], []],
  );
});

test('content that closes a script element stays inside the data', () => {
  // Given a text with a closing script tag and a replacement pattern
  const text = "</script><script>alert(1)</script> $& $'";

  // When it is written into the page
  const page = fillPage('<script type="application/json">%content%</script>', { text });

  // Then the page still has one script element, whose data reads back unchanged
  assert.equal(page.match(/<\/script>/g)?.length, 1);
  assert.deepEqual(JSON.parse(page.slice(page.indexOf('>') + 1, page.lastIndexOf('</script>'))), { text });
});
