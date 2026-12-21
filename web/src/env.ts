import { defineEnvVars } from '@sveltejs/kit/env';

/** Refuses to start without the variable, rather than failing on the first visit. */
const required = (value: string | undefined): string => {
  if (!value) throw new Error('must be set');
  return value;
};

export const variables = defineEnvVars({
  PLAGUIN_URL: { description: 'Where plaguin serves the portfolio app', schema: required },
  PLAGUIN_BACKEND_KEY: { description: "The site's backend key", schema: required },
});
