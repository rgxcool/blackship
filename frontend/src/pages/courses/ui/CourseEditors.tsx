import { useQueryClient } from '@tanstack/react-query';
import {
  COURSE_UPDATE_FIELDS,
  buildCourseUpdateBody,
  deleteCourse,
  deleteCoursePath,
  isDirectoryQueryKey,
  updateCourse,
  updateCoursePath,
  type CourseDetailRecord,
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

/** Editable JSON for course updates, sent to the existing endpoint. */
export function CourseUpdate({ course }: { course: CourseDetailRecord }) {
  const refresh = useRefreshDirectory();
  return (
    <UpdatePanel
      key={course.id}
      recordLabel="course"
      actor={<CurrentActor />}
      path={updateCoursePath(course.id)}
      initialBody={buildCourseUpdateBody(course)}
      fields={COURSE_UPDATE_FIELDS}
      onSend={(body) => updateCourse(course.id, body, course.created_by_enterprise_id)}
      onSuccess={refresh}
    />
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
