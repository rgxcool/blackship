import { apiFetch } from '@/shared/api/client';

export interface UniversitySummary {
  id: string;
  slug: string;
  name: string;
  country_iso: string;
  status: string;
  is_verified: boolean;
  is_asterconsult: boolean;
  logo_url?: string;
  website?: string;
  education_levels: string[];
  ownership_type?: string;
  created_at: string;
  updated_at?: string;
}

export interface UniversityRecord extends UniversitySummary {
  created_by_enterprise_id: string;
  basic_description?: string;
  email?: string;
  location?: string;
  state?: string;
  institution_service_country_id?: string;
  institution_id?: string;
  default_duration?: string;
  default_stay_back_duration?: string;
  campuses: Array<Record<string, unknown>>;
  university_info?: Record<string, unknown>;
  properties?: Record<string, unknown>;
  details: Record<string, unknown>;
}

export interface UniversityListResponse {
  items: UniversitySummary[];
  total: number;
  page: number;
  page_size: number;
}

export interface CourseRecord {
  id: string;
  university_id: string;
  title: string;
  code?: string;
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

export async function fetchUniversities(
  signal?: AbortSignal,
): Promise<UniversitySummary[]> {
  const pageSize = 100;
  const items: UniversitySummary[] = [];
  let page = 1;

  while (true) {
    const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) });
    const response = await apiFetch<UniversityListResponse>(
      `/filter-universities?${params.toString()}`,
      { signal },
    );
    items.push(...(response.items ?? []));
    if (items.length >= response.total || response.items.length < pageSize) break;
    page += 1;
  }

  return items;
}

export async function fetchUniversityById(
  id: string,
  signal?: AbortSignal,
): Promise<UniversityRecord> {
  const params = new URLSearchParams({ id });
  return apiFetch<UniversityRecord>(`/get-university-by-id?${params.toString()}`, { signal });
}

export async function fetchCoursePage(
  options: { page?: number; limit?: number; country?: string; university?: string },
  signal?: AbortSignal,
): Promise<CourseListResponse> {
  return apiFetch<CourseListResponse>('/filter-courses', {
    method: 'QUERY',
    body: JSON.stringify({
      page: options.page ?? 1,
      limit: options.limit ?? 20,
      country: options.country || undefined,
      university: options.university || undefined,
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
  const courses: CourseRecord[] = [];
  let page = 1;
  let hasNext = true;

  while (hasNext) {
    const response = await fetchCoursePage({ page, limit: 100, country: countryISO }, signal);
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