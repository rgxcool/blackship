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
  ClearableSearchInput,
  DataTable,
  SearchBar,
  TableCard,
  type DataTableColumn,
} from "@/shared/ui";

const PAGE_SIZE = 20;

function partnerName(university: UniversitySummary): string {
  return (
    university.created_by_enterprise_name?.trim() ||
    (!university.created_by_enterprise_id && university.is_asterconsult
      ? "Asterconsult"
      : "")
  );
}

function updatedVersion(university: UniversitySummary): string {
  const record = university as UniversitySummary & Record<string, unknown>;
  const version = record.updated_version ?? record.updatedVersion;
  return version === undefined || version === null || version === ""
    ? ""
    : String(version);
}

export function UniversitiesPage() {
  const [query, setQuery] = useState("");
  const [partnerQuery, setPartnerQuery] = useState("");
  const [page, setPage] = useState(1);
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
      const partnerID = university.created_by_enterprise_id ?? "";
      const country =
        countryNames.get(university.country_iso.toUpperCase()) ??
        university.country_iso;
      const matchesSearch =
        !normalized ||
        [
          university.name,
          university.slug,
          partnerID,
          country,
          university.country_iso,
          partner,
        ].some((value) => value.toLocaleLowerCase().includes(normalized));
      const matchesPartner =
        !normalizedPartner ||
        partnerID.toLocaleLowerCase().includes(normalizedPartner) ||
        partner.toLocaleLowerCase().includes(normalizedPartner) ||
        (!partnerID &&
          university.is_asterconsult &&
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
        <Link
          to="/universities/$id"
          params={{ id: university.id }}
          className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 px-3 py-2 text-xs font-semibold text-slate-700 no-underline transition hover:border-indigo-200 hover:bg-indigo-50 hover:text-indigo-700"
        >
          View details{" "}
          <ArrowUpRight className="h-3.5 w-3.5" aria-hidden="true" />
        </Link>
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
          placeholder="Search by university, slug, country, or partner"
          clearLabel="Clear university search"
        />
        <div className="max-w-md text-xs font-medium text-slate-600">
          <label htmlFor="university-partner-filter">Filter by partner</label>
          <ClearableSearchInput
            id="university-partner-filter"
            list="management-partner-suggestions"
            value={partnerQuery}
            placeholder="Enter a partner name"
            clearLabel="Clear partner search"
            onChange={(value) => {
              setPartnerQuery(value);
              setPage(1);
            }}
            onClear={() => {
              setPartnerQuery("");
              setPage(1);
            }}
          />
          <datalist id="management-partner-suggestions">
            {partnerOptions.map((partner) => (
              <option key={partner} value={partner} />
            ))}
          </datalist>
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
          <TableCard
            ariaLabel="University results"
            summary={
              <>
                <span className="font-semibold text-slate-900">
                  {filtered.length}
                </span>{" "}
                matching universities
              </>
            }
            hint="Select a record to view complete details"
            page={currentPage}
            pageCount={pageCount}
            onPageChange={setPage}
          >
            <DataTable
              columns={columns}
              rows={pageItems}
              getRowKey={(university) => university.id}
              minWidth={980}
            />
          </TableCard>
        )}
      </div>
    </main>
  );
}
