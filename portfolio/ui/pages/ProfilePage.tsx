import { Stack } from '@plaguin/sdk';
import { profile, type Profile } from '../api.generated';
import { listField, ResourceWithLists } from '../forms/ResourceWithLists';
import {
  languageText,
  plainText,
  selfPRText,
  skillLevelText,
  skillLineText,
  type Language,
  type SelfPR,
  type SkillLevelGroup,
  type SkillLine,
} from '../listText';
import { PhotoPanel } from '../panels/PhotoPanel';
import { SECTIONS } from '../sections';

const LISTS = [
  listField<Profile, Language>('languages', languageText),
  listField<Profile, SkillLine>('cv_skill_lines_en', skillLineText),
  listField<Profile, string>('strengths_ja', plainText),
  listField<Profile, SkillLevelGroup>('skill_levels_ja', skillLevelText),
  listField<Profile, SelfPR>('self_pr_ja', selfPRText),
];

export function ProfilePage() {
  return (
    <Stack>
      <ResourceWithLists
        resource={profile}
        title="Portfolio"
        tabs={SECTIONS}
        recordName={{ one: 'profile', many: 'profiles' }}
        allowDelete
        lists={LISTS}
        columns={[
          { key: 'degree_name_en', label: 'Degree', render: p => <strong>{p.degree_name_en}</strong> },
          { key: 'school', label: 'School' },
        ]}
        form={[
          'degree_name_en',
          'degree_name_ja',
          'school',
          'degree_years_en',
          'degree_years_ja',
          'gpa',
          { name: 'cv_summary_en', type: 'textarea' },
        ]}
      />
      <PhotoPanel />
    </Stack>
  );
}
