import { forward } from '#lib/server/forward.ts';

export const GET = () => forward('Page: loading the photo', '/photo');
