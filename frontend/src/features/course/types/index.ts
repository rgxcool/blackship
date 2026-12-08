import type {
  Course,
  CourseFiltersValue,
  CourseSort,
} from '@/entities/course';

export type {
  Course,
  CourseDirectoryResult,
  CourseFacets,
  CourseFilterOptions,
  CourseFiltersValue,
  CourseSort,
} from '@/entities/course';

/** Inputs for the existing course directory UI. */
export interface CourseDirectoryQuery {
  search: string;
  filters: CourseFiltersValue;
  sort: CourseSort;
}

/** Course detail view model (the API adds the owning university reference). */
export type CourseDetail = Course & { university: { id: string } };
