import { apiFetch } from './client';

export interface CourseFilterOptions {
  universities: string[];
  levels: string[];
  streams: string[];
  faculties: string[];
  specializations: string[];
  languages: string[];
  partners: string[];
  intakes: string[];
}

// fetchCourseFilterOptions loads the level and stream options the backend
// can serve for a given university. The frontend must not offer levels or
// streams until a university has been chosen.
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