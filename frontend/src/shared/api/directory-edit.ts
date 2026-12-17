import { apiFetch, requiredEnterpriseHeaders } from '@/shared/api/client';

/**
 * Update and delete for courses and universities, using the existing endpoints,
 * plus the request bodies the editors start from.
 */

export type FieldReference = { name: string; type: string };

export const updateCoursePath = (id: string) => `/update-course/${encodeURIComponent(id)}`;
export const deleteCoursePath = (id: string) => `/delete-course-by-id/${encodeURIComponent(id)}`;
export const CREATE_COURSE_PATH = '/create-course';
export const CREATE_UNIVERSITY_PATH = '/create-university';
export const UPDATE_UNIVERSITY_PATH = '/update-university';
export const DELETE_UNIVERSITY_PATH = '/delete-university-by-id';

export function updateCourse(id: string, body: unknown, enterpriseID?: string): Promise<unknown> {
  return apiFetch(updateCoursePath(id), {
    method: 'POST',
    headers: requiredEnterpriseHeaders(enterpriseID),
    body: JSON.stringify(body),
  });
}

export function deleteCourse(id: string, enterpriseID?: string): Promise<unknown> {
  return apiFetch(deleteCoursePath(id), {
    method: 'POST',
    headers: requiredEnterpriseHeaders(enterpriseID),
  });
}

export function createCourse(body: unknown): Promise<unknown> {
  return apiFetch(CREATE_COURSE_PATH, {
    method: 'POST',
    body: JSON.stringify(body),
  });
}

export function updateUniversity(body: unknown, enterpriseID?: string): Promise<unknown> {
  return apiFetch(UPDATE_UNIVERSITY_PATH, {
    method: 'POST',
    headers: requiredEnterpriseHeaders(enterpriseID),
    body: JSON.stringify(body),
  });
}

export function deleteUniversity(id: string, enterpriseID?: string): Promise<unknown> {
  return apiFetch(DELETE_UNIVERSITY_PATH, {
    method: 'POST',
    headers: requiredEnterpriseHeaders(enterpriseID),
    body: JSON.stringify({ id }),
  });
}

export function createUniversity(body: unknown): Promise<unknown> {
  return apiFetch(CREATE_UNIVERSITY_PATH, {
    method: 'POST',
    body: JSON.stringify(body),
  });
}

// The fields each update endpoint saves. The API rejects any other field.
// tuition_fee and scholarship are left out: update-course does not store them.
export const COURSE_CREATE_FIELDS: FieldReference[] = [
  { name: 'university_id', type: 'string, required' },
  { name: 'title', type: 'string, required' },
  { name: 'code', type: 'string' },
  { name: 'is_online', type: 'boolean' },
  { name: 'level', type: 'string' },
  { name: 'level_code', type: 'string' },
  { name: 'degree', type: 'string' },
  { name: 'stream', type: 'string' },
  { name: 'faculty', type: 'string' },
  { name: 'faculty_code', type: 'string' },
  { name: 'language', type: 'string' },
  { name: 'duration', type: 'integer' },
  { name: 'duration_unit', type: 'string' },
  { name: 'duration_months', type: 'integer' },
  { name: 'course_period', type: 'string' },
  { name: 'interview_required', type: 'boolean' },
  { name: 'intakes', type: 'string[]' },
  { name: 'fee_currency', type: 'string' },
  { name: 'country_service_id', type: 'string' },
  { name: 'start_date', type: 'date-time' },
  { name: 'basic_course_details', type: 'object' },
  { name: 'info', type: 'object' },
  { name: 'specialization', type: 'array' },
  { name: 'campus_location', type: 'array' },
  { name: 'tags', type: 'array' },
  { name: 'pathway', type: 'object' },
  { name: 'course_metadata', type: 'object' },
  { name: 'tuition_fee', type: 'object' },
  { name: 'scholarship', type: 'object' },
  { name: 'private', type: 'object' },
];

export const COURSE_CREATE_TEMPLATE = {
  university_id: '',
  title: '',
  code: '',
  is_online: false,
  level: '',
  level_code: '',
  degree: '',
  stream: '',
  faculty: '',
  faculty_code: '',
  language: '',
  duration_unit: '',
  course_period: '',
  interview_required: false,
  intakes: [],
  fee_currency: '',
  country_service_id: '',
  basic_course_details: {},
  info: {},
  specialization: [],
  campus_location: [],
  tags: [],
  pathway: {},
  course_metadata: {},
  tuition_fee: {},
  scholarship: {},
  private: {},
};

export const COURSE_UPDATE_FIELDS: FieldReference[] = [
  { name: 'title', type: 'string' },
  { name: 'code', type: 'string' },
  { name: 'status', type: '"DRAFT" | "PUBLISHED"' },
  { name: 'is_online', type: 'boolean' },
  { name: 'level', type: 'string' },
  { name: 'level_code', type: 'string' },
  { name: 'degree', type: 'string' },
  { name: 'stream', type: 'string' },
  { name: 'faculty', type: 'string' },
  { name: 'faculty_code', type: 'string' },
  { name: 'language', type: 'string' },
  { name: 'duration', type: 'integer' },
  { name: 'duration_unit', type: 'string' },
  { name: 'duration_months', type: 'integer' },
  { name: 'course_period', type: 'string' },
  { name: 'interview_required', type: 'boolean' },
  { name: 'intakes', type: 'string[]' },
  { name: 'fee_currency', type: 'string' },
  { name: 'basic_course_details', type: 'object' },
  { name: 'info', type: 'object' },
  { name: 'specialization', type: 'array' },
  { name: 'campus_location', type: 'array' },
  { name: 'tags', type: 'array' },
  { name: 'pathway', type: 'object' },
  { name: 'course_metadata', type: 'object' },
];

export const UNIVERSITY_UPDATE_FIELDS: FieldReference[] = [
  { name: 'id', type: 'string, required' },
  { name: 'name', type: 'string' },
  { name: 'created_by_enterprise_name', type: 'string' },
  { name: 'status', type: '"DRAFT" | "PUBLISHED"' },
  { name: 'logo_url', type: 'string' },
  { name: 'website', type: 'string' },
  { name: 'basic_description', type: 'string' },
  { name: 'email', type: 'string' },
  { name: 'location', type: 'string' },
  { name: 'state', type: 'string' },
  { name: 'education_levels', type: 'string[]' },
  { name: 'campuses', type: '{ name, is_main, state, city, area }[]' },
  { name: 'details', type: 'object, replaces your private data' },
];

export const UNIVERSITY_CREATE_FIELDS: FieldReference[] = [
  { name: 'name', type: 'string, required' },
  { name: 'country_iso', type: 'string, required (3 letters)' },
  { name: 'logo_url', type: 'string' },
  { name: 'website', type: 'string' },
  { name: 'basic_description', type: 'string' },
  { name: 'email', type: 'string' },
  { name: 'location', type: 'string' },
  { name: 'state', type: 'string' },
  { name: 'education_levels', type: 'string[]' },
  { name: 'campuses', type: '{ name, is_main, state, city, area }[]' },
  { name: 'details', type: 'object' },
  { name: 'created_by_enterprise_name', type: 'string' },
];

export const UNIVERSITY_CREATE_TEMPLATE = {
  name: '',
  country_iso: '',
  logo_url: '',
  website: '',
  basic_description: '',
  email: '',
  location: '',
  state: '',
  education_levels: [],
  campuses: [{ name: '', is_main: true, state: '', city: '', area: '' }],
  details: {},
  created_by_enterprise_name: '',
};

function isFilled(value: unknown): boolean {
  if (value === undefined || value === null || value === '') return false;
  if (Array.isArray(value)) return value.length > 0;
  if (typeof value === 'object') return Object.keys(value).length > 0;
  return true;
}

/** The record's current values for the editable fields that have one. */
function pickFilled(record: object, fields: FieldReference[]): Record<string, unknown> {
  const source = record as Record<string, unknown>;
  return Object.fromEntries(
    fields.filter(({ name }) => isFilled(source[name])).map(({ name }) => [name, source[name]]),
  );
}

export function buildCourseUpdateBody(course: object): Record<string, unknown> {
  return pickFilled(course, COURSE_UPDATE_FIELDS);
}

export function buildUniversityUpdateBody(university: { id: string }): Record<string, unknown> {
  // "details" replaces private data as a whole, so it is only sent when typed in.
  const fields = UNIVERSITY_UPDATE_FIELDS.filter(({ name }) => name !== 'details');
  return { id: university.id, ...pickFilled(university, fields) };
}

/** Queries whose data changes after an update or delete: lists, records, activity log. */
export function isDirectoryQueryKey(key: readonly unknown[]): boolean {
  const first = typeof key[0] === 'string' ? key[0] : '';
  return first.startsWith('management-') || first === 'activity-logs';
}
