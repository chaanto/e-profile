import { useMemo } from 'react';
import { useFetch, type Page } from '@plaguin/sdk';
import { roles, type Role } from '../api.generated';

/** Every role, newest first, to pick and name a project's role. A portfolio holds a handful. */
export function useRoles() {
  const { data, loading } = useFetch<Page<Role>>(roles.path, { page_size: 100, sort: '-start_month' });
  return useMemo(() => {
    const all = data?.items ?? [];
    return {
      options: all.map(r => ({ value: r.id, label: `${r.company_en}: ${r.title_en}` })),
      byId: Object.fromEntries(all.map(r => [r.id, r])) as Record<string, Role>,
      loading,
    };
  }, [data, loading]);
}
