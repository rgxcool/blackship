import type {
  CourseDetailResponse,
  CourseFilterOptionsResponse,
  CourseListItem,
  FilterCoursesData,
  ListCoursesResponse,
} from '@/client/course';
import type {
  Course,
  CourseDetail,
  CourseDirectoryQuery,
  CourseDirectoryResult,
  CourseFacets,
  CourseFilterOptions,
} from '../types';

type CourseResponseItem = CourseListItem | CourseDetailResponse;

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : undefined;
}

/** Maps the generated snake_case course schema to the existing UI view model. */
export function toCourse(item: CourseResponseItem): Course {
  const detail = 'start_date' in item ? item : undefined;
  return {
    id: item.id,
    universityId: item.university_id,
    title: item.title,
    code: item.code,
    status: item.status,
    isOnline: item.is_online,
    isVerified: item.verified,
    level: item.level,
    levelCode: item.level_code,
    degree: item.degree,
    stream: item.stream,
    faculty: item.faculty,
    facultyCode: item.faculty_code,
    language: item.language,
    durationMonths: item.duration_months,
    durationUnit: item.duration_unit,
    coursePeriod: item.course_period,
    interviewRequired: item.interview_required,
    intakes: item.intakes ?? [],
    feeCurrency: item.fee_currency,
    startDate: detail?.start_date,
    nextStartDate: detail?.next_start_date,
    deadline: detail?.deadline,
    basicCourseDetails: asRecord(detail?.basic_course_details),
    info: asRecord(item.info),
    specialization: asRecord(item.specialization),
    campusLocation: asRecord(item.campus_location),
    tags: asRecord(item.tags),
    pathway: asRecord(item.pathway),
    courseMetadata: asRecord(item.course_metadata),
    tuitionFee: asRecord(detail?.tuition_fee),
    scholarship: asRecord(detail?.scholarship),
    private: detail?.private,
    createdAt: item.created_at,
    updatedAt: item.updated_at,
  };
}

export function toCourseDetail(response: CourseDetailResponse): CourseDetail {
  return {
    ...toCourse(response),
    university: { id: response.university.id },
  };
}

export function toCourseDirectoryResult(
  response: ListCoursesResponse,
): CourseDirectoryResult {
  return {
    items: (response.items ?? []).map(toCourse),
    total: response.total,
    page: response.page,
    limit: response.limit,
    hasNext: response.has_next,
    hasPrevious: response.has_previous,
  };
}

export function toCourseFilterOptions(
  response: CourseFilterOptionsResponse,
): CourseFilterOptions {
  return {
    levels: response.levels ?? [],
    streams: response.streams ?? [],
  };
}

export function toCourseFacets(response: CourseFilterOptionsResponse): CourseFacets {
  const options = toCourseFilterOptions(response);
  return {
    levels: options.levels.map((label) => ({ id: label, label })),
    streams: options.streams.map((label) => ({ id: label, label })),
  };
}

/**
 * Maps the UI filter state to the generated `filterCourses` query parameters.
 * Empty values are omitted so the backend defaults remain in effect.
 */
export function toFilterCoursesQuery({
  search,
  filters,
  sort,
}: CourseDirectoryQuery): NonNullable<FilterCoursesData['query']> {
  return {
    query: search.trim() || undefined,
    sort: sort === 'relevance' ? undefined : sort,
    country: filters.country || undefined,
    university: filters.university || undefined,
    level: filters.level || undefined,
    stream: filters.stream || undefined,
    faculty: filters.faculty || undefined,
    specialization: filters.specialization || undefined,
    duration: (filters.duration || undefined) as NonNullable<
      FilterCoursesData['query']
    >['duration'],
    intake: filters.intake || undefined,
    language: filters.language || undefined,
    partner: filters.partner || undefined,
    minimum_tuition: filters.minimumTuition || undefined,
    maximum_tuition: filters.maximumTuition || undefined,
    scholarship: filters.scholarship || undefined,
    scholarship_mode:
      filters.scholarshipMode === 'flat' ? undefined : filters.scholarshipMode,
    minimum_scholarship: filters.minimumScholarship || undefined,
    maximum_scholarship: filters.maximumScholarship || undefined,
    verified: filters.verified ? 'true' : undefined,
    interview_needed: filters.interviewNeeded ? 'true' : undefined,
    page: filters.page,
    limit: filters.limit,
  };
}
