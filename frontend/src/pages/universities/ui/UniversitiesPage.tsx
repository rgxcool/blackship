import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { ArrowUpRight, Filter, Plus } from "lucide-react";
import {
  fetchUniversityById,
  fetchUniversityPage,
  universityPartnersQueryOptions,
  formatDateTime,
  statusVariant,
  updateUniversity,
  type UniversitySummary,
} from "@/shared/api";
import {
  Badge,
  Button,
  Combobox,
  CountryFlag,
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
import { UniversityCreate, UniversityDelete, UniversityUpdate } from "@/pages/universities/ui/UniversityEditors";
import { UniversityCopyDrawer } from "@/pages/universities/ui/UniversityCopy";
import { UniversityCompareDrawer } from "@/pages/universities/ui/UniversityCompare";
import { useDebouncedValue, useLastPageFallback } from "@/shared/lib";

const PAGE_SIZE = 20;

function partnerName(university: UniversitySummary): string {
  return (
    university.created_by_enterprise_name?.trim() ||
    (!university.created_by_enterprise_id && university.is_asterconsult
      ? "Asterconsult"
      : "")
  );
}

export function UniversitiesPage({
  page,
  onPageChange,
}: {
  page: number;
  onPageChange: (page: number) => void;
}) {
  const [query, setQuery] = useState("");
  const [partnerQuery, setPartnerQuery] = useState("");
  const [asterconsultOnly, setAsterconsultOnly] = useState(false);
  const [creating, setCreating] = useState(false);
  const [copying, setCopying] = useState<UniversitySummary | null>(null);
  const [comparing, setComparing] = useState<UniversitySummary | null>(null);
  const [selected, setSelected] =useState<UniversitySummary | null>(null);
  // Search and partner filtering run in the API, so wait for typing to pause
  // instead of sending a request on every keystroke.
  const search = useDebouncedValue(query.trim());
  const partner = useDebouncedValue(partnerQuery.trim());

  // Only the visible page is requested; nothing beyond it is downloaded.
  const universitiesQuery = useQuery({
    queryKey: [
      "management-universities",
      page,
      search.toLocaleLowerCase(),
      partner.toLocaleLowerCase(),
      asterconsultOnly,
    ],
    queryFn: ({ signal }) =>
      fetchUniversityPage(
        {
          page,
          pageSize: PAGE_SIZE,
          q: search,
          partner,
          isAsterconsult: asterconsultOnly || undefined,
        },
        signal,
      ),
    placeholderData: keepPreviousData,
    staleTime: 60_000,
  });
  // Suggestions are requested only once the person focuses the filter.
  const [partnerFocused, setPartnerFocused] = useState(false);
  const partnersQuery = useQuery({
    ...universityPartnersQueryOptions,
    enabled: partnerFocused,
  });
  const partnerOptions = partnersQuery.data ?? [];

  const pageItems = universitiesQuery.data?.items ?? [];
  const total = universitiesQuery.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE));
  useLastPageFallback(page, pageCount, universitiesQuery.isSuccess && !universitiesQuery.isPlaceholderData, onPageChange);
  const currentPage = Math.min(page, pageCount);
  const recordQuery = useQuery({
    queryKey: ["management-university", selected?.id],
    queryFn: ({ signal }) => fetchUniversityById(selected?.id ?? "", signal),
    enabled: Boolean(selected),
  });
  const selectedIndex = selected
    ? pageItems.findIndex((item) => item.id === selected.id)
    : -1;
  const previous = selectedIndex > 0 ? pageItems[selectedIndex - 1] : undefined;
  const next =
    selectedIndex >= 0 && selectedIndex < pageItems.length - 1
      ? pageItems[selectedIndex + 1]
      : undefined;

  const errorMessage =
    universitiesQuery.error instanceof Error
      ? universitiesQuery.error.message
      : "The university list could not be loaded.";
  const hasActiveFilters = Boolean(query.trim() || partnerQuery.trim() || asterconsultOnly);

  const clearAllFilters = () => {
    setQuery("");
    setPartnerQuery("");
    setAsterconsultOnly(false);
    onPageChange(1);
  };
  const changeFilter = (setter: (value: string) => void) => (value: string) => {
    setter(value);
    onPageChange(1);
  };

  const columns: DataTableColumn<UniversitySummary>[] = [
    {
      key: "university",
      header: "University",
      width: "22%",
      cell: (university) => {
        const name = university.name || "Unnamed university";
        return (
          <div className="flex min-w-0 items-center gap-3">
            <div className="min-w-0">
              <button
                type="button"
                onClick={(event) => {
                  event.stopPropagation();
                  setSelected(university);
                }}
                className="block max-w-full cursor-pointer truncate border-0 bg-transparent p-0 text-left font-[inherit] text-sm font-semibold text-slate-900 hover:text-brand"
              >
                {name}
              </button>
              <p className="m-0 truncate text-xs text-slate-500">
                {university.slug || university.id}
              </p>
            </div>
          </div>
        );
      },
    },
    {
      key: "country",
      header: "Country",
      width: "14%",
      cell: (university) => {
        const country = university.country_name;
        return country ? (
          <span className="inline-flex items-center gap-2 text-slate-700">
            <CountryFlag code={university.country_iso} />
            <span>{country}</span>
          </span>
        ) : (
          <span className="text-slate-400">—</span>
        );
      },
    },
    {
      key: "partner",
      header: "Partner",
      width: "13%",
      cell: (university) => {
        const partner = partnerName(university);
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
      width: "17%",
      className: "whitespace-nowrap tabular-nums text-slate-600",
      cell: (university) => formatDateTime(university.updated_at),
    },
    {
      key: "status",
      header: "Status",
      width: "12%",
      cell: (university) => (
        <StatusSelect
          status={university.status}
          recordName={university.name || "university"}
          onSave={(status) =>
            updateUniversity({ id: university.id, status }, university.created_by_enterprise_id)
          }
        />
      ),
    },
    {
      key: "action",
      header: <span className="sr-only">Open full page</span>,
      align: "right",
      width: "22%",
      cell: (university) => (
        <span className="inline-flex items-center justify-end gap-1">
        <Button
          variant="outline"
          size="sm"
          aria-label={`Summary of ${university.name || "university"} across partners`}
          onClick={(event) => {
            event.stopPropagation();
            setComparing(university);
          }}
        >
          Summary
        </Button>
        {university.created_by_enterprise_id ? (
          <Button
            variant="outline"
            size="sm"
            aria-label={`Copy ${university.name || "university"} to Asterconsult`}
            onClick={(event) => {
              event.stopPropagation();
              setCopying(university);
            }}
          >
            Copy
          </Button>
        ) : null}
        <Link
          to="/universities/$id"
          params={{ id: university.id }}
          onClick={(event) => event.stopPropagation()}
          aria-label={`Open ${university.name || "university"} page`}
          title="Open full page"
          className="inline-grid h-8 w-8 place-items-center rounded-lg text-slate-400 no-underline transition hover:bg-brand-tint hover:text-brand"
        >
          <ArrowUpRight className="h-4 w-4" aria-hidden="true" />
        </Link>
        </span>
      ),
    },
  ];

  return (
    <main className="flex min-h-0 flex-1 flex-col overflow-hidden bg-slate-50 px-3 py-3 sm:px-6 sm:py-5">
      <div className="mx-auto flex min-h-0 w-full max-w-7xl flex-1 flex-col gap-3">
        <PageHeader
          title="Universities"
          description="Search and manage university records, partners, and publishing status."
          actions={
            universitiesQuery.isError || universitiesQuery.isPending ? null : (
              <div className="flex items-center gap-2">
                <RecordCount total={total} />
                <Button leftIcon={<Plus className="h-4 w-4" />} onClick={() => setCreating(true)}>
                  Add university
                </Button>
              </div>
            )
          }
        />

        <DirectoryToolbar
          ariaLabel="University search and filters"
          query={query}
          onQueryChange={changeFilter(setQuery)}
          searchLabel="Search universities"
          searchPlaceholder="Search name, slug, country…"
          activeFilterCount={Number(Boolean(partnerQuery.trim())) + Number(asterconsultOnly)}
          hasActiveFilters={hasActiveFilters}
          onClearAll={clearAllFilters}
        >
          <ToolbarField label="Partner" htmlFor="university-partner-filter">
            <div onFocus={() => setPartnerFocused(true)}>
              <Combobox
                id="university-partner-filter"
                value={partnerQuery}
                options={partnerOptions}
                placeholder="Any partner"
                clearLabel="Clear partner filter"
                onChange={changeFilter(setPartnerQuery)}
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

        {universitiesQuery.isPending ? (
          <TableSkeleton />
        ) : universitiesQuery.isError ? (
          <ErrorState
            title="Unable to load universities"
            message={errorMessage}
            onRetry={() => void universitiesQuery.refetch()}
          />
        ) : pageItems.length === 0 ? (
          <EmptyState
            title="No universities found"
            body="Try another name, slug, country, or partner."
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
            rows={pageItems}
            getRowKey={(university) => university.id}
            minWidth={900}
            ariaLabel="University results"
            page={currentPage}
            pageCount={pageCount}
            pageSize={PAGE_SIZE}
            total={total}
            onPageChange={onPageChange}
            onRowClick={setSelected}
            activeRowKey={selected?.id ?? null}
            isRefreshing={universitiesQuery.isPlaceholderData}
          />
        )}
      </div>

      <RecordDrawer
        open={selected !== null}
        onClose={() => setSelected(null)}
        recordLabel="university"
        eyebrow={
          selected ? (
            <>
              <Badge variant={statusVariant(selected.status)}>
                {selected.status || "Unknown"}
              </Badge>
              {partnerName(selected) ? (
                <Badge variant="primary" dotColor="#6d28d9">
                  {partnerName(selected)}
                </Badge>
              ) : null}
              {typeof selected.updated_version === "number" ? (
                <Badge variant="outline">v{selected.updated_version}</Badge>
              ) : null}
            </>
          ) : null
        }
        title={selected?.name || "University"}
        description={selected?.slug || selected?.id}
        highlights={
          selected
            ? [
                {
                  label: "Country",
                  value: selected.country_name || selected.country_iso,
                },
                { label: "Partner", value: partnerName(selected) },
                {
                  label: "Enterprise ID",
                  value: selected.created_by_enterprise_id ? (
                    <code className="break-all font-mono text-xs">
                      {selected.created_by_enterprise_id}
                    </code>
                  ) : null,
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
                  content: <UniversityUpdate university={recordQuery.data} />,
                },
                {
                  key: "delete",
                  label: "Delete",
                  content: (
                    <UniversityDelete
                      university={recordQuery.data}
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
            <Link
              to="/universities/$id"
              params={{ id: selected.id }}
              className={drawerLinkClass.primary}
            >
              Open full page
              <ArrowUpRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          ) : null
        }
      />

      <UniversityCopyDrawer university={copying} onClose={() => setCopying(null)} />
      <UniversityCompareDrawer university={comparing} onClose={() => setComparing(null)} />

      <Drawer
        open={creating}
        onClose={() => setCreating(false)}
        title="Add university"
        description="Created as Asterconsult (platform)"
      >
        <UniversityCreate />
      </Drawer>
    </main>
  );
}