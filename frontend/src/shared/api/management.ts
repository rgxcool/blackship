import { apiFetch } from '@/shared/api/client';

export {
  fetchUniversityById,
  fetchUniversityPage,
  fetchUniversityPartners,
  universityPartnersQueryOptions,
} from './universities';
export type { UniversitySummary, UniversityRecord, UniversityListResponse, UniversityPage } from './universities';

export interface CourseRecord {
  id: string;
  university_id: string;
  created_by_enterprise_id?: string;
  is_asterconsult?: boolean;
  updated_version?: number;
  title: string;
  code?: string;
  // Display fields filled by the list API so pages need no extra lookups.
  university_name?: string;
  country_iso?: string;
  country_name?: string;
  partner_name?: string;
  status: string;
  is_online: boolean;
  verified: boolean;
  level?: string;
  level_code?: string;
  degree?: string;
  stream?: string;
  faculty?: string;
  faculty_code?: string;
  language?: string;
  duration_months?: number;
  duration_unit?: string;
  course_period?: string;
  interview_required: boolean;
  intakes: string[] | null;
  course_metadata?: unknown;
  specialization?: unknown;
  campus_location?: unknown;
  info?: unknown;
  tags?: unknown;
  pathway?: unknown;
  created_at: string;
  updated_at: string;
}

export interface CourseDetailRecord extends CourseRecord {
  university: { id: string };
  basic_course_details?: unknown;
  duration?: number;
  fee_currency?: string;
  start_date?: string;
  next_start_date?: string;
  deadline?: string;
  tuition_fee?: unknown;
  scholarship?: unknown;
  private?: Record<string, unknown>;
}

export interface CourseListResponse {
  items: CourseRecord[];
  has_next: boolean;
  has_previous: boolean;
  total: number;
  page: number;
  limit: number;
}

export interface CountryName {
  name: string;
  iso3: string;
}

export async function fetchCoursePage(
  options: {
    page?: number;
    limit?: number;
    query?: string;
    keyword?: string;
    partnerSearch?: string;
    country?: string;
    partner?: string;
    university?: string;
    isAsterconsult?: boolean;
  },
  signal?: AbortSignal,
): Promise<CourseListResponse> {
  return apiFetch<CourseListResponse>('/filter-courses', {
    method: 'QUERY',
    body: JSON.stringify({
      page: options.page ?? 1,
      limit: options.limit ?? 20,
      query: options.query?.trim() || undefined,
      keyword: options.keyword?.trim() || undefined,
      partner_search: options.partnerSearch?.trim() || undefined,
      country: options.country || undefined,
      partner: options.partner?.trim() ? `%${options.partner.trim()}%` : undefined,
      university: options.university?.trim() || undefined,
      is_asterconsult: options.isAsterconsult,
    }),
    signal,
  });
}

export async function fetchCourseById(
  id: string,
  signal?: AbortSignal,
): Promise<CourseDetailRecord> {
  return apiFetch<CourseDetailRecord>(`/get-course-by-id/${encodeURIComponent(id)}`, { signal });
}

export async function fetchAllCoursesByCountry(
  countryISO: string,
  signal?: AbortSignal,
): Promise<CourseRecord[]> {
  return fetchAllCoursesByFilters({ country: countryISO }, signal);
}

export async function fetchAllCoursesByFilters(
  filters: { query?: string; country?: string; partner?: string; university?: string },
  signal?: AbortSignal,
): Promise<CourseRecord[]> {
  const courses: CourseRecord[] = [];
  let page = 1;
  let hasNext = true;

  while (hasNext) {
    const response = await fetchCoursePage({ ...filters, page, limit: 100 }, signal);
    courses.push(...(response.items ?? []));
    hasNext = response.has_next;
    page += 1;
  }

  return courses;
}

export async function fetchCoursesByUniversity(
  name: string,
  universityId: string,
  signal?: AbortSignal,
): Promise<CourseRecord[]> {
  const courses: CourseRecord[] = [];
  let page = 1;
  let hasNext = true;

  while (hasNext) {
    const response = await fetchCoursePage({ page, limit: 100, university: name }, signal);
    courses.push(...(response.items ?? []).filter((course) => course.university_id === universityId));
    hasNext = response.has_next;
    page += 1;
  }

  return courses;
}

export function getPartnerName(value: unknown): string {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return '';
  const metadata = value as Record<string, unknown>;
  const partner = metadata.partner ?? metadata.partners;
  if (typeof partner === 'string') return partner;
  if (Array.isArray(partner)) {
    return partner.filter((item): item is string => typeof item === 'string').join(', ');
  }
  return '';
}

export function formatDateTime(value?: string | null): string {
  if (!value) return '—';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '—';
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date);
}

export function statusVariant(status?: string): 'success' | 'warning' | 'danger' | 'neutral' {
  const normalized = status?.toLowerCase();
  if (normalized === 'published' || normalized === 'active') return 'success';
  if (normalized === 'draft' || normalized === 'pending') return 'warning';
  if (normalized === 'inactive' || normalized === 'archived' || normalized === 'rejected') return 'danger';
  return 'neutral';
}