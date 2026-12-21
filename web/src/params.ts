import { defineParams } from '@sveltejs/kit/params';

export const params = defineParams({
  language: param => (param === 'en' || param === 'ja' ? param : undefined),
});
