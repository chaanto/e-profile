import { ResourcePage } from '@plaguin/sdk';
import { certificates } from '../api.generated';
import { SECTIONS } from '../sections';

export function CertificatesList() {
  return (
    <ResourcePage
      resource={certificates}
      title="Portfolio"
      tabs={SECTIONS}
      recordName={{ one: 'certificate', many: 'certificates' }}
      defaultSort="-year"
      searchPlaceholder="Search name"
      allowDelete
      columns={[
        { key: 'year', label: 'Year', sortable: true },
        { key: 'name', label: 'Certificate', sortable: true, render: c => <strong>{c.name}</strong> },
        { key: 'issuer', label: 'Issuer' },
      ]}
      form={['name', 'issuer', 'year']}
    />
  );
}
