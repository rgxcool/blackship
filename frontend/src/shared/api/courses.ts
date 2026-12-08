import { apiFetch } from '@/shared/api/client';

/**
 * Courses directory service / adapter layer.
 *
 * The Courses UI depends on the view models in this file.
 * This adapter maps to the backend `/api/v1/filter-courses` endpoint.
 */

export interface CourseFilterOptions {
  levels: string[];
  streams: string[];
}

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

export interface CourseTuition {
  amount: number;
  currency: string;
  period: string;
  formatted: string;
}

export interface CourseDirectoryCourse {
  id: string;
  universityId: string;
  title: string;
  code?: string;
  slug?: string;
  status: string;
  isOnline: boolean;
  isVerified: boolean;
  level?: string;
  levelCode?: string;
  degree?: string;
  stream?: string;
  faculty?: string;
  facultyCode?: string;
  language?: string;
  durationMonths?: number;
  durationUnit?: string;
  coursePeriod?: string;
  interviewRequired: boolean;
  intakes: string[];
  feeCurrency?: string;
  startDate?: string;
  nextStartDate?: string;
  deadline?: string;
  basicCourseDetails?: Record<string, unknown>;
  info?: Record<string, unknown>;
  specialization?: Record<string, unknown>;
  campusLocation?: Record<string, unknown>;
  tags?: Record<string, unknown>;
  pathway?: Record<string, unknown>;
  courseMetadata?: Record<string, unknown>;
  tuitionFee?: Record<string, unknown>;
  scholarship?: Record<string, unknown>;
  private?: Record<string, unknown>;
  createdAt: string;
  updatedAt: string;
}

export interface CourseFiltersValue {
  query: string;
  sort: 'relevance' | 'tuition-low' | 'tuition-high';
  country: string;
  university: string;
  level: string;
  stream: string;
  faculty: string;
  specialization: string;
  duration: string;
  intake: string;
  language: string;
  partner: string;
  minimumTuition: string;
  maximumTuition: string;
  scholarship: 'available' | 'unavailable' | '';
  scholarshipMode: 'flat' | 'percentage';
  minimumScholarship: string;
  maximumScholarship: string;
  verified: boolean;
  interviewNeeded: boolean;
  page: number;
  limit: number;
}

export interface CourseFacets {
  levels: Array<{ id: string; label: string; count?: number }>;
  streams: Array<{ id: string; label: string; count?: number }>;
}

export const COURSE_SORT_OPTIONS = [
  { value: 'relevance', label: 'Relevance' },
  { value: 'tuition-low', label: 'Tuition: low to high' },
  { value: 'tuition-high', label: 'Tuition: high to low' },
] as const;

export type CourseSort = (typeof COURSE_SORT_OPTIONS)[number]['value'];

export interface CourseDirectoryQuery {
  search: string;
  filters: CourseFiltersValue;
  sort: CourseSort;
}

export interface CourseDirectoryResult {
  items: CourseDirectoryCourse[];
  total: number;
  page: number;
  limit: number;
  hasNext: boolean;
  hasPrevious: boolean;
}

export function createEmptyCourseFilters(): CourseFiltersValue {
  return {
    query: '',
    sort: 'relevance',
    country: '',
    university: '',
    level: '',
    stream: '',
    faculty: '',
    specialization: '',
    duration: '',
    intake: '',
    language: '',
    partner: '',
    minimumTuition: '',
    maximumTuition: '',
    scholarship: '',
    scholarshipMode: 'flat',
    minimumScholarship: '',
    maximumScholarship: '',
    verified: false,
    interviewNeeded: false,
    page: 1,
    limit: 20,
  };
}

export const DURATION_OPTIONS = [
  { value: '', label: 'Any duration' },
  { value: 'Under 1 Year', label: 'Under 1 Year' },
  { value: '1–2 Years', label: '1–2 Years' },
  { value: '2–3 Years', label: '2–3 Years' },
  { value: '3+ Years', label: '3+ Years' },
];

export const SCHOLARSHIP_OPTIONS = [
  { value: '', label: 'Any scholarship status' },
  { value: 'available', label: 'Available' },
  { value: 'unavailable', label: 'Not available' },
];

export const SCHOLARSHIP_MODE_OPTIONS = [
  { value: 'flat', label: 'Flat amount' },
  { value: 'percentage', label: 'Percentage' },
];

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
  params: CourseDirectoryQuery,
  signal?: AbortSignal,
): Promise<CourseDirectoryResult> {
  const queryParams = mapFiltersToApiQuery({
    ...params.filters,
    query: params.search,
    sort: params.sort,
  });
  
  const queryString = queryParams.toString();
  return apiFetch<CourseDirectoryResult>(
    `/filter-courses${queryString ? `?${queryString}` : ''}`,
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

export { mapFiltersToApiQuery };