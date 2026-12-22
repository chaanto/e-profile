import { ResourcePage } from '@plaguin/sdk';
import { events } from '../api.generated';
import { SECTIONS } from '../sections';

export function EventsList() {
  return (
    <ResourcePage
      resource={events}
      title="Portfolio"
      tabs={SECTIONS}
      recordName={{ one: 'career event', many: 'career events' }}
      defaultSort="-date"
      searchPlaceholder="Search title"
      allowDelete
      columns={[
        { key: 'date', label: 'Date', sortable: true },
        { key: 'kind', label: 'Kind' },
        { key: 'title_en', label: 'Title', render: e => <strong>{e.title_en}</strong> },
      ]}
      form={['date', 'kind', 'title_en', 'title_ja', { name: 'sub_en', type: 'textarea' }, { name: 'sub_ja', type: 'textarea' }]}
    />
  );
}
