import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { ArrowUpRight, Filter, Plus } from "lucide-react";
import {
  fetchCourseById,
  fetchCoursePage,
  fetchUniversityPage,
  formatDateTime,
  statusVariant,
  universityPartnersQueryOptions,
  updateCourse,
  type CourseRecord,
} from "@/shared/api";
import { useDebouncedValue, useLastPageFallback } from "@/shared/lib";
import {
  Badge,
  Button,
  Combobox,
  DataTable,
  DirectoryToolbar,
  Drawer,
  EmptyState,
  ErrorState,
  PageHeader,
  RecordDrawer,
  StatusSelect,
  TableSkeleton,
  ToolbarField,
  drawerLinkClass,
  type DataTableColumn,
} from "@/shared/ui";
import { RecordCount } from '@/shared/ui/RecordCount';
import { CourseCreate, CourseDelete, CourseUpdate } from "@/pages/courses/ui/CourseEditors";

const PAGE_SIZE = 20;

export function CourseManagementPage({
  page,
  onPageChange,
}: {
  page: number;
  onPageChange: (page: number) => void;
}) {
  const [query, setQuery] = useState("");
  const [partnerQuery, setPartnerQuery] = useState("");
  const [universityQuery, setUniversityQuery] = useState("");
  const [asterconsultOnly, setAsterconsultOnly] = useState(false);
  const [creating, setCreating] = useState(false);
  const [selected, setSelected] = useState<CourseRecord | null>(null);
  const appliedSearch = useDebouncedValue(query.trim());
  // Wait until the person stops typing before hitting the API, otherwise every
  // keystroke starts (and then aborts) a filter-courses request.
  const appliedPartnerSearch = useDebouncedValue(partnerQuery.trim());
  const appliedUniversitySearch = useDebouncedValue(universityQuery.trim());
  const hasActiveFilters = Boolean(
    appliedSearch ||
      appliedPartnerSearch ||
      appliedUniversitySearch ||
      asterconsultOnly,
  );

  // The API filters and paginates; only the visible page is downloaded, and
  // each row already carries its university, country and partner names.
  const coursesQuery = useQuery({
    queryKey: [
      "management-course-list",
      page,
      appliedSearch.toLocaleLowerCase(),
      appliedPartnerSearch.toLocaleLowerCase(),
      appliedUniversitySearch.toLocaleLowerCase(),
      asterconsultOnly,
    ],
    queryFn: ({ signal }) =>
      fetchCoursePage(
        {
          page,
          limit: PAGE_SIZE,
          keyword: appliedSearch,
          partnerSearch: appliedPartnerSearch,
          university: appliedUniversitySearch,
          isAsterconsult: asterconsultOnly || undefined,
        },
        signal,
      ),
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  });

  // Filter suggestions come from small, cached requests instead of loading
  // every university.
  // They are requested only once the person focuses the filter.
  const [partnerFocused, setPartnerFocused] = useState(false);
  const [universityFocused, setUniversityFocused] = useState(false);
  const partnersQuery = useQuery({
    ...universityPartnersQueryOptions,
    enabled: partnerFocused,
  });
  const partnerOptions = partnersQuery.data ?? [];
  const universityOptionsQuery = useQuery({
    queryKey: [
      "management-university-name-options",
      appliedUniversitySearch.toLocaleLowerCase(),
    ],
    queryFn: async ({ signal }) => {
      const result = await fetchUniversityPage(
        { page: 1, pageSize: 10, search: appliedUniversitySearch },
        signal,
      );
      return [...new Set(result.items.map((item) => item.name.trim()))].filter(
        Boolean,
      );
    },
    placeholderData: keepPreviousData,
    staleTime: 5 * 60_000,
    enabled: universityFocused,
  });
  const universityOptions = universityOptionsQuery.data ?? [];

  const visibleItems = coursesQuery.data?.items ?? [];
  const total = coursesQuery.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE));
  useLastPageFallback(page, pageCount, coursesQuery.isSuccess && !coursesQuery.isPlaceholderData, onPageChange);
  const currentPage = Math.min(page, pageCount);
  const errorMessage =
    coursesQuery.error instanceof Error
      ? coursesQuery.error.message
      : "The course list could not be loaded.";

  const clearAllFilters = () => {
    setQuery("");
    setPartnerQuery("");
    setUniversityQuery("");
    setAsterconsultOnly(false);
    onPageChange(1);
  };
  const changeFilter = (setter: (value: string) => void) => (value: string) => {
    setter(value);
    onPageChange(1);
  };

  const partnerFor = (course: CourseRecord): string => course.partner_name ?? "";
  const countryFor = (course: CourseRecord): string =>
    course.country_name || course.country_iso || "";

  const recordQuery = useQuery({
    queryKey: ["management-course", selected?.id],
    queryFn: ({ signal }) => fetchCourseById(selected?.id ?? "", signal),
    enabled: Boolean(selected),
  });
  const selectedIndex = selected
    ? visibleItems.findIndex((item) => item.id === selected.id)
    : -1;
  const previous =
    selectedIndex > 0 ? visibleItems[selectedIndex - 1] : undefined;
  const next =
    selectedIndex >= 0 && selectedIndex < visibleItems.length - 1
      ? visibleItems[selectedIndex + 1]
      : undefined;

  const columns: DataTableColumn<CourseRecord>[] = [
    {
      key: "course",
      header: "Course",
      width: "20%",
      cell: (course) => (
        <div className="min-w-0">
          <button
            type="button"
            onClick={(event) => {
              event.stopPropagation();
              setSelected(course);
            }}
            className="block max-w-full cursor-pointer truncate border-0 bg-transparent p-0 text-left font-[inherit] text-sm font-semibold text-slate-900 hover:text-brand"
          >
            {course.title || "Untitled course"}
          </button>
          <p className="m-0 truncate text-xs text-slate-500">
            {course.code || course.id}
          </p>
        </div>
      ),
    },
    {
      key: "university",
      header: "University",
      width: "20%",
      cell: (course) => (
        <div className="min-w-0">
          <p className="m-0 truncate font-medium text-slate-700">
            {course.university_name || course.university_id}
          </p>
          {countryFor(course) ? (
            <p className="m-0 truncate text-xs text-slate-500">{countryFor(course)}</p>
          ) : null}
        </div>
      ),
    },
    {
      key: "partner",
      header: "Partner",
      width: "14%",
      cell: (course) => {
        const partner = partnerFor(course);
        return partner ? (
          <span className="text-slate-700">{partner}</span>
        ) : (
          <span className="text-slate-400">—</span>
        );
      },
    },
    {
      key: "updated",
      header: "Updated",
      width: "15%",
      className: "whitespace-nowrap tabular-nums text-slate-600",
      cell: (course) => formatDateTime(course.updated_at),
    },
    {
      key: "type",
      header: "Type",
      width: "11%",
      className: "text-slate-600",
      cell: (course) => course.level || course.degree || course.stream || "—",
    },
    {
      key: "status",
      header: "Status",
      width: "11%",
      cell: (course) => (
        <StatusSelect
          status={course.status}
          recordName={course.title || "course"}
          onSave={(status) => updateCourse(course.id, { status }, course.created_by_enterprise_id)}
        />
      ),
    },
    {
      key: "action",
      header: <span className="sr-only">Open full page</span>,
      align: "right",
      width: "9%",
      hideOnMobile: true,
      cell: (course) => (
        <Link
          to="/courses/$id"
          params={{ id: course.id }}
          onClick={(event) => event.stopPropagation()}
          aria-label={`Open ${course.title || "course"} page`}
          title="Open full page"
          className="inline-grid h-8 w-8 place-items-center rounded-lg text-slate-400 no-underline transition hover:bg-brand-tint hover:text-brand"
        >
          <ArrowUpRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      ),
    },
  ];

  return (
    <main className="flex min-h-0 flex-1 flex-col overflow-hidden bg-slate-50 px-3 py-3 sm:px-6 sm:py-5">
      <div className="mx-auto flex min-h-0 w-full max-w-7xl flex-1 flex-col gap-3">
        <PageHeader
          title="Courses"
          description="Search by course name, code, ID, or country; narrow by partner and university."
          actions={
            coursesQuery.isError || coursesQuery.isPending ? null : (
              <div className="flex items-center gap-2">
                <RecordCount total={total} />
                <Button leftIcon={<Plus className="h-4 w-4" />} onClick={() => setCreating(true)}>
                  Add course
                </Button>
              </div>
            )
          }
        />

        <DirectoryToolbar
          ariaLabel="Course search and filters"
          query={query}
          onQueryChange={changeFilter(setQuery)}
          searchLabel="Search courses"
          searchPlaceholder="Search name, code, ID, country…"
          activeFilterCount={
            Number(Boolean(partnerQuery.trim())) +
            Number(Boolean(universityQuery.trim())) +
            Number(asterconsultOnly)
          }
          hasActiveFilters={hasActiveFilters}
          onClearAll={clearAllFilters}
        >
          <ToolbarField label="Partner" htmlFor="course-partner-filter">
            <div onFocus={() => setPartnerFocused(true)}>
              <Combobox
                id="course-partner-filter"
                value={partnerQuery}
                options={partnerOptions}
                placeholder="Any partner"
                clearLabel="Clear partner filter"
                onChange={changeFilter(setPartnerQuery)}
              />
            </div>
          </ToolbarField>
          <ToolbarField label="University" htmlFor="course-university-filter">
            <div onFocus={() => setUniversityFocused(true)}>
              <Combobox
                id="course-university-filter"
                value={universityQuery}
                options={universityOptions}
                placeholder="Any university"
                clearLabel="Clear university filter"
                onChange={changeFilter(setUniversityQuery)}
              />
            </div>
          </ToolbarField>
          <Button
            variant={asterconsultOnly ? "primary" : "outline"}
            aria-pressed={asterconsultOnly}
            leftIcon={<Filter className="h-3.5 w-3.5" />}
            onClick={() => {
              setAsterconsultOnly((value) => !value);
              onPageChange(1);
            }}
            className="self-start lg:self-end"
          >
            Asterconsult only
          </Button>
        </DirectoryToolbar>

        {coursesQuery.isPending ? (
          <TableSkeleton />
        ) : coursesQuery.isError ? (
          <ErrorState
            title="Unable to load courses"
            message={errorMessage}
            onRetry={() => void coursesQuery.refetch()}
          />
        ) : visibleItems.length === 0 ? (
          <EmptyState
            title="No courses found"
            body={
              hasActiveFilters
                ? "No courses match the current search and filters."
                : "There are no courses to display."
            }
            action={
              hasActiveFilters ? (
                <Button variant="outline" size="sm" onClick={clearAllFilters}>
                  Clear filters
                </Button>
              ) : undefined
            }
          />
        ) : (
          <DataTable
            columns={columns}
            rows={visibleItems}
            getRowKey={(course) => course.id}
            minWidth={1040}
            ariaLabel="Course results"
            page={currentPage}
            pageCount={pageCount}
            pageSize={PAGE_SIZE}
            total={total}
            onPageChange={onPageChange}
            onRowClick={setSelected}
            activeRowKey={selected?.id ?? null}
            isRefreshing={coursesQuery.isPlaceholderData}
          />
        )}
      </div>

      <RecordDrawer
        open={selected !== null}
        onClose={() => setSelected(null)}
        recordLabel="course"
        eyebrow={
          selected ? (
            <>
              <Badge variant={statusVariant(selected.status)}>
                {selected.status || "Unknown"}
              </Badge>
              {partnerFor(selected) ? (
                <Badge variant="primary" dotColor="#6d28d9">
                  {partnerFor(selected)}
                </Badge>
              ) : null}
              {selected.updated_version ? (
                <Badge variant="outline">v{selected.updated_version}</Badge>
              ) : null}
            </>
          ) : null
        }
        title={selected?.title || "Course"}
        description={selected?.code || selected?.id}
        highlights={
          selected
            ? [
                {
                  label: "University",
                  value: selected.university_name || selected.university_id,
                },
                { label: "Country", value: countryFor(selected) },
                { label: "Partner", value: partnerFor(selected) },
                {
                  label: "Type",
                  value: selected.level || selected.degree || selected.stream,
                },
                {
                  label: "Updated at",
                  value: formatDateTime(
                    recordQuery.data?.updated_at ?? selected.updated_at,
                  ),
                },
              ]
            : []
        }
        record={recordQuery.data}
        extraViews={
          recordQuery.data
            ? [
                {
                  key: "update",
                  label: "Update",
                  content: <CourseUpdate course={recordQuery.data} />,
                },
                {
                  key: "delete",
                  label: "Delete",
                  content: (
                    <CourseDelete
                      course={recordQuery.data}
                      onDeleted={() => setSelected(null)}
                    />
                  ),
                },
              ]
            : []
        }
        isLoading={recordQuery.isPending && selected !== null}
        error={
          recordQuery.isError
            ? recordQuery.error instanceof Error
              ? recordQuery.error.message
              : "Unknown error"
            : null
        }
        onPrevious={previous ? () => setSelected(previous) : undefined}
        onNext={next ? () => setSelected(next) : undefined}
        footer={
          selected ? (
            <div className="flex flex-wrap gap-2">
              <Link
                to="/courses/$id"
                params={{ id: selected.id }}
                className={drawerLinkClass.primary}
              >
                Open full page
                <ArrowUpRight className="h-4 w-4" aria-hidden="true" />
              </Link>
              <Link
                to="/universities/$id"
                params={{ id: selected.university_id }}
                className={drawerLinkClass.secondary}
              >
                View university
              </Link>
            </div>
          ) : null
        }
      />

      <Drawer
        open={creating}
        onClose={() => setCreating(false)}
        title="Add course"
        description="Created as Asterconsult (platform)"
      >
        <CourseCreate />
      </Drawer>
    </main>
  );
}