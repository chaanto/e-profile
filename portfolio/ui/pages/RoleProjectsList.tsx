import { ResourcePage } from '@plaguin/sdk';
import { roleProjects } from '../api.generated';
import { useRoles } from '../hooks/roles';
import { SECTIONS } from '../sections';

export function RoleProjectsList() {
  const roles = useRoles();
  return (
    <ResourcePage
      resource={roleProjects}
      title="Portfolio"
      tabs={SECTIONS}
      recordName={{ one: 'CV project', many: 'CV projects' }}
      defaultSort="-from_month"
      searchPlaceholder="Search title"
      allowDelete
      columns={[
        { key: 'from_month', label: 'From', sortable: true },
        { key: 'title', label: 'Project', render: p => <strong>{p.title}</strong> },
        { key: 'role_id', label: 'Role', render: p => roles.byId[p.role_id]?.company_en ?? '…' },
      ]}
      form={[
        { name: 'role_id', options: roles.options },
        'from_month',
        'to_month',
        'title',
        'phases',
        'environment',
        'member_role',
      ]}
    />
  );
}
