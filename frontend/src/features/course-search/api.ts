import { apiFetch } from '@/shared/api/client';
import type { CourseDirectoryResult, CourseFiltersValue, CourseSort } from '@/entities/course';

function mapFiltersToApiQuery(filters: CourseFiltersValue): URLSearchParams {
  const params = new URLSearchParams();

  if (filters.query) params.set('query', filters.query);
  if (filters.sort && filters.sort !== 'relevance') params.set('sort', filters.sort);
  if (filters.country) params.set('country', filters.country);
  if (filters.university) params.set('university', filters.university);
  if (filters.level) params.set('level', filters.level);
  if (filters.stream) params.set('stream', filters.stream);
  if (filters.faculty) params.set('faculty', filters.faculty);
  if (filters.specialization) params.set('specialization', filters.specialization);
  if (filters.duration) params.set('duration', filters.duration);
  if (filters.intake) params.set('intake', filters.intake);
  if (filters.language) params.set('language', filters.language);
  if (filters.partner) params.set('partner', filters.partner);
  if (filters.minimumTuition) params.set('minimum_tuition', filters.minimumTuition);
  if (filters.maximumTuition) params.set('maximum_tuition', filters.maximumTuition);
  if (filters.scholarship) params.set('scholarship', filters.scholarship);
  if (filters.scholarshipMode && filters.scholarshipMode !== 'flat') params.set('scholarship_mode', filters.scholarshipMode);
  if (filters.minimumScholarship) params.set('minimum_scholarship', filters.minimumScholarship);
  if (filters.maximumScholarship) params.set('maximum_scholarship', filters.maximumScholarship);
  if (filters.verified) params.set('verified', 'true');
  if (filters.interviewNeeded) params.set('interview_needed', 'true');

  params.set('page', String(filters.page));
  params.set('limit', String(filters.limit));

  return params;
}

export async function fetchCourseDirectory(
  search: string,
  filters: CourseFiltersValue,
  sort: CourseSort,
  signal?: AbortSignal,
): Promise<CourseDirectoryResult> {
  const queryParams = mapFiltersToApiQuery({
    ...filters,
    query: search,
    sort,
  });

  const queryString = queryParams.toString();
  return apiFetch<CourseDirectoryResult>(
    `/filter-courses${queryString ? `?${queryString}` : ''}`,
    { signal },
  );
}