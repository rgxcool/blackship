import { useMemo, useState } from "react";
import { Link } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { ArrowUpRight, GraduationCap, SearchX } from "lucide-react";
import {
  fetchCountries,
  fetchUniversities,
  fetchUniversityById,
  formatDateTime,
  statusVariant,
  type Country,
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

function partnerName(university: UniversitySummary): string {
  return (
    university.created_by_enterprise_name?.trim() ||
    (!university.created_by_enterprise_id && university.is_asterconsult
      ? "Asterconsult"
      : "")
  );
}

export function UniversitiesPage() {
  const [query, setQuery] = useState("");
  const [partnerQuery, setPartnerQuery] = useState("");
  const [page, setPage] = useState(1);
  const [selected, setSelected] = useState<UniversitySummary | null>(null);
  const universitiesQuery = useQuery({
    queryKey: ["management-universities"],
    queryFn: ({ signal }) => fetchUniversities(signal),
    staleTime: 60_000,
  });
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

  const countryNames = useMemo(() => {
    const result = new Map<string, string>();
    for (const country of countriesQuery.data ?? []) {
      result.set(country.iso3.toUpperCase(), country.name);
    }
    return result;
  }, [countriesQuery.data]);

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

  const filtered = useMemo(() => {
    const normalized = query.trim().toLocaleLowerCase();
    const normalizedPartner = partnerQuery.trim().toLocaleLowerCase();
    const items = universitiesQuery.data ?? [];
    if (!normalized && !normalizedPartner) return items;

    return items.filter((university) => {
      const partner = partnerName(university);
      const country =
        countryNames.get(university.country_iso.toUpperCase()) ??
        university.country_iso;
      const matchesSearch =
        !normalized ||
        [
          university.name,
          university.slug,
          country,
          university.country_iso,
          partner,
        ].some((value) => value.toLocaleLowerCase().includes(normalized));
      const matchesPartner =
        !normalizedPartner ||
        partner.toLocaleLowerCase().includes(normalizedPartner) ||
        (university.is_asterconsult &&
          "asterconsult".includes(normalizedPartner));
      return matchesSearch && matchesPartner;
    });
  }, [countryNames, partnerQuery, query, universitiesQuery.data]);

  const pageCount = Math.max(1, Math.ceil(filtered.length / PAGE_SIZE));
  const currentPage = Math.min(page, pageCount);
  const pageItems = filtered.slice(
    (currentPage - 1) * PAGE_SIZE,
    currentPage * PAGE_SIZE,
  );
  const detailIds = pageItems.map((item) => item.id).join(",");
  const detailsQuery = useQuery({
    queryKey: ["management-university-row-details", detailIds],
    queryFn: async ({ signal }) => {
      const details = await Promise.all(
        pageItems.map(async (university) => {
          try {
            return await fetchUniversityById(university.id, signal);
          } catch {
            return null;
          }
        }),
      );
      return new Map(
        details
          .filter((detail) => detail !== null)
          .map((detail) => [detail.id, detail]),
      );
    },
    enabled: pageItems.length > 0,
    staleTime: 60_000,
  });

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

  const columns: DataTableColumn<UniversitySummary>[] = [
    {
      key: "university",
      header: "University",
      cell: (university) => (
        <>
          <p className="m-0 font-semibold text-slate-900">
            {university.name || "Unnamed university"}
          </p>
          <p className="mb-0 mt-1 text-xs text-slate-500">
            {university.slug || university.id}
          </p>
          <p className="mb-0 mt-1 font-mono text-[11px] text-slate-400">
            Enterprise ID: {university.created_by_enterprise_id || "—"}
          </p>
        </>
      ),
    },
    {
      key: "country",
      header: "Country",
      cell: (university) => {
        const country =
          countryNames.get(university.country_iso.toUpperCase()) ??
          university.country_iso;
        return (
          <>
            <span className="font-medium text-slate-700">{country || "—"}</span>
            <p className="m-0 mt-1 text-xs text-slate-400">
              {university.country_iso || "—"}
            </p>
          </>
        );
      },
    },
    {
      key: "partner",
      header: "Partner",
      cell: (university) => {
        const partner = partnerName(university);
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
      cell: (university) =>
        formatDateTime(
          detailsQuery.data?.get(university.id)?.updated_at ??
            university.updated_at,
        ),
    },
    {
      key: "status",
      header: "Status",
      cell: (university) => (
        <Badge
          variant={statusVariant(university.status)}
          dotColor={
            university.status?.toLowerCase() === "published"
              ? "#059669"
              : undefined
          }
        >
          {university.status || "Unknown"}
        </Badge>
      ),
    },
    {
      key: "action",
      header: "Action",
      align: "right",
      cell: (university) => (
        <span className="inline-flex items-center gap-2">
          <button
            type="button"
            onClick={(event) => {
              event.stopPropagation();
              setSelected(university);
            }}
            aria-label={`View details of ${university.name || "university"}`}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-700 transition hover:border-indigo-200 hover:bg-indigo-50 hover:text-indigo-700"
          >
            View details
          </button>
          <Link
            to="/universities/$id"
            params={{ id: university.id }}
            onClick={(event) => event.stopPropagation()}
            aria-label={`Open ${university.name || "university"} page`}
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
              <GraduationCap className="h-4 w-4" aria-hidden="true" /> Directory
              management
            </p>
            <h1 className="m-0 text-2xl font-semibold tracking-tight text-slate-950 sm:text-3xl">
              Universities
            </h1>
            <p className="mb-0 mt-2 max-w-2xl text-sm text-slate-500">
              Search and manage university records, partner details, and
              publishing status.
            </p>
          </div>
          <Badge variant="outline" size="md">
            {universitiesQuery.data?.length ?? 0} records
          </Badge>
        </div>

        <SearchBar
          query={query}
          onQueryChange={(value) => {
            setQuery(value);
            setPage(1);
          }}
          label="Search universities"
          placeholder="Search by university, slug, country, or partner name"
          clearLabel="Clear university search"
        />
        <div className="max-w-md text-xs font-medium text-slate-600">
          <label htmlFor="university-partner-filter">Filter by partner</label>
          <Combobox
            id="university-partner-filter"
            value={partnerQuery}
            options={partnerOptions}
            placeholder="Enter a partner name"
            clearLabel="Clear partner filter"
            onChange={(value) => {
              setPartnerQuery(value);
              setPage(1);
            }}
          />
        </div>

        {universitiesQuery.isPending ? (
          <div
            className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center text-sm text-slate-500"
            role="status"
          >
            Loading universities…
          </div>
        ) : universitiesQuery.isError ? (
          <div
            className="rounded-xl border border-rose-200 bg-white px-6 py-12 text-center"
            role="alert"
          >
            <p className="m-0 text-sm font-semibold text-rose-700">
              Unable to load universities
            </p>
            <p className="mb-4 mt-2 text-sm text-slate-500">{errorMessage}</p>
            <Button
              variant="secondary"
              onClick={() => void universitiesQuery.refetch()}
            >
              Try again
            </Button>
          </div>
        ) : filtered.length === 0 ? (
          <div className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center">
            <SearchX
              className="mx-auto h-8 w-8 text-slate-300"
              aria-hidden="true"
            />
            <h2 className="mb-1 mt-3 text-base font-semibold text-slate-800">
              No universities found
            </h2>
            <p className="m-0 text-sm text-slate-500">
              Try another name, slug, country, or partner.
            </p>
          </div>
        ) : (
          <DataTable
            columns={columns}
            rows={pageItems}
            getRowKey={(university) => university.id}
            minWidth={980}
            ariaLabel="University results"
            summary={
              <>
                <span className="font-semibold text-slate-900">
                  {filtered.length}
                </span>{" "}
                matching universities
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
        recordLabel="university"
        eyebrow={
          selected ? (
            <>
              <Badge variant={statusVariant(selected.status)}>
                {selected.status || "Unknown"}
              </Badge>
              {partnerName(selected) ? (
                <Badge variant="primary" dotColor="#6366f1">
                  {partnerName(selected)}
                </Badge>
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
                  value:
                    countryNames.get(selected.country_iso.toUpperCase()) ??
                    selected.country_iso,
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
    </main>
  );
}