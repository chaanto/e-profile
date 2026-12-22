import { useState } from 'react';
import {
  ApiError,
  Button,
  Can,
  fieldLabel,
  Form,
  Modal,
  resourceClient,
  ResourcePage,
  type Field,
  type ResourceDef,
  type ResourcePageProps,
  type Values,
} from '@plaguin/sdk';
import { ListTextError, type ListText } from '../listText';

/** One list field of a record, and how it is written as text. */
export interface ListField<T> {
  name: keyof T & string;
  hint: string;
  toText: (record: T) => string;
  fromText: (typed: string) => unknown[];
}

/** Pairs a list field with its text form. The generated types leave a list's items unknown, so the caller names them. */
export function listField<T, Item>(name: keyof T & string, text: ListText<Item>): ListField<T> {
  return { name, hint: text.hint, toText: record => text.toText(record[name] as Item[]), fromText: text.fromText };
}

const UNREADABLE = 'Some lines could not be read. Check the highlighted fields.';

/** Reads every typed list, or throws the form's error naming each field with a line it can't read. */
function readLists<T, I>(lists: ListField<T>[], typed: Values): Partial<I> {
  const read: Values = {};
  const problems: Record<string, string> = {};
  for (const { name, fromText } of lists) {
    try {
      read[name] = fromText(String(typed[name] ?? ''));
    } catch (err) {
      if (!(err instanceof ListTextError)) throw err;
      problems[name] = err.message;
    }
  }
  if (Object.keys(problems).length > 0) throw new ApiError(400, 'invalid_input', UNREADABLE, problems);
  return read as Partial<I>;
}

const textFields = <T, I>(resource: ResourceDef<T, I>, lists: ListField<T>[]): Field[] =>
  lists.map(({ name, hint }) => ({
    name,
    label: fieldLabel(resource.fields[name], name),
    type: 'textarea',
    wide: true,
    help: hint,
  }));

/** A resource's page whose rows also offer "Edit lists": the kit's own form has no input for a list of free texts. */
export function ResourceWithLists<T extends { id: string }, I>({ lists, ...page }: ResourcePageProps<T, I> & { lists: ListField<T>[] }) {
  const { resource, recordName } = page;
  const [editing, setEditing] = useState<{ record: T; reload: () => void } | null>(null);
  const close = () => setEditing(null);
  return (
    <>
      <ResourcePage
        {...page}
        rowActions={(record, reload) => (
          <Can permission={resource.permissions.update}>
            <Button size="sm" onClick={() => setEditing({ record, reload })}>
              Edit lists
            </Button>
          </Can>
        )}
      />
      <Modal open={editing !== null} onClose={close} title={`Edit ${recordName.one} lists`} size="lg">
        {editing && (
          <Form<T>
            fields={textFields(resource, lists)}
            initialValues={Object.fromEntries(lists.map(({ name, toText }) => [name, toText(editing.record)]))}
            onSubmit={async (typed, { requestId }) =>
              resourceClient(resource).update(editing.record, readLists<T, I>(lists, typed), { requestId })
            }
            successMessage="Lists saved"
            failureMessage="Couldn't save the lists"
            onSuccess={() => {
              close();
              editing.reload();
            }}
            onCancel={close}
          />
        )}
      </Modal>
    </>
  );
}
