import { keepPreviousData, useQuery } from '@tanstack/react-query';
import {
  filterCoursesOptions,
  getCourseByIdOptions,
  getCourseFilterOptionsOptions,
} from '@/client/course/@tanstack/react-query.gen';
import '../api/client';
import {
  toCourseDetail,
  toCourseDirectoryResult,
  toCourseFacets,
  toFilterCoursesQuery,
} from '../api/mappers';
import type { CourseDirectoryQuery } from '../types';

/** Course directory query backed by the generated Hey API TanStack Query helpers. */
export function useCourseDirectory(query: CourseDirectoryQuery) {
  return useQuery({
    ...filterCoursesOptions({ query: toFilterCoursesQuery(query) }),
    select: toCourseDirectoryResult,
    placeholderData: keepPreviousData,
  });
}

/** Filter facets for the selected university. */
export function useCourseFacets(university: string) {
  const trimmed = university.trim();
  const result = useQuery({
    ...getCourseFilterOptionsOptions({
      query: trimmed ? { university: trimmed } : undefined,
    }),
    select: toCourseFacets,
    enabled: Boolean(trimmed),
  });

  return {
    ...result,
    isLoading: Boolean(trimmed) && result.isFetching,
  };
}

/** Full course details for the preview/detail view. */
export function useCourseDetail(id: string) {
  const trimmed = id.trim();
  return useQuery({
    ...getCourseByIdOptions({ path: { id: trimmed } }),
    select: toCourseDetail,
    enabled: Boolean(trimmed),
  });
}
