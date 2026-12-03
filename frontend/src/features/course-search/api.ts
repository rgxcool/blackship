import type {
  CourseDirectoryResult,
  CourseFiltersValue,
  CourseSort,
} from '@/entities/course';
import { fetchCourseDirectory as fetchGeneratedCourseDirectory } from '@/features/course/api';

/**
 * Compatibility adapter for the existing Course search feature.
 * New code should use the `useCourseDirectory` hook from `@/features/course`.
 */
export async function fetchCourseDirectory(
  search: string,
  filters: CourseFiltersValue,
  sort: CourseSort,
  signal?: AbortSignal,
): Promise<CourseDirectoryResult> {
  return fetchGeneratedCourseDirectory({ search, filters, sort }, signal);
}
