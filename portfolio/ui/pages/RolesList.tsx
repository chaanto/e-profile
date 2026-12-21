import { ResourcePage } from '@plaguin/sdk';
import { roles } from '../api.generated';
import { SECTIONS } from '../sections';

export function RolesList() {
  return (
    <ResourcePage
      resource={roles}
      title="Portfolio"
      tabs={SECTIONS}
      recordName={{ one: 'role', many: 'roles' }}
      defaultSort="-start_month"
      searchPlaceholder="Search company or title"
      defaults={{ visible: true }}
      allowDelete
      columns={[
        { key: 'start_month', label: 'Start', sortable: true },
        { key: 'title_en', label: 'Title', sortable: true, render: r => <strong>{r.title_en}</strong> },
        { key: 'company_en', label: 'Company', sortable: true },
        { key: 'visible', label: 'Shown', render: r => (r.visible ? 'Yes' : 'No') },
      ]}
      form={[
        'company_en',
        'company_ja',
        'title_en',
        'title_ja',
        'official_en',
        'official_ja',
        'place_en',
        'place_ja',
        'mode',
        'start_month',
        'end_month',
        'visible',
        'logo',
        { name: 'cv_summary_ja', type: 'textarea' },
        'business_ja',
      ]}
    />
  );
}
