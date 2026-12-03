import { apiFetch } from '@/shared/api/client';
import type { CourseFilterOptions, CourseFacets } from '@/entities/course';

export async function fetchCourseFilterOptions(
  university: string,
  signal?: AbortSignal,
): Promise<CourseFilterOptions> {
  const params = new URLSearchParams();
  const trimmed = university.trim();
  if (trimmed) params.set('university', trimmed);
  const query = params.toString();
  return apiFetch<CourseFilterOptions>(
    `/get-course-filter-options${query ? `?${query}` : ''}`,
    { signal },
  );
}

export async function fetchCourseFacets(
  university: string,
  signal?: AbortSignal,
): Promise<CourseFacets> {
  const options = await fetchCourseFilterOptions(university, signal);
  return {
    levels: options.levels.map((l) => ({ id: l, label: l })),
    streams: options.streams.map((s) => ({ id: s, label: s })),
  };
}