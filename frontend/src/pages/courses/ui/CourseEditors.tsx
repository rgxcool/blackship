import { useQueryClient } from '@tanstack/react-query';
import {
  COURSE_CREATE_FIELDS,
  COURSE_CREATE_TEMPLATE,
  COURSE_UPDATE_FIELDS,
  CREATE_COURSE_PATH,
  buildCourseUpdateBody,
  createCourse,
  deleteCourse,
  deleteCoursePath,
  isDirectoryQueryKey,
  updateCourse,
  updateCoursePath,
  type CourseDetailRecord,
} from '@/shared/api';
import { getProfile } from '@/shared/auth';
import { ActorChip, DeletePanel, UpdatePanel } from '@/shared/ui';
import { RecordForm, type FormField } from '@/shared/ui/RecordForm';

/** How long the "200" response stays visible before the page moves on. */
const AFTER_DELETE_MS = 1200;

const COURSE_FORM: FormField[] = [
  { name: 'title', label: 'Course title', required: true, wide: true },
  { name: 'code', label: 'Course code' },
  { name: 'status', label: 'Status', type: 'select', options: ['DRAFT', 'PUBLISHED'] },
  { name: 'level', label: 'Level' },
  { name: 'degree', label: 'Degree' },
  { name: 'stream', label: 'Stream' },
  { name: 'faculty', label: 'Faculty' },
  { name: 'language', label: 'Language' },
  { name: 'fee_currency', label: 'Fee currency' },
  { name: 'duration', label: 'Duration', type: 'number' },
  { name: 'duration_unit', label: 'Duration unit' },
  { name: 'intakes', label: 'Intakes', type: 'list', wide: true },
  { name: 'is_online', label: 'Offered online', type: 'checkbox' },
  { name: 'interview_required', label: 'Interview required', type: 'checkbox' },
];

function useRefreshDirectory() {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ predicate: (query) => isDirectoryQueryKey(query.queryKey) });
}

function CurrentActor() {
  const profile = getProfile();
  return <ActorChip name={profile?.displayName || profile?.name} email={profile?.email} avatar={profile?.avatar} />;
}

/** Editable JSON for creating a course, sent to the existing endpoint. */
export function CourseCreate() {
  const refresh = useRefreshDirectory();
  return (
    <UpdatePanel
      recordLabel="course"
      actor={<CurrentActor />}
      path={CREATE_COURSE_PATH}
      initialBody={COURSE_CREATE_TEMPLATE}
      fields={COURSE_CREATE_FIELDS}
      onSend={(body) => createCourse(body)}
      onSuccess={refresh}
    />
  );
}

/** Form for common fields, with the JSON editor kept for nested data. */
export function CourseUpdate({ course }: { course: CourseDetailRecord }) {
  const refresh = useRefreshDirectory();
  return (
    <div key={course.id} className="flex flex-col gap-4">
      <RecordForm
        record={course}
        fields={COURSE_FORM}
        onSave={(changes) => updateCourse(course.id, changes, course.created_by_enterprise_id)}
        onSuccess={refresh}
      />
      <details>
        <summary className="cursor-pointer text-sm font-medium text-slate-600">Advanced: edit as JSON</summary>
        <UpdatePanel
          recordLabel="course"
          actor={<CurrentActor />}
          path={updateCoursePath(course.id)}
          initialBody={buildCourseUpdateBody(course)}
          fields={COURSE_UPDATE_FIELDS}
          onSend={(body) => updateCourse(course.id, body, course.created_by_enterprise_id)}
          onSuccess={refresh}
        />
      </details>
    </div>
  );
}

export function CourseDelete({ course, onDeleted }: { course: CourseDetailRecord; onDeleted: () => void }) {
  const refresh = useRefreshDirectory();
  return (
    <DeletePanel
      key={course.id}
      recordLabel="course"
      actor={<CurrentActor />}
      path={deleteCoursePath(course.id)}
      confirmText={course.title}
      onDelete={() => deleteCourse(course.id, course.created_by_enterprise_id)}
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
