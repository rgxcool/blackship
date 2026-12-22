import { useQueryClient } from '@tanstack/react-query';
import {
  CREATE_UNIVERSITY_PATH,
  DELETE_UNIVERSITY_PATH,
  UNIVERSITY_CREATE_FIELDS,
  UNIVERSITY_CREATE_TEMPLATE,
  UNIVERSITY_UPDATE_FIELDS,
  UPDATE_UNIVERSITY_PATH,
  buildUniversityUpdateBody,
  createUniversity,
  deleteUniversity,
  isDirectoryQueryKey,
  updateUniversity,
  type UniversityRecord,
} from '@/shared/api';
import { getProfile } from '@/shared/auth';
import { ActorChip, DeletePanel, UpdatePanel } from '@/shared/ui';
import { RecordForm, type FormField } from '@/shared/ui/RecordForm';

/** How long the "200" response stays visible before the page moves on. */
const AFTER_DELETE_MS = 1200;

const UNIVERSITY_FORM: FormField[] = [
  { name: 'name', label: 'University name', required: true, wide: true },
  { name: 'status', label: 'Status', type: 'select', options: ['DRAFT', 'PUBLISHED'] },
  { name: 'created_by_enterprise_name', label: 'Partner name' },
  { name: 'website', label: 'Website' },
  { name: 'email', label: 'Email' },
  { name: 'logo_url', label: 'Logo URL', wide: true },
  { name: 'location', label: 'Location' },
  { name: 'state', label: 'State' },
  { name: 'education_levels', label: 'Education levels', type: 'list', wide: true },
  { name: 'basic_description', label: 'Description', type: 'textarea', wide: true },
];

function useRefreshDirectory() {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ predicate: (query) => isDirectoryQueryKey(query.queryKey) });
}

function CurrentActor() {
  const profile = getProfile();
  return <ActorChip name={profile?.displayName || profile?.name} email={profile?.email} avatar={profile?.avatar} />;
}

/** Editable JSON for creating a university, sent to the existing endpoint. */
export function UniversityCreate() {
  const refresh = useRefreshDirectory();
  return (
    <UpdatePanel
      recordLabel="university"
      actor={<CurrentActor />}
      path={CREATE_UNIVERSITY_PATH}
      initialBody={UNIVERSITY_CREATE_TEMPLATE}
      fields={UNIVERSITY_CREATE_FIELDS}
      onSend={(body) => createUniversity(body)}
      onSuccess={refresh}
    />
  );
}

/** Form for common fields, with the JSON editor kept for nested data. */
export function UniversityUpdate({ university }: { university: UniversityRecord }) {
  const refresh = useRefreshDirectory();
  return (
    <div key={university.id} className="flex flex-col gap-4">
      <RecordForm
        record={university}
        fields={UNIVERSITY_FORM}
        onSave={(changes) => updateUniversity({ id: university.id, ...changes }, university.created_by_enterprise_id)}
        onSuccess={refresh}
      />
      <details>
        <summary className="cursor-pointer text-sm font-medium text-slate-600">Advanced: edit as JSON</summary>
        <UpdatePanel
          recordLabel="university"
          actor={<CurrentActor />}
          path={UPDATE_UNIVERSITY_PATH}
          initialBody={buildUniversityUpdateBody(university)}
          fields={UNIVERSITY_UPDATE_FIELDS}
          onSend={(body) => updateUniversity(body, university.created_by_enterprise_id)}
          onSuccess={refresh}
        />
      </details>
    </div>
  );
}

export function UniversityDelete({ university, onDeleted }: { university: UniversityRecord; onDeleted: () => void }) {
  const refresh = useRefreshDirectory();
  return (
    <DeletePanel
      key={university.id}
      recordLabel="university"
      actor={<CurrentActor />}
      path={DELETE_UNIVERSITY_PATH}
      body={{ id: university.id }}
      confirmText={university.name}
      onDelete={() => deleteUniversity(university.id, university.created_by_enterprise_id)}
      onSuccess={() => {
        window.setTimeout(() => {
          // leave the record first, so it is not refetched after being deleted
          onDeleted();
          refresh();
        }, AFTER_DELETE_MS);
      }}
    />
  );
}
