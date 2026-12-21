import { ResourcePage } from '@plaguin/sdk';
import { profile } from '../api.generated';
import { SECTIONS } from '../sections';

export function ProfilePage() {
  return (
    <ResourcePage
      resource={profile}
      title="Portfolio"
      tabs={SECTIONS}
      recordName={{ one: 'profile', many: 'profiles' }}
      allowDelete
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
  );
}
