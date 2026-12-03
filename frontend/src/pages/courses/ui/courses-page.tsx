import * as React from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { ArrowRight, GraduationCap, X } from 'lucide-react';
import { Button } from '@/shared/ui';
import {
  COURSE_DIRECTORY_TOTAL,
  createEmptyCourseFilters,
  DURATION_OPTIONS,
  SCHOLARSHIP_MODE_OPTIONS,
  SCHOLARSHIP_OPTIONS,
  type Course,
  type CourseFiltersValue,
  type CourseSort,
} from '@/entities/course';
import {
  fetchCourseDirectory,
} from '@/features/course-search';
import {
  fetchCourseFacets,
} from '@/features/course-filters';
import {
  CourseSearchBar,
  type DirectoryScope,
} from '@/pages/courses/ui/course-search-bar';
import { CourseFilters } from '@/features/course-filters';
import { CourseRow } from '@/features/course-list';
import { CourseComparison } from '@/features/course-comparison';

const INITIAL_QUERY = '';
const INITIAL_SELECTED_IDS = [];

function formatDuration(months?: number): string {
  if (!months) return '';
  if (months % 12 === 0) {
    const years = months / 12;
    return `${years} ${years === 1 ? 'year' : 'years'}`;
  }
  return `${months} months`;
}

export const CoursesPage: React.FC = () => {
  const [scope, setScope] = React.useState<DirectoryScope>('courses');
  const [draftQuery, setDraftQuery] = React.useState(INITIAL_QUERY);
  const [appliedQuery, setAppliedQuery] = React.useState(INITIAL_QUERY);
  const [activeSubject, setActiveSubject] = React.useState<string | undefined>(
    undefined,
  );
  const [filters, setFilters] = React.useState<CourseFiltersValue>(() =>
    createEmptyCourseFilters(),
  );
  const [sortBy, setSortBy] = React.useState<CourseSort>('relevance');
  const [savedIds, setSavedIds] = React.useState<string[]>([]);
  const [savedSearch, setSavedSearch] = React.useState(false);
  const [selectedIds, setSelectedIds] = React.useState<string[]>(
    INITIAL_SELECTED_IDS,
  );
  const [courseCache, setCourseCache] = React.useState<
    Record<string, Course>
  >({});
  const [compareOpen, setCompareOpen] = React.useState(false);
  const [previewCourse, setPreviewCourse] =
    React.useState<Course | null>(null);
  const [facets, setFacets] = React.useState<{
    levels: Array<{ id: string; label: string }>;
    streams: Array<{ id: string; label: string }>;
  }>({ levels: [], streams: [] });
  const [facetsLoading, setFacetsLoading] = React.useState(false);

  const { data, isPending } = useQuery({
    queryKey: ['courses-directory', appliedQuery, filters, sortBy],
    queryFn: ({ signal }) =>
      fetchCourseDirectory(appliedQuery, filters, sortBy, signal),
    placeholderData: keepPreviousData,
  });

  React.useEffect(() => {
    if (!data?.items.length) return;

    setCourseCache((current) => {
      let changed = false;
      const next = { ...current };

      for (const course of data.items) {
        if (!next[course.id]) {
          next[course.id] = course;
          changed = true;
        }
      }

      return changed ? next : current;
    });
  }, [data]);

  React.useEffect(() => {
    if (!compareOpen && !previewCourse) return;

    const previousOverflow = document.body.style.overflow;
    const closeOverlays = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setCompareOpen(false);
        setPreviewCourse(null);
      }
    };

    document.body.style.overflow = 'hidden';
    document.addEventListener('keydown', closeOverlays);

    return () => {
      document.body.style.overflow = previousOverflow;
      document.removeEventListener('keydown', closeOverlays);
    };
  }, [compareOpen, previewCourse]);

  React.useEffect(() => {
    if (!filters.university) {
      setFacets({ levels: [], streams: [] });
      return;
    }
    setFacetsLoading(true);
    fetchCourseFacets(filters.university)
      .then((f) => {
        setFacets(f);
        setFacetsLoading(false);
      })
      .catch(() => {
        setFacetsLoading(false);
      });
  }, [filters.university]);

  const courses = data?.items ?? [];
  const directoryTotal = data?.total ?? COURSE_DIRECTORY_TOTAL;
  const hasNext = data?.hasNext ?? false;
  const hasPrevious = data?.hasPrevious ?? false;
  const currentPage = data?.page ?? 1;

  const selectedCourses = React.useMemo(
    () =>
      selectedIds
        .map((id) => courseCache[id])
        .filter((course): course is Course => Boolean(course)),
    [courseCache, selectedIds],
  );

  const handleQueryChange = (value: string) => {
    setDraftQuery(value);

    if (!value.trim()) {
      setAppliedQuery('');
    }

    if (
      activeSubject &&
      value.trim().toLowerCase() !== activeSubject.toLowerCase()
    ) {
      setActiveSubject(undefined);
    }
  };

  const handleSearchSubmit = (value: string) => {
    const trimmed = value.trim();
    setDraftQuery(trimmed);
    setAppliedQuery(trimmed);
    setSavedSearch(false);
    setFilters((f) => ({ ...f, page: 1 }));
  };

  const handleFiltersChange = (next: CourseFiltersValue) => {
    setFilters(next);
    setSavedSearch(false);
  };

  const handleResetFilters = () => {
    setFilters(createEmptyCourseFilters());
    setSavedSearch(false);
  };

  const handleResetAll = () => {
    setDraftQuery('');
    setAppliedQuery('');
    setActiveSubject(undefined);
    setFilters(createEmptyCourseFilters());
    setSortBy('relevance');
    setSavedSearch(false);
  };

  const handlePageChange = (page: number) => {
    setFilters((f) => ({ ...f, page }));
  };

  const handleToggleSelect = (id: string) => {
    setSelectedIds((current) =>
      current.includes(id)
        ? current.filter((selectedId) => selectedId !== id)
        : [...current, id],
    );
  };

  const handleToggleSave = (id: string) => {
    setSavedIds((current) =>
      current.includes(id)
        ? current.filter((savedId) => savedId !== id)
        : [...current, id],
    );
  };

  const handleClearSelection = () => {
    setSelectedIds([]);
    setCompareOpen(false);
  };

  const handleViewCourse = (id: string) => {
    const course = courseCache[id] ?? courses.find((item) => item.id === id);
    if (course) setPreviewCourse(course);
  };

  const activeFilterCount = React.useMemo(() => {
    let count = 0;
    const f = filters;
    if (f.country) count++;
    if (f.university) count++;
    if (f.level) count++;
    if (f.stream) count++;
    if (f.faculty) count++;
    if (f.specialization) count++;
    if (f.duration) count++;
    if (f.intake) count++;
    if (f.language) count++;
    if (f.partner) count++;
    if (f.minimumTuition || f.maximumTuition) count++;
    if (f.scholarship) count++;
    if (f.minimumScholarship || f.maximumScholarship) count++;
    if (f.verified) count++;
    if (f.interviewNeeded) count++;
    return count;
  }, [filters]);

  return (
    <div className="min-h-screen bg-[#F7F8FC] pb-28">
      <div className="mx-auto max-w-[1180px] px-4 pt-6 sm:px-6 lg:px-8">
        <CourseSearchBar
          scope={scope}
          onScopeChange={setScope}
          query={draftQuery}
          onQueryChange={handleQueryChange}
          onSubmit={handleSearchSubmit}
          totalCoursesCount={directoryTotal}
          activeSubject={activeSubject}
          onSelectSubject={setActiveSubject}
        />

        <div className="mt-7 grid grid-cols-1 items-start gap-6 lg:grid-cols-[258px_minmax(0,1fr)]">
          <CourseFilters
            value={filters}
            facets={facets}
            onChange={handleFiltersChange}
            onReset={handleResetFilters}
            onSaveSearch={() => setSavedSearch(true)}
            savedSearch={savedSearch}
            durationOptions={DURATION_OPTIONS}
            scholarshipOptions={SCHOLARSHIP_OPTIONS}
            scholarshipModeOptions={SCHOLARSHIP_MODE_OPTIONS}
            isLoadingFacets={facetsLoading}
          />

          <div className="min-w-0">
            <div
              className="mb-4 flex items-center justify-between gap-2 text-xs text-slate-600"
            >
              <span className="font-medium">Active filters:</span>
              <span className="bg-indigo-50 text-indigo-700 px-2 py-0.5 rounded-full">
                {activeFilterCount}
              </span>
              <Button
                variant="ghost"
                size="sm"
                onClick={handleResetFilters}
                className="text-slate-500 hover:text-slate-700"
              >
                Clear all
              </Button>
            </div>

            {isPending ? (
              <div className="mt-4 space-y-3.5" aria-hidden="true">
                {[0, 1, 2].map((index) => (
                  <div
                    key={index}
                    className="animate-pulse rounded-2xl border border-slate-200/80 bg-white p-5"
                  >
                    <div className="flex items-center gap-4">
                      <div className="h-11 w-11 rounded-xl bg-slate-100" />
                      <div className="min-w-0 flex-1 space-y-2">
                        <div className="h-3 w-24 rounded bg-slate-100" />
                        <div className="h-4 w-3/4 rounded bg-slate-100" />
                        <div className="h-3 w-1/2 rounded bg-slate-100" />
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            ) : courses.length > 0 ? (
              <div className="mt-4 space-y-3.5">
                {courses.map((course) => (
                  <CourseRow
                    key={course.id}
                    course={course}
                    query={appliedQuery}
                    selected={selectedIds.includes(course.id)}
                    saved={savedIds.includes(course.id)}
                    onToggleSelect={handleToggleSelect}
                    onToggleSave={handleToggleSave}
                    onView={handleViewCourse}
                  />
                ))}
              </div>
            ) : (
              <div className="mt-4 rounded-2xl border border-slate-200/90 bg-white p-10 text-center">
                <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-indigo-50 text-[#4F39F6]">
                  <GraduationCap aria-hidden="true" className="h-6 w-6" />
                </div>
                <p className="mt-4 text-sm font-semibold text-slate-900">
                  No courses match your current search or filters.
                </p>
                <p className="mx-auto mt-1 max-w-sm text-xs leading-relaxed text-slate-500">
                  Try a broader search term, remove a filter, or reset the
                  directory to see all featured programs.
                </p>
                <div className="mt-5">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={handleResetAll}
                  >
                    Reset all filters
                  </Button>
                </div>
              </div>
            )}

            {(hasPrevious || hasNext) && (
              <div className="mt-6 flex items-center justify-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handlePageChange(currentPage - 1)}
                  disabled={!hasPrevious}
                >
                  Previous
                </Button>
                <span className="text-sm text-slate-600">
                  Page {currentPage}
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handlePageChange(currentPage + 1)}
                  disabled={!hasNext}
                >
                  Next
                </Button>
              </div>
            )}

            {compareOpen && (
              <CourseComparison
                courses={selectedCourses}
                onClose={() => setCompareOpen(false)}
                onRemove={handleToggleSelect}
              />
            )}
          </div>
        </div>

        {selectedCourses.length > 0 ? (
          <div className="fixed inset-x-0 bottom-4 z-40 px-4">
            <div className="mx-auto flex max-w-[980px] flex-wrap items-center justify-between gap-3 rounded-2xl bg-[#0D0A2C] px-3.5 py-3 text-white shadow-[0_16px_48px_rgb(13_10_44_/_0.28)] sm:px-4">
              <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
                {selectedCourses.map((course) => (
                  <span
                    key={course.id}
                    className="inline-flex items-center gap-2 rounded-xl bg-white/10 px-2.5 py-1.5 text-xs font-medium text-white"
                  >
                    <span className="rounded bg-indigo-500/30 px-1.5 py-0.5 text-[10px] font-bold text-indigo-200">
                      {course.code || course.id.slice(0, 3).toUpperCase()}
                    </span>
                    <span className="max-w-[165px] truncate sm:max-w-[220px]">
                      {course.title}
                    </span>
                    <button
                      type="button"
                      onClick={() => handleToggleSelect(course.id)}
                      aria-label={`Remove ${course.title} from comparison`}
                      className="cursor-pointer text-indigo-200/70 transition-colors hover:text-white"
                    >
                      <X aria-hidden="true" className="h-3.5 w-3.5" />
                    </button>
                  </span>
                ))}
              </div>

              <div className="ml-auto flex items-center gap-3">
                <button
                  type="button"
                  onClick={handleClearSelection}
                  className="cursor-pointer text-xs font-medium text-indigo-200/80 transition-colors hover:text-white"
                >
                  Clear
                </button>
                <Button
                  variant="primary"
                  size="sm"
                  rightIcon={<ArrowRight className="h-3.5 w-3.5" />}
                  onClick={() => setCompareOpen(true)}
                  className="px-4"
                >
                  Compare {selectedCourses.length}
                </Button>
              </div>
            </div>
          </div>
        ) : null}
      </div>
    </div>
  );
};