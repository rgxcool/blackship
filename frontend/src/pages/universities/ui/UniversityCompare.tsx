import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ApiRequestError, apiFetch } from "@/shared/api/client";
import { formatDateTime, type UniversitySummary } from "@/shared/api";
import { Badge, Button, Drawer, ErrorState, type BadgeVariant } from "@/shared/ui";

type Result = "different" | "combine" | "single" | "same";

interface ComparisonField {
  field: string;
  result: Result;
  /** One value per source, in source order. */
  values: unknown[];
}

/** A value that saving writes to Asterconsult's record. */
interface MergedValue {
  field: string;
  value: unknown;
  /** Asterconsult's value now. */
  current: unknown;
  changed: boolean;
  source: number;
  also_from: number[];
  reason: "newest" | "more_complete" | "only" | "same" | "combined" | "tie" | "chosen";
  /** The field a choice is sent for; fields of one group move together. */
  group: string;
  /** The different values to choose from; empty when there is no choice. */
  options: { sources: number[]; value: unknown }[];
  /** Missing when the value came from an earlier copy. */
  changed_at?: string;
}

interface ComparedCourse {
  id: string;
  name: string;
  sources: number[];
  fields: ComparisonField[];
  /** Only the values that change Asterconsult's course. */
  merged: MergedValue[];
}

interface Comparison {
  sources: {
    university_id: string;
    partner: string;
    is_asterconsult: boolean;
    status: string;
    updated_at: string;
    course_count: number;
  }[];
  fields: ComparisonField[];
  courses: ComparedCourse[];
  disagreements: number;
  merged: MergedValue[];
  version: string;
}

interface SaveResult {
  university_created: boolean;
  university_updated: boolean;
  courses_copied: number;
  courses_updated: number;
}

const REASONS: Record<MergedValue["reason"], string> = {
  newest: "newest",
  more_complete: "more complete",
  only: "only one has it",
  same: "everyone agrees",
  combined: "combined",
  tie: "same time as another partner",
  chosen: "your choice",
};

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

const FORMATTING_TAG = /<\/?(p|br|div|span|ol|ul|li|strong|b|em|i|u|h[1-6]|a)(\s[^>]*)?\/?>/i;

/** Rich text from the CRM as plain text, keeping its lines and bullets. */
function plainText(text: string): string {
  if (!FORMATTING_TAG.test(text)) return text;
  const lines = text.replace(/<li(\s[^>]*)?>/gi, "\n• ").replace(/<br\s*\/?>|<\/(p|div|li|h[1-6])>/gi, "\n");
  // parsing never runs scripts or loads anything, and only the text is used
  return (new DOMParser().parseFromString(lines, "text/html").body.textContent ?? "")
    .replace(/•\s+/g, "• ")
    .replace(/\s*\n\s*/g, "\n")
    .trim();
}

function isBlank(value: unknown): boolean {
  if (value === null || value === undefined) return true;
  if (typeof value === "string") return plainText(value).trim() === "";
  return typeof value === "object" && Object.keys(value).length === 0;
}

function Value({ value }: { value: unknown }) {
  if (isBlank(value)) return <>—</>;
  if (Array.isArray(value) && value.every((item) => typeof item !== "object")) {
    return <>{value.join(", ")}</>;
  }
  if (Array.isArray(value)) {
    return (
      <ul className="m-0 max-h-48 space-y-2 overflow-auto pl-5">
        {value.map((item, index) => (
          <li key={index}>
            <Value value={item} />
          </li>
        ))}
      </ul>
    );
  }
  if (typeof value === "object") {
    return (
      <div className="max-h-48 overflow-auto">
        {Object.entries(value as object).map(([key, item]) => (
          <div key={key}>
            <span className="text-slate-500">{fieldLabel(key)}:</span> <Value value={item} />
          </div>
        ))}
      </div>
    );
  }
  if (typeof value === "boolean") return <>{value ? "Yes" : "No"}</>;
  return <span className="whitespace-pre-line">{plainText(String(value))}</span>;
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

/** Source picked per field, by "<course id or empty>:<group>". */
type Choices = Readonly<Record<string, number>>;

interface ChoiceProps {
  partners: string[];
  choices: Choices;
  /** No source goes back to the suggested value. */
  onChoose: (key: string, source?: number) => void;
}

function MergedValues({
  values,
  courseId = "",
  partners,
  choices,
  onChoose,
}: ChoiceProps & { values: MergedValue[]; courseId?: string }) {
  return (
    <ul className="m-0 list-none divide-y divide-slate-100 rounded-xl border border-slate-200 p-0">
      {values.map((item, index) => {
        const key = `${courseId}:${item.group}`;
        const chosen = choices[key];
        const picked = item.options.find((option) => option.sources[0] === chosen);
        const value = picked ? picked.value : item.value;
        const changed = picked ? JSON.stringify(value) !== JSON.stringify(item.current) : item.changed;
        // the suggestion can be a mix that no single partner has
        const isMix = item.also_from.length > 0;
        const isTie = item.reason === "tie" && !picked;
        // fields that move together share the choice shown on the first one
        const showOptions = item.options.length > 1 && values.findIndex((other) => other.group === item.group) === index;
        return (
        <li key={item.field} className="px-3 py-2.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="font-medium text-slate-900">{fieldLabel(item.field)}</span>
            {isTie ? (
              <Badge variant="danger">Same time, please check</Badge>
            ) : changed ? (
              <Badge variant={isBlank(item.current) ? "success" : "warning"}>
                {isBlank(item.current) ? "New" : "Changes"}
              </Badge>
            ) : (
              <Badge>No change</Badge>
            )}
          </div>
          <div className="mt-1 min-w-0 break-words text-slate-800">
            {isBlank(value) ? <span className="italic text-slate-500">Empty</span> : <Value value={value} />}
          </div>
          {changed && !isBlank(item.current) ? (
            <div className="mt-1 min-w-0 break-words text-slate-500">
              Replaces: <Value value={item.current} />
            </div>
          ) : null}
          <p className="m-0 mt-1 text-xs text-slate-500">
            {picked
              ? `${picked.sources.map((source) => partners[source]).join(", ")} · ${REASONS.chosen}`
              : `${partners[item.source]} · ${REASONS[item.reason]}`}
            {!picked && item.changed_at ? ` · ${formatDateTime(item.changed_at)}` : ""}
            {!picked && isMix
              ? ` · also from ${item.also_from.map((source) => partners[source]).join(", ")}`
              : ""}
          </p>
          {showOptions ? (
            <fieldset className="m-0 mt-2 space-y-1 border-0 p-0">
              <legend className="mb-1 text-xs font-medium text-slate-500">Choose the value to save</legend>
              {isMix ? (
                <label className="flex cursor-pointer items-start gap-2">
                  <input type="radio" className="mt-1" name={key} checked={!picked} onChange={() => onChoose(key)} />
                  <span>Combined (suggested)</span>
                </label>
              ) : null}
              {item.options.map((option, optionIndex) => (
                <label key={option.sources[0]} className="flex cursor-pointer items-start gap-2">
                  <input
                    type="radio"
                    className="mt-1"
                    name={key}
                    checked={picked ? picked === option : !isMix && optionIndex === 0}
                    onChange={() => onChoose(key, option.sources[0])}
                  />
                  <span className="min-w-0 break-words">
                    <span className="text-slate-500">
                      {option.sources.map((source) => partners[source]).join(", ")}:
                    </span>{" "}
                    <Value value={option.value} />
                  </span>
                </label>
              ))}
            </fieldset>
          ) : null}
        </li>
        );
      })}
    </ul>
  );
}

function ComparisonView({
  data,
  skipped,
  onToggleCourse,
  choices,
  onChoose,
}: Omit<ChoiceProps, "partners"> & {
  data: Comparison;
  skipped: ReadonlySet<string>;
  onToggleCourse: (id: string) => void;
}) {
  const partners = data.sources.map((source) => source.partner);
  const shared = data.courses.filter((course) => course.sources.length > 1);
  const changed = shared.filter((course) => course.fields.length > 0);
  const conflicts = (course: ComparedCourse) =>
    course.fields.filter((field) => field.result === "different").length;
  const toSave = data.courses.filter((course) => course.merged.length > 0);
  const ties = (values: MergedValue[], courseId = "") =>
    new Set(
      values.filter((v) => v.reason === "tie" && choices[`${courseId}:${v.group}`] === undefined).map((v) => v.group),
    ).size;
  const tieCount =
    ties(data.merged) +
    toSave.filter((course) => !skipped.has(course.id)).reduce((sum, course) => sum + ties(course.merged, course.id), 0);
  const isNew = (course: ComparedCourse) => !course.sources.some((source) => data.sources[source].is_asterconsult);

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

      {hasPartner(data) ? (
        <>
          <section aria-labelledby="save-university">
            <h3 id="save-university" className="m-0 mb-1 font-semibold text-slate-900">
              What will be saved
            </h3>
            <p className="m-0 mb-3 text-slate-500">
              The newest value wins. For descriptions and lists, the more complete one wins. Campuses are combined.
            </p>
            {tieCount > 0 ? (
              <p role="note" className="m-0 mb-3 rounded-lg bg-red-50 px-3 py-2 text-red-700">
                {plural(tieCount, "value")} changed at the same time in different partners. Please check them below.
              </p>
            ) : null}
            <MergedValues values={data.merged} partners={partners} choices={choices} onChoose={onChoose} />
          </section>
          <section aria-labelledby="save-courses">
            <h3 id="save-courses" className="m-0 mb-1 font-semibold text-slate-900">
              Courses to save ({toSave.filter((course) => !skipped.has(course.id)).length} of {toSave.length})
            </h3>
            <p className="m-0 mb-3 text-slate-500">
              Untick a course to leave it out. {data.courses.length - toSave.length} already up to date.
            </p>
            <div className="space-y-2">
              {toSave.map((course) => (
                <div key={course.id} className="flex items-start gap-3 rounded-xl border border-slate-200 p-3">
                  <input
                    type="checkbox"
                    aria-label={`Save ${course.name}`}
                    className="mt-1"
                    checked={!skipped.has(course.id)}
                    onChange={() => onToggleCourse(course.id)}
                  />
                  <details className="min-w-0 flex-1">
                    <summary className="cursor-pointer font-medium text-slate-900">
                      {course.name}{" "}
                      <span className="font-normal text-slate-500">
                        ({isNew(course) ? "new course" : plural(course.merged.length, "change")}
                        {ties(course.merged, course.id) > 0 ? `, ${ties(course.merged, course.id)} to check` : ""})
                      </span>
                    </summary>
                    <div className="mt-3">
                      <MergedValues
                        values={course.merged}
                        courseId={course.id}
                        partners={partners}
                        choices={choices}
                        onChoose={onChoose}
                      />
                    </div>
                  </details>
                </div>
              ))}
            </div>
          </section>
        </>
      ) : null}

      {data.sources.length > 1 ? (
        <details>
          <summary className="cursor-pointer font-semibold text-slate-900">Compare every partner&apos;s values</summary>
          <div className="mt-4 flex flex-col gap-6">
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
          </div>
        </details>
      ) : null}
    </div>
  );
}

function hasPartner(data: Comparison): boolean {
  return data.sources.some((source) => !source.is_asterconsult);
}

function Summary({ universityId }: { universityId: string }) {
  const queryClient = useQueryClient();
  // Everything starts selected, so only the unticked IDs are remembered.
  const [skipped, setSkipped] = useState<ReadonlySet<string>>(new Set());
  const [choices, setChoices] = useState<Choices>({});
  const comparison = useQuery({
    queryKey: ["management-university-comparison", universityId],
    queryFn: ({ signal }) =>
      apiFetch<Comparison>(`/compare-university?id=${encodeURIComponent(universityId)}`, { signal }),
    // the values must not change under the admin while they review them
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    staleTime: 0,
  });
  const save = useMutation({
    mutationFn: (version: string) =>
      apiFetch<SaveResult>("/save-university-summary", {
        method: "POST",
        body: JSON.stringify({ id: universityId, version, skip_course_ids: [...skipped],
          choices: Object.entries(choices).map(([key, source]) => {
            const split = key.lastIndexOf(":");
            return { course_id: key.slice(0, split), field: key.slice(split + 1), source };
          }),
        }),
      }),
    onSuccess: () => queryClient.invalidateQueries(),
  });
  const choose = (key: string, source?: number) => {
    const next = { ...choices };
    if (source === undefined) delete next[key];
    else next[key] = source;
    setChoices(next);
  };
  const toggleCourse = (id: string) => {
    const next = new Set(skipped);
    if (!next.delete(id)) next.add(id);
    setSkipped(next);
  };

  if (save.data) {
    return (
      <p role="status" className="m-0 text-sm text-slate-700">
        {save.data.university_created
          ? "University saved to Asterconsult as a draft."
          : save.data.university_updated
            ? "Asterconsult's university was updated."
            : "The university details were already up to date."}{" "}
        Courses added: {save.data.courses_copied}. Updated: {save.data.courses_updated}.
      </p>
    );
  }
  if (comparison.isFetching) {
    return <p role="status" className="m-0 text-sm text-slate-500">Comparing…</p>;
  }
  if (!comparison.data) {
    return (
      <ErrorState
        title="Unable to load the summary"
        message={comparison.error?.message ?? "Unknown error"}
        onRetry={() => void comparison.refetch()}
      />
    );
  }

  const data = comparison.data;
  const nothingToSave =
    Object.keys(choices).length === 0 &&
    !data.merged.some((item) => item.changed) &&
    !data.courses.some((course) => course.merged.length > 0 && !skipped.has(course.id));
  const outdated = save.error instanceof ApiRequestError && save.error.status === 409;

  return (
    <>
      <ComparisonView data={data} skipped={skipped} onToggleCourse={toggleCourse} choices={choices} onChoose={choose} />
      {hasPartner(data) ? (
        <div className="sticky -bottom-5 -mx-4 mt-6 -mb-5 border-t border-slate-200 bg-white px-4 py-3 sm:-mx-6 sm:px-6">
          {save.isError ? (
            <p role="alert" className="m-0 mb-2 text-sm text-red-600">
              {save.error.message}
            </p>
          ) : null}
          {outdated ? (
            <Button
              fullWidth
              onClick={() => {
                save.reset();
                setChoices({}); // the sources may have changed
                void comparison.refetch();
              }}
            >
              Review again
            </Button>
          ) : (
            <Button fullWidth loading={save.isPending} disabled={nothingToSave} onClick={() => save.mutate(data.version)}>
              {nothingToSave ? "Nothing to save" : "Save to Asterconsult"}
            </Button>
          )}
        </div>
      ) : null}
    </>
  );
}

export function UniversityCompareDrawer({
  university,
  onClose,
}: {
  university: UniversitySummary | null;
  onClose: () => void;
}) {
  return (
    <Drawer
      open={university !== null}
      onClose={onClose}
      title={university?.name || "University summary"}
      description="The best values from every partner. Nothing is saved until you click Save."
    >
      {university ? <Summary key={university.id} universityId={university.id} /> : null}
    </Drawer>
  );
}
