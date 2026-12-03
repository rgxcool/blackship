import {
  filterCourses,
  getCourseById,
  getCourseFilterOptions,
} from '@/client/course';
import type {
  Course,
  CourseDetail,
  CourseDirectoryQuery,
  CourseDirectoryResult,
  CourseFacets,
  CourseFilterOptions,
} from '../types';
import {
  toCourseDetail,
  toCourseDirectoryResult,
  toCourseFacets,
  toCourseFilterOptions,
  toFilterCoursesQuery,
} from './mappers';
import './client';

/** Thin async layer over the generated Hey API Course SDK. */
export async function fetchCourseDirectory(
  query: CourseDirectoryQuery,
  signal?: AbortSignal,
): Promise<CourseDirectoryResult> {
  const { data } = await filterCourses({
    query: toFilterCoursesQuery(query),
    signal,
    throwOnError: true,
  });
  return toCourseDirectoryResult(data);
}

export async function fetchCourseFilterOptions(
  university: string,
  signal?: AbortSignal,
): Promise<CourseFilterOptions> {
  const trimmed = university.trim();
  const { data } = await getCourseFilterOptions({
    query: trimmed ? { university: trimmed } : undefined,
    signal,
    throwOnError: true,
  });
  return toCourseFilterOptions(data);
}

export async function fetchCourseFacets(
  university: string,
  signal?: AbortSignal,
): Promise<CourseFacets> {
  const trimmed = university.trim();
  const { data } = await getCourseFilterOptions({
    query: trimmed ? { university: trimmed } : undefined,
    signal,
    throwOnError: true,
  });
  return toCourseFacets(data);
}

export async function fetchCourseById(
  id: string,
  signal?: AbortSignal,
): Promise<CourseDetail> {
  const { data } = await getCourseById({
    path: { id },
    signal,
    throwOnError: true,
  });
  return toCourseDetail(data);
}

export type { Course };
