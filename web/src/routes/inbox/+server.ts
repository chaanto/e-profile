import { forward } from '#lib/server/forward.ts';

export const GET = () => forward('Contact: reading the inbox state', '/inbox');
