export interface Course {
  id: string;
  universityId: string;
  title: string;
  code?: string;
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

export interface CourseFilterOptions {
  levels: string[];
  streams: string[];
}

export interface CourseFacets {
  levels: Array<{ id: string; label: string }>;
  streams: Array<{ id: string; label: string }>;
}

export interface CourseDirectoryResult {
  items: Course[];
  total: number;
  page: number;
  limit: number;
  hasNext: boolean;
  hasPrevious: boolean;
}

export type CourseSort = 'relevance' | 'tuition-low' | 'tuition-high';

export const COURSE_SORT_OPTIONS = [
  { value: 'relevance', label: 'Relevance' },
  { value: 'tuition-low', label: 'Tuition: low to high' },
  { value: 'tuition-high', label: 'Tuition: high to low' },
] as const;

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

export const INTAKE_OPTIONS = [
  { value: '', label: 'Any intake' },
  { value: 'JAN', label: 'January' },
  { value: 'FEB', label: 'February' },
  { value: 'MAR', label: 'March' },
  { value: 'APR', label: 'April' },
  { value: 'MAY', label: 'May' },
  { value: 'JUN', label: 'June' },
  { value: 'JUL', label: 'July' },
  { value: 'AUG', label: 'August' },
  { value: 'SEP', label: 'September' },
  { value: 'OCT', label: 'October' },
  { value: 'NOV', label: 'November' },
  { value: 'DEC', label: 'December' },
];

export interface CourseFiltersValue {
  query: string;
  sort: CourseSort;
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

export function formatDuration(months?: number): string {
  if (!months) return '';
  if (months % 12 === 0) {
    const years = months / 12;
    return `${years} ${years === 1 ? 'year' : 'years'}`;
  }
  return `${months} months`;
}

export function formatTuition(tuitionFee?: Record<string, unknown>): string {
  if (!tuitionFee) return '—';
  const amount = tuitionFee.amount as number | undefined;
  const currency = tuitionFee.currency as string | 'USD';
  return amount ? `${currency} ${amount.toLocaleString()}` : '—';
}

export const COURSE_DIRECTORY_TOTAL = 1038;