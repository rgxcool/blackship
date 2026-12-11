import { useQueryClient } from '@tanstack/react-query';
import {
  DELETE_UNIVERSITY_PATH,
  UNIVERSITY_UPDATE_FIELDS,
  UPDATE_UNIVERSITY_PATH,
  buildUniversityUpdateBody,
  deleteUniversity,
  isDirectoryQueryKey,
  updateUniversity,
  type UniversityRecord,
} from '@/shared/api';
import { getProfile } from '@/shared/auth';
import { ActorChip, DeletePanel, UpdatePanel } from '@/shared/ui';

/** How long the "200" response stays visible before the page moves on. */
const AFTER_DELETE_MS = 1200;

function useRefreshDirectory() {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ predicate: (query) => isDirectoryQueryKey(query.queryKey) });
}

function CurrentActor() {
  const profile = getProfile();
  return <ActorChip name={profile?.displayName || profile?.name} email={profile?.email} avatar={profile?.avatar} />;
}

/** Editable JSON for university updates, sent to the existing endpoint. */
export function UniversityUpdate({ university }: { university: UniversityRecord }) {
  const refresh = useRefreshDirectory();
  return (
    <UpdatePanel
      key={university.id}
      recordLabel="university"
      actor={<CurrentActor />}
      path={UPDATE_UNIVERSITY_PATH}
      initialBody={buildUniversityUpdateBody(university)}
      fields={UNIVERSITY_UPDATE_FIELDS}
      onSend={(body) => updateUniversity(body, university.created_by_enterprise_id)}
      onSuccess={refresh}
    />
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
