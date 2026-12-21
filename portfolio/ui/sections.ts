import type { TabLink } from '@plaguin/sdk';

/** The Portfolio app's sections, shown as tabs under the app title on each list page. */
export const SECTIONS: TabLink[] = [
  { to: '/portfolio', label: 'Roles', end: true },
  { to: '/portfolio/projects', label: 'CV projects' },
  { to: '/portfolio/career', label: 'Career' },
  { to: '/portfolio/cards', label: 'Cards' },
  { to: '/portfolio/skills', label: 'Skills' },
  { to: '/portfolio/certificates', label: 'Certificates' },
  { to: '/portfolio/profile', label: 'Profile' },
  { to: '/portfolio/messages', label: 'Messages' },
];
