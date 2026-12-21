// Turns the portfolio app's records into the content the page and both CVs read.

/** A text in both languages, or one of a record's `<field>_en` and `<field>_ja` pairs. */
export interface Bilingual {
  en: string;
  ja: string;
}

type Pair<Field extends string> = Record<`${Field}_en` | `${Field}_ja`, string>;

export interface RoleRecord
  extends Pair<'company'>, Pair<'title'>, Pair<'official'>, Pair<'place'>, Record<'highlights_en' | 'highlights_ja' | 'cv_bullets_en' | 'stack', string[]> {
  id: string;
  mode: string;
  start_month: string;
  end_month: string;
  visible: boolean;
  logo: string;
  cv_summary_ja: string;
  business_ja: string;
}

export interface RoleProjectRecord {
  role_id: string;
  from_month: string;
  to_month: string;
  title: string;
  items: string[];
  phases: string;
  environment: string;
  member_role: string;
}

export interface EventRecord extends Pair<'title'>, Pair<'sub'> {
  date: string;
  kind: string;
}

export interface CardRecord extends Pair<'title'>, Pair<'text'> {
  section: 'services' | 'problems' | 'how_i_work';
  position: number;
  icon: string;
}

export interface SkillGroupRecord extends Pair<'name'> {
  position: number;
  span: number;
  icon: string;
  sets: (Pair<'label'> & { tools: string[] })[];
}

export interface CertificateRecord {
  name: string;
  issuer: string;
  year: number;
}

export interface ProfileRecord extends Pair<'degree_name'>, Pair<'degree_years'> {
  languages: (Pair<'name'> & Pair<'level'> & { code: string; hello: string; score: number })[];
  school: string;
  gpa: string;
  cv_summary_en: string;
  cv_skill_lines_en: { label: string; tools: string[]; text: string }[];
  strengths_ja: string[];
  skill_levels_ja: { group: string; rows: { tool: string; level: string }[] }[];
  self_pr_ja: { heading: string; text: string }[];
}

export interface PortfolioRecords {
  roles: RoleRecord[];
  roleProjects: RoleProjectRecord[];
  events: EventRecord[];
  cards: CardRecord[];
  skillGroups: SkillGroupRecord[];
  certificates: CertificateRecord[];
  profile: ProfileRecord;
}

const pair = <Field extends string>(record: Pair<Field>, field: Field): Bilingual => ({ en: record[`${field}_en`], ja: record[`${field}_ja`] });

/** A pair left empty in both languages is no text at all. */
const optionalPair = <Field extends string>(record: Pair<Field>, field: Field): Bilingual | null => {
  const text = pair(record, field);
  return text.en || text.ja ? text : null;
};

const WIDE_SPAN = 2; // The skills grid has a class for wide cards only

const byPosition = <Item extends { position: number }>(items: Item[]) => items.toSorted((a, b) => a.position - b.position);

function pageRole(role: RoleRecord) {
  return {
    id: role.id,
    company: pair(role, 'company'),
    logo: role.logo,
    start: role.start_month,
    end: role.end_month || null,
    role: pair(role, 'title'),
    official: optionalPair(role, 'official'),
    place: pair(role, 'place'),
    mode: role.mode || null,
    // A highlight missing in one language shows in the other, rather than as an empty bullet
    highlights: Array.from({ length: Math.max(role.highlights_en.length, role.highlights_ja.length) }, (_, i) => {
      const en = role.highlights_en[i];
      const ja = role.highlights_ja[i];
      return { en: en ?? ja, ja: ja ?? en };
    }),
    stack: role.stack,
  };
}

function pageCards(records: PortfolioRecords, section: CardRecord['section']) {
  return byPosition(records.cards.filter(card => card.section === section)).map(card => ({
    icon: card.icon,
    title: pair(card, 'title'),
    did: pair(card, 'text'),
  }));
}

const roleHistory = (role: RoleRecord, projects: RoleProjectRecord[]) => ({
  biz: role.business_ja || null,
  projects: projects
    .filter(project => project.role_id === role.id)
    .toSorted((a, b) => b.from_month.localeCompare(a.from_month))
    .map(project => ({
      from: project.from_month,
      to: project.to_month || null,
      title: project.title,
      items: project.items,
      phases: project.phases,
      env: project.environment,
      role: project.member_role,
    })),
});

/** What the page shows (C) and what both CVs print (CVC). Hidden roles are left out, so the page's source never holds them. */
export function pageContent(records: PortfolioRecords) {
  const { profile } = records;
  const roles = records.roles.filter(role => role.visible);
  const perRole = <Value>(value: (role: RoleRecord) => Value) => Object.fromEntries(roles.map(role => [role.id, value(role)]));
  const certificates = records.certificates.toSorted((a, b) => a.year - b.year);
  return {
    C: {
      events: records.events.map(event => ({ date: event.date, type: event.kind, title: pair(event, 'title'), sub: optionalPair(event, 'sub') })),
      roles: roles.map(pageRole),
      languages: profile.languages.map(language => ({
        code: language.code,
        hello: language.hello,
        name: pair(language, 'name'),
        level: pair(language, 'level'),
        score: language.score,
      })),
      services: pageCards(records, 'services'),
      problems: pageCards(records, 'problems'),
      leading: pageCards(records, 'how_i_work'),
      skills: byPosition(records.skillGroups).map(group => ({
        span: group.span >= WIDE_SPAN ? group.span : null,
        icon: group.icon,
        group: pair(group, 'name'),
        sets: group.sets.map(set => ({ label: pair(set, 'label'), tools: set.tools })),
      })),
      degree: { name: pair(profile, 'degree_name'), school: profile.school, years: pair(profile, 'degree_years'), gpa: profile.gpa },
      certs: certificates.map(({ name, issuer, year }) => ({ name, issuer, year })),
    },
    CVC: {
      en: { summary: profile.cv_summary_en, roles: perRole(role => role.cv_bullets_en), skills: profile.cv_skill_lines_en },
      ja: {
        summary: perRole(role => role.cv_summary_ja),
        strengths: profile.strengths_ja,
        levels: profile.skill_levels_ja.map(({ group, rows }) => ({ group, rows: rows.map(row => [row.tool, row.level]) })),
        pr: profile.self_pr_ja.map(part => ({ head: part.heading, text: part.text })),
        history: perRole(role => roleHistory(role, records.roleProjects)),
        certs: certificates.toReversed().map(({ name, year }) => `${name}（${year}年）`),
      },
    },
  };
}

const CONTENT_SLOT = '%content%';

/** Writes the content into the page. `<` is escaped so no text can close the script element that holds it. */
export function fillPage(page: string, content: unknown): string {
  const json = JSON.stringify(content).replaceAll('<', '\\u003c');
  return page.replace(CONTENT_SLOT, () => json);
}
