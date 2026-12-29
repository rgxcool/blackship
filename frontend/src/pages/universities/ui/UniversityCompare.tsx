import { useQuery } from "@tanstack/react-query";
import { apiFetch } from "@/shared/api/client";
import { formatDateTime, type UniversitySummary } from "@/shared/api";
import { Badge, Drawer, ErrorState, type BadgeVariant } from "@/shared/ui";

type Result = "different" | "combine" | "single" | "same";

interface ComparisonField {
  field: string;
  result: Result;
  /** One value per source, in source order. */
  values: unknown[];
}

interface Comparison {
  sources: {
    university_id: string;
    partner: string;
    status: string;
    updated_at: string;
    course_count: number;
  }[];
  fields: ComparisonField[];
  courses: { name: string; sources: number[]; fields: ComparisonField[] }[];
  disagreements: number;
}

const RESULTS: Record<Result, { label: string; variant: BadgeVariant }> = {
  different: { label: "Disagree", variant: "danger" },
  combine: { label: "Can be combined", variant: "primary" },
  single: { label: "Only one has it", variant: "warning" },
  same: { label: "Agree", variant: "success" },
};
const ORDER = Object.keys(RESULTS) as Result[];

function plural(count: number, word: string): string {
  return `${count} ${word}${count === 1 ? "" : "s"}`;
}

function fieldLabel(field: string): string {
  const text = field.replaceAll("_", " ").replaceAll(".", " › ");
  return text.charAt(0).toUpperCase() + text.slice(1);
}

function isBlank(value: unknown): boolean {
  if (value === null || value === undefined) return true;
  if (typeof value === "string") return value.trim() === "";
  return typeof value === "object" && Object.keys(value).length === 0;
}

function Value({ value }: { value: unknown }) {
  if (Array.isArray(value) && value.every((item) => typeof item !== "object")) {
    return <>{value.join(", ")}</>;
  }
  if (typeof value === "object") {
    return (
      <pre className="m-0 max-h-48 overflow-auto whitespace-pre-wrap break-words font-mono text-xs leading-5">
        {JSON.stringify(value, null, 2)}
      </pre>
    );
  }
  if (typeof value === "boolean") return <>{value ? "Yes" : "No"}</>;
  return <>{String(value)}</>;
}

function Fields({ fields, partners }: { fields: ComparisonField[]; partners: string[] }) {
  const sorted = [...fields].sort((a, b) => ORDER.indexOf(a.result) - ORDER.indexOf(b.result));
  return (
    <ul className="m-0 list-none space-y-2 p-0">
      {sorted.map(({ field, result, values }) => {
        const filled = values.flatMap((value, i) => (isBlank(value) ? [] : [{ partner: partners[i], value, i }]));
        // everyone who filled it in agrees, so the value is shown once
        const rows = result === "same" ? [{ ...filled[0], partner: filled.map((f) => f.partner).join(", ") }] : filled;
        return (
          <li key={field} className="rounded-xl border border-slate-200 p-3">
            <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
              <span className="font-medium text-slate-900">{fieldLabel(field)}</span>
              <Badge variant={RESULTS[result].variant}>{RESULTS[result].label}</Badge>
            </div>
            <dl className="m-0 space-y-2">
              {rows.map(({ partner, value, i }) => (
                <div key={i}>
                  <dt className="text-xs text-slate-500">{partner}</dt>
                  <dd className="m-0 min-w-0 break-words text-slate-800">
                    <Value value={value} />
                  </dd>
                </div>
              ))}
            </dl>
          </li>
        );
      })}
    </ul>
  );
}

function ComparisonView({ data }: { data: Comparison }) {
  const partners = data.sources.map((source) => source.partner);
  const shared = data.courses.filter((course) => course.sources.length > 1);
  const changed = shared.filter((course) => course.fields.length > 0);
  const conflicts = (course: Comparison["courses"][number]) =>
    course.fields.filter((field) => field.result === "different").length;

  return (
    <div className="flex flex-col gap-6 text-sm text-slate-700">
      <section aria-label="Overview">
        <p className="m-0 mb-3 text-base font-semibold text-slate-900">
          {plural(data.sources.length, "source")}, {plural(data.courses.length, "course")},{" "}
          {plural(data.disagreements, "disagreement")}
        </p>
        <ul className="m-0 list-none divide-y divide-slate-100 rounded-xl border border-slate-200 p-0">
          {data.sources.map((source) => (
            <li key={source.university_id} className="px-3 py-2.5">
              <span className="font-medium text-slate-900">{source.partner}</span>
              <span className="block text-xs text-slate-500">
                {source.status} · {plural(source.course_count, "course")} · Updated {formatDateTime(source.updated_at)}
              </span>
            </li>
          ))}
        </ul>
        {data.sources.length === 1 ? (
          <p className="m-0 mt-3">Nobody else has this university yet, so there is nothing to compare.</p>
        ) : null}
      </section>

      {data.sources.length > 1 ? (
        <>
          <section aria-labelledby="compare-university">
            <h3 id="compare-university" className="m-0 mb-3 font-semibold text-slate-900">
              University details
            </h3>
            <Fields fields={data.fields} partners={partners} />
          </section>
          <section aria-labelledby="compare-courses">
            <h3 id="compare-courses" className="m-0 mb-1 font-semibold text-slate-900">
              Courses
            </h3>
            <p className="m-0 mb-3 text-slate-500">
              {shared.length} in more than one source ({shared.length - changed.length} identical).{" "}
              {data.courses.length - shared.length} in only one source.
            </p>
            <div className="space-y-2">
              {[...changed]
                .sort((a, b) => conflicts(b) - conflicts(a))
                .map((course) => (
                  <details key={`${course.name}-${data.courses.indexOf(course)}`} className="rounded-xl border border-slate-200 p-3">
                    <summary className="cursor-pointer font-medium text-slate-900">
                      {course.name}{" "}
                      <span className="font-normal text-slate-500">({plural(conflicts(course), "different value")})</span>
                    </summary>
                    <div className="mt-3">
                      <Fields fields={course.fields} partners={partners} />
                    </div>
                  </details>
                ))}
              {data.sources.map((source, i) => {
                const only = data.courses.filter((course) => course.sources.length === 1 && course.sources[0] === i);
                return only.length > 0 ? (
                  <details key={source.university_id} className="rounded-xl border border-slate-200 p-3">
                    <summary className="cursor-pointer font-medium text-slate-900">
                      Only in {source.partner} ({only.length})
                    </summary>
                    <ul className="mb-0 mt-3 space-y-1 pl-5">
                      {only.map((course, index) => (
                        <li key={index}>{course.name}</li>
                      ))}
                    </ul>
                  </details>
                ) : null;
              })}
            </div>
          </section>
        </>
      ) : null}
    </div>
  );
}

export function UniversityCompareDrawer({
  university,
  onClose,
}: {
  university: UniversitySummary | null;
  onClose: () => void;
}) {
  const comparison = useQuery({
    queryKey: ["management-university-comparison", university?.id],
    queryFn: ({ signal }) =>
      apiFetch<Comparison>(`/compare-university?id=${encodeURIComponent(university?.id ?? "")}`, { signal }),
    enabled: university !== null,
  });

  return (
    <Drawer
      open={university !== null}
      onClose={onClose}
      title={university?.name || "University summary"}
      description="Each partner's version side by side. Nothing is changed."
    >
      {university === null ? null : comparison.isPending ? (
        <p role="status" className="text-sm text-slate-500">Comparing…</p>
      ) : comparison.isError ? (
        <ErrorState
          title="Unable to load the summary"
          message={comparison.error.message}
          onRetry={() => void comparison.refetch()}
        />
      ) : (
        <ComparisonView data={comparison.data} />
      )}
    </Drawer>
  );
}
