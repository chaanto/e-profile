import { skillGroups, type SkillGroup } from '../api.generated';
import { listField, ResourceWithLists } from '../forms/ResourceWithLists';
import { skillSetText, type SkillSet } from '../listText';
import { SECTIONS } from '../sections';

const LISTS = [listField<SkillGroup, SkillSet>('sets', skillSetText)];

export function SkillGroupsList() {
  return (
    <ResourceWithLists
      resource={skillGroups}
      title="Portfolio"
      tabs={SECTIONS}
      recordName={{ one: 'skill group', many: 'skill groups' }}
      defaultSort="position"
      searchPlaceholder="Search name"
      allowDelete
      lists={LISTS}
      columns={[
        { key: 'position', label: 'Position', sortable: true, numeric: true },
        { key: 'name_en', label: 'Group', render: g => <strong>{g.name_en}</strong> },
        { key: 'span', label: 'Columns', numeric: true },
      ]}
      form={['position', 'span', 'icon', 'name_en', 'name_ja']}
    />
  );
}
