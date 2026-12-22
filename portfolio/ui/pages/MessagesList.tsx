import { DataTable, formatDateTime, PageHeader } from '@plaguin/sdk';
import { messages, type Message } from '../api.generated';
import { SECTIONS } from '../sections';

/** What guests sent from the site's contact form, newest first. They are read here, never edited. */
export function MessagesList() {
  return (
    <>
      <PageHeader title="Portfolio" tabs={SECTIONS} />
      <DataTable<Message>
        endpoint={messages.path}
        recordName={{ one: 'message', many: 'messages' }}
        columns={[
          { key: 'created_at', label: 'Received', render: m => formatDateTime(m.created_at) },
          { key: 'name', label: 'Name', render: m => <strong>{m.name}</strong> },
          { key: 'email', label: 'Email', render: m => <a href={`mailto:${m.email}`}>{m.email}</a> },
          { key: 'text', label: 'Message', render: m => <span style={{ whiteSpace: 'pre-wrap' }}>{m.text}</span> },
        ]}
        emptyTitle="No messages yet"
        emptyHint="Messages from the site's contact form show here."
      />
    </>
  );
}
