import { ResourcePage } from '@plaguin/sdk';
import { cards } from '../api.generated';
import { SECTIONS } from '../sections';

export function CardsList() {
  return (
    <ResourcePage
      resource={cards}
      title="Portfolio"
      tabs={SECTIONS}
      recordName={{ one: 'card', many: 'cards' }}
      defaultSort="position"
      searchPlaceholder="Search title"
      allowDelete
      board="section"
      columns={[
        { key: 'section', label: 'Section' },
        { key: 'position', label: 'Position', sortable: true, numeric: true },
        { key: 'title_en', label: 'Title', render: c => <strong>{c.title_en}</strong> },
      ]}
      form={[
        'section',
        'position',
        'icon',
        'title_en',
        'title_ja',
        { name: 'text_en', type: 'textarea' },
        { name: 'text_ja', type: 'textarea' },
      ]}
    />
  );
}
