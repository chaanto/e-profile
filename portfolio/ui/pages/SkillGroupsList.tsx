import { ResourcePage } from '@plaguin/sdk';
import { skillGroups } from '../api.generated';
import { SECTIONS } from '../sections';

export function SkillGroupsList() {
  return (
    <ResourcePage
      resource={skillGroups}
      title="Portfolio"
      tabs={SECTIONS}
      recordName={{ one: 'skill group', many: 'skill groups' }}
      defaultSort="position"
      searchPlaceholder="Search name"
      allowDelete
      columns={[
        { key: 'position', label: 'Position', sortable: true, numeric: true },
        { key: 'name_en', label: 'Group', render: g => <strong>{g.name_en}</strong> },
        { key: 'span', label: 'Columns', numeric: true },
      ]}
      form={['position', 'span', 'icon', 'name_en', 'name_ja']}
    />
  );
}
