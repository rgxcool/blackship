import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { ArrowUpRight, BookOpen, Filter, SearchX } from "lucide-react";
import {
  fetchCourseById,
  fetchCoursePage,
  fetchUniversityPage,
  formatDateTime,
  statusVariant,
  universityPartnersQueryOptions,
  type CourseRecord,
} from "@/shared/api";
import { useDebouncedValue, useFilteredPage } from "@/shared/lib";
import {
  Badge,
  Button,
  Combobox,
  DataTable,
  DirectoryFilterBar,
  RecordDrawer,
  SearchBar,
  drawerLinkClass,
  type DataTableColumn,
} from "@/shared/ui";
import { CourseDelete, CourseUpdate } from "@/pages/courses/ui/CourseEditors";

const PAGE_SIZE = 8;

export function CourseManagementPage() {
  const [query, setQuery] = useState("");
  const [appliedQuery, setAppliedQuery] = useState("");
  const [partnerQuery, setPartnerQuery] = useState("");
  const [universityQuery, setUniversityQuery] = useState("");
  const [asterconsultOnly, setAsterconsultOnly] = useState(false);
  const [selected, setSelected] = useState<CourseRecord | null>(null);
  const appliedSearch = appliedQuery.trim();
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
  const [page, setPage] = useFilteredPage(
    [appliedSearch, appliedPartnerSearch, appliedUniversitySearch]
      .map((value) => value.toLocaleLowerCase())
      .concat(String(asterconsultOnly))
      .join("\u0000"),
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
  const currentPage = Math.min(page, pageCount);
  const errorMessage =
    coursesQuery.error instanceof Error
      ? coursesQuery.error.message
      : "The course list could not be loaded.";

  const submitSearch = (value: string) => {
    setAppliedQuery(value.trim());
  };

  const clearAllFilters = () => {
    setQuery("");
    setAppliedQuery("");
    setPartnerQuery("");
    setUniversityQuery("");
    setAsterconsultOnly(false);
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
      cell: (course) => (
        <>
          <p className="m-0 font-semibold text-slate-900">
            {course.title || "Untitled course"}
          </p>
          <p className="mb-0 mt-1 text-xs text-slate-500">
            {course.code || course.id}
          </p>
        </>
      ),
    },
    {
      key: "university",
      header: "University",
      className: "font-medium text-slate-700",
      cell: (course) => course.university_name || course.university_id,
    },
    {
      key: "country",
      header: "Country",
      className: "text-slate-600",
      cell: (course) => countryFor(course) || "—",
    },
    {
      key: "partner",
      header: "Partner",
      cell: (course) => {
        const partner = partnerFor(course);
        return partner ? (
          <Badge variant="primary" dotColor="#6366f1">
            {partner}
          </Badge>
        ) : (
          <span className="text-slate-400">—</span>
        );
      },
    },
    {
      key: "updated",
      header: "Updated at",
      className: "text-slate-600",
      cell: (course) => formatDateTime(course.updated_at),
    },
    {
      key: "type",
      header: "Type / category",
      className: "text-slate-600",
      cell: (course) => course.level || course.degree || course.stream || "—",
    },
    {
      key: "status",
      header: "Status",
      cell: (course) => (
        <Badge variant={statusVariant(course.status)}>
          {course.status || "Unknown"}
        </Badge>
      ),
    },
    {
      key: "action",
      header: "Action",
      align: "right",
      cell: (course) => (
        <span className="inline-flex items-center gap-2">
          <button
            type="button"
            onClick={(event) => {
              event.stopPropagation();
              setSelected(course);
            }}
            aria-label={`View details of ${course.title || "course"}`}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-700 transition hover:border-indigo-200 hover:bg-indigo-50 hover:text-indigo-700"
          >
            View details
          </button>
          <Link
            to="/courses/$id"
            params={{ id: course.id }}
            onClick={(event) => event.stopPropagation()}
            aria-label={`Open ${course.title || "course"} page`}
            title="Open full page"
            className="grid h-8 w-8 place-items-center rounded-lg text-slate-500 no-underline transition hover:bg-indigo-50 hover:text-indigo-700"
          >
            <ArrowUpRight className="h-4 w-4" aria-hidden="true" />
          </Link>
        </span>
      ),
    },
  ];

  return (
    <main className="min-h-[calc(100vh-7rem)] bg-slate-50 px-4 py-8 sm:px-6 lg:py-10">
      <div className="mx-auto max-w-7xl space-y-6">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <p className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.16em] text-indigo-600">
              <BookOpen className="h-4 w-4" aria-hidden="true" /> Directory
              management
            </p>
            <h1 className="m-0 text-2xl font-semibold tracking-tight text-slate-950 sm:text-3xl">
              Courses
            </h1>
            <p className="mb-0 mt-2 max-w-2xl text-sm text-slate-500">
              Search by course name, code, ID, or university country; use
              partner and university filters to narrow results.
            </p>
          </div>
          <div className="flex items-center gap-3">
            <Badge variant="outline" size="md">
              {total} {hasActiveFilters ? "matching" : "available"}
            </Badge>
          </div>
        </div>

        <SearchBar
          query={query}
          onQueryChange={(value) => {
            setQuery(value);
            if (!value) submitSearch("");
          }}
          onSubmit={submitSearch}
          label="Search courses by name, code, ID, or country"
          placeholder="Course name, code, ID, or country"
          clearLabel="Clear course search"
        />
        <DirectoryFilterBar
          ariaLabel="Course partner and university filters"
          actions={
            <>
              <Button
                variant={asterconsultOnly ? "primary" : "outline"}
                size="sm"
                aria-pressed={asterconsultOnly}
                leftIcon={<Filter className="h-3.5 w-3.5" />}
                onClick={() => setAsterconsultOnly((value) => !value)}
              >
                is_asterconsult only
              </Button>
              <Button
                variant="secondary"
                size="sm"
                disabled={!hasActiveFilters}
                onClick={clearAllFilters}
              >
                Clear filters
              </Button>
            </>
          }
          footer={
            hasActiveFilters ? (
              <p className="mb-0 mt-3 text-xs text-slate-500">
                Matching{" "}
                {[
                  appliedSearch && `course or country “${appliedSearch}”`,
                  appliedPartnerSearch && `partner “${appliedPartnerSearch}”`,
                  appliedUniversitySearch &&
                    `university “${appliedUniversitySearch}”`,
                  asterconsultOnly && "is_asterconsult only",
                ]
                  .filter(Boolean)
                  .join(" · ")}
              </p>
            ) : null
          }
        >
          <div className="grid min-w-0 gap-4 sm:grid-cols-2">
            <div
              className="block text-xs font-medium text-slate-600"
              onFocus={() => setPartnerFocused(true)}
            >
              <label htmlFor="course-partner-filter">Partner</label>
              <Combobox
                id="course-partner-filter"
                value={partnerQuery}
                options={partnerOptions}
                placeholder="Search by partner"
                clearLabel="Clear partner filter"
                onChange={setPartnerQuery}
              />
            </div>
            <div
              className="block text-xs font-medium text-slate-600"
              onFocus={() => setUniversityFocused(true)}
            >
              <label htmlFor="course-university-filter">University</label>
              <Combobox
                id="course-university-filter"
                value={universityQuery}
                options={universityOptions}
                placeholder="Search by university"
                clearLabel="Clear university filter"
                onChange={setUniversityQuery}
              />
            </div>
          </div>
        </DirectoryFilterBar>

        {coursesQuery.isPending ? (
          <div
            className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center text-sm text-slate-500"
            role="status"
          >
            Loading courses…
          </div>
        ) : coursesQuery.isError ? (
          <div
            className="rounded-xl border border-rose-200 bg-white px-6 py-12 text-center"
            role="alert"
          >
            <p className="m-0 text-sm font-semibold text-rose-700">
              Unable to load courses
            </p>
            <p className="mb-4 mt-2 text-sm text-slate-500">{errorMessage}</p>
            <Button
              variant="secondary"
              onClick={() => void coursesQuery.refetch()}
            >
              Try again
            </Button>
          </div>
        ) : visibleItems.length === 0 ? (
          <div className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center">
            <SearchX
              className="mx-auto h-8 w-8 text-slate-300"
              aria-hidden="true"
            />
            <h2 className="mb-1 mt-3 text-base font-semibold text-slate-800">
              No courses found
            </h2>
            <p className="m-0 text-sm text-slate-500">
              {hasActiveFilters
                ? "No courses match the selected search, partner, and university filters."
                : "There are no courses to display."}
            </p>
          </div>
        ) : (
          <DataTable
            columns={columns}
            rows={visibleItems}
            getRowKey={(course) => course.id}
            minWidth={1120}
            ariaLabel="Course results"
            summary={
              <>
                <span className="font-semibold text-slate-900">{total}</span>{" "}
                matching courses
              </>
            }
            hint="Select a row for details"
            page={currentPage}
            pageCount={pageCount}
            onPageChange={setPage}
            onRowClick={setSelected}
            activeRowKey={selected?.id ?? null}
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
                <Badge variant="primary" dotColor="#6366f1">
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
    </main>
  );
}