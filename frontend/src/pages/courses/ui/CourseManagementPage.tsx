import { useMemo, useState } from "react";
import { Link } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { ArrowUpRight, BookOpen, SearchX } from "lucide-react";
import {
  fetchCountries,
  fetchAllCoursesByFilters,
  fetchCourseById,
  fetchCoursePage,
  fetchUniversities,
  formatDateTime,
  getPartnerName,
  statusVariant,
  type Country,
  type CourseRecord,
  type UniversitySummary,
} from "@/shared/api";
import {
  Badge,
  Button,
  Combobox,
  DataTable,
  RecordDrawer,
  SearchBar,
  drawerLinkClass,
  type DataTableColumn,
} from "@/shared/ui";

const PAGE_SIZE = 8;

type CourseResults = {
  items: CourseRecord[];
  total: number;
  hasNext: boolean;
};

export function CourseManagementPage() {
  const [query, setQuery] = useState("");
  const [appliedQuery, setAppliedQuery] = useState("");
  const [partnerQuery, setPartnerQuery] = useState("");
  const [universityQuery, setUniversityQuery] = useState("");
  const [page, setPage] = useState(1);
  const [selected, setSelected] = useState<CourseRecord | null>(null);
  const countriesQuery = useQuery({
    queryKey: ["management-country-names"],
    queryFn: async () => {
      try {
        return await fetchCountries();
      } catch {
        return [] as Country[];
      }
    },
    staleTime: 60 * 60_000,
  });
  const universitiesQuery = useQuery({
    queryKey: ["management-universities"],
    queryFn: ({ signal }) => fetchUniversities(signal),
    staleTime: 60_000,
  });
  const appliedSearch = appliedQuery.trim();
  const appliedPartnerSearch = partnerQuery.trim();
  const appliedUniversitySearch = universityQuery.trim();
  const hasActiveFilters = Boolean(
    appliedSearch || appliedPartnerSearch || appliedUniversitySearch,
  );
  const partnerEnterpriseIds = useMemo(() => {
    const normalized = appliedPartnerSearch.toLocaleLowerCase();
    if (!normalized) return new Set<string>();
    return new Set(
      (universitiesQuery.data ?? [])
        .filter(
          (university) =>
            university.created_by_enterprise_id &&
            [
              university.created_by_enterprise_name ?? "",
              university.created_by_enterprise_id,
            ].some((value) => value.toLocaleLowerCase().includes(normalized)),
        )
        .map((university) => university.created_by_enterprise_id as string),
    );
  }, [appliedPartnerSearch, universitiesQuery.data]);
  const partnerEnterpriseKey = [...partnerEnterpriseIds].sort().join(",");
  const partnerEnterpriseById = useMemo(
    () =>
      new Map(
        (universitiesQuery.data ?? [])
          .filter(
            (university) =>
              university.created_by_enterprise_id &&
              university.created_by_enterprise_name,
          )
          .map((university) => [
            university.created_by_enterprise_id as string,
            university.created_by_enterprise_name as string,
          ]),
      ),
    [universitiesQuery.data],
  );
  const partnerOptions = useMemo(
    () => [
      ...new Set([
        ...(universitiesQuery.data ?? [])
          .map(
            (university) => university.created_by_enterprise_name?.trim() ?? "",
          )
          .filter(Boolean),
        ...((universitiesQuery.data ?? []).some(
          (university) => university.is_asterconsult,
        )
          ? ["Asterconsult"]
          : []),
      ]),
    ],
    [universitiesQuery.data],
  );
  const universityOptions = useMemo(
    () =>
      [
        ...new Set(
          (universitiesQuery.data ?? [])
            .map((university) => university.name.trim())
            .filter(Boolean),
        ),
      ].sort((a, b) => a.localeCompare(b)),
    [universitiesQuery.data],
  );

  const coursesQuery = useQuery({
    queryKey: [
      "management-course-list",
      appliedSearch.toLocaleLowerCase(),
      appliedPartnerSearch.toLocaleLowerCase(),
      partnerEnterpriseKey,
      appliedUniversitySearch.toLocaleLowerCase(),
      hasActiveFilters ? "all" : page,
    ],
    queryFn: async ({ signal }): Promise<CourseResults> => {
      if (!hasActiveFilters) {
        const response = await fetchCoursePage(
          { page, limit: PAGE_SIZE },
          signal,
        );
        return {
          items: response.items ?? [],
          total: response.total,
          hasNext: response.has_next,
        };
      }

      const universityNames = appliedUniversitySearch
        ? (universitiesQuery.data
            ?.filter((university) =>
              university.name
                .toLocaleLowerCase()
                .includes(appliedUniversitySearch.toLocaleLowerCase()),
            )
            .map((university) => university.name) ??
          (universitiesQuery.isError ? [appliedUniversitySearch] : []))
        : [undefined];
      if (universityNames.length === 0)
        return { items: [], total: 0, hasNext: false };

      const courseGroups = await Promise.all(
        universityNames.map((university) =>
          fetchAllCoursesByFilters({ university }, signal),
        ),
      );
      const unique = new Map<string, CourseRecord>();
      for (const course of courseGroups.flat()) unique.set(course.id, course);
      const normalizedSearch = appliedSearch.toLocaleLowerCase();
      const countryNames = new Map(
        (countriesQuery.data ?? []).map((country) => [
          country.iso3.toLocaleUpperCase(),
          country.name,
        ]),
      );
      const universitiesById = new Map(
        (universitiesQuery.data ?? []).map((university) => [
          university.id,
          university,
        ]),
      );
      const items = [...unique.values()].filter((course) => {
        const partner = getPartnerName(
          course.course_metadata,
        ).toLocaleLowerCase();
        const matchesPartner =
          !appliedPartnerSearch ||
          partnerEnterpriseIds.has(course.created_by_enterprise_id ?? "") ||
          (course.created_by_enterprise_id ?? "")
            .toLocaleLowerCase()
            .includes(appliedPartnerSearch.toLocaleLowerCase()) ||
          (course.is_asterconsult &&
            "asterconsult".includes(
              appliedPartnerSearch.toLocaleLowerCase(),
            )) ||
          (!course.created_by_enterprise_id &&
            partner.includes(appliedPartnerSearch.toLocaleLowerCase()));
        if (!matchesPartner) return false;
        if (!normalizedSearch) return true;
        const countryISO =
          universitiesById.get(course.university_id)?.country_iso ?? "";
        const searchableValues = [
          course.title,
          course.code ?? "",
          course.id,
          countryNames.get(countryISO.toLocaleUpperCase()) ?? "",
          countryISO,
        ];
        return searchableValues.some((value) =>
          value.toLocaleLowerCase().includes(normalizedSearch),
        );
      });
      return { items, total: items.length, hasNext: false };
    },
    enabled:
      (!appliedSearch || countriesQuery.isSuccess) &&
      (!appliedSearch ||
        universitiesQuery.isSuccess ||
        universitiesQuery.isError) &&
      (!appliedUniversitySearch ||
        universitiesQuery.isSuccess ||
        universitiesQuery.isError) &&
      (!appliedPartnerSearch ||
        universitiesQuery.isSuccess ||
        universitiesQuery.isError),
    staleTime: 30_000,
  });

  const universityById = useMemo(() => {
    const result = new Map<string, UniversitySummary>();
    for (const university of universitiesQuery.data ?? [])
      result.set(university.id, university);
    return result;
  }, [universitiesQuery.data]);
  const countryByISO = useMemo(() => {
    const result = new Map<string, string>();
    for (const country of countriesQuery.data ?? [])
      result.set(country.iso3.toUpperCase(), country.name);
    return result;
  }, [countriesQuery.data]);

  const allItems = coursesQuery.data?.items ?? [];
  const total = coursesQuery.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE));
  const currentPage = Math.min(page, pageCount);
  const visibleItems = hasActiveFilters
    ? allItems.slice((currentPage - 1) * PAGE_SIZE, currentPage * PAGE_SIZE)
    : allItems;
  const errorMessage =
    coursesQuery.error instanceof Error
      ? coursesQuery.error.message
      : "The course list could not be loaded.";

  const submitSearch = (value: string) => {
    setPage(1);
    setAppliedQuery(value.trim());
  };

  const clearAllFilters = () => {
    setQuery("");
    setAppliedQuery("");
    setPartnerQuery("");
    setUniversityQuery("");
    setPage(1);
  };

  const partnerFor = (course: CourseRecord): string => {
    const university = universityById.get(course.university_id);
    return (
      partnerEnterpriseById.get(course.created_by_enterprise_id ?? "") ??
      (course.is_asterconsult
        ? "Asterconsult"
        : !course.created_by_enterprise_id
          ? getPartnerName(course.course_metadata)
          : (university?.created_by_enterprise_name ?? ""))
    );
  };
  const countryFor = (course: CourseRecord): string => {
    const university = universityById.get(course.university_id);
    return university
      ? (countryByISO.get(university.country_iso.toUpperCase()) ??
          university.country_iso)
      : "";
  };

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
      cell: (course) =>
        universityById.get(course.university_id)?.name || course.university_id,
    },
    {
      key: "country",
      header: "Country",
      className: "text-slate-600",
      cell: (course) => {
        const university = universityById.get(course.university_id);
        return university
          ? (countryByISO.get(university.country_iso.toUpperCase()) ??
              university.country_iso)
          : "—";
      },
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
        <section
          className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5"
          aria-label="Course partner and university filters"
        >
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] lg:items-end">
            <div className="block text-xs font-medium text-slate-600">
              <label htmlFor="course-partner-filter">Partner</label>
              <Combobox
                id="course-partner-filter"
                value={partnerQuery}
                options={partnerOptions}
                placeholder="Search by partner"
                clearLabel="Clear partner filter"
                onChange={(value) => {
                  setPartnerQuery(value);
                  setPage(1);
                }}
              />
            </div>
            <div className="block text-xs font-medium text-slate-600">
              <label htmlFor="course-university-filter">University</label>
              <Combobox
                id="course-university-filter"
                value={universityQuery}
                options={universityOptions}
                placeholder="Search by university"
                clearLabel="Clear university filter"
                onChange={(value) => {
                  setUniversityQuery(value);
                  setPage(1);
                }}
              />
            </div>
            <Button
              variant="secondary"
              size="sm"
              disabled={!hasActiveFilters}
              onClick={clearAllFilters}
            >
              Clear filters
            </Button>
          </div>
          {hasActiveFilters ? (
            <p className="mb-0 mt-3 text-xs text-slate-500">
              Matching{" "}
              {[
                appliedSearch && `course or country “${appliedSearch}”`,
                appliedPartnerSearch && `partner “${appliedPartnerSearch}”`,
                appliedUniversitySearch &&
                  `university “${appliedUniversitySearch}”`,
              ]
                .filter(Boolean)
                .join(" · ")}
            </p>
          ) : null}
        </section>

        {universitiesQuery.isError ? (
          <div
            className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800"
            role="status"
          >
            University names and countries could not be loaded. Course records
            remain available, but relationship details may be incomplete.
          </div>
        ) : null}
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
                  value:
                    universityById.get(selected.university_id)?.name ||
                    selected.university_id,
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