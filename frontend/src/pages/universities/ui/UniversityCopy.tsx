import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiFetch } from "@/shared/api/client";
import { fetchCoursesByUniversity } from "@/shared/api/management";
import type { UniversitySummary } from "@/shared/api";
import { Button, Drawer } from "@/shared/ui";

interface CopyResult {
  university_id: string;
  university_created: boolean;
  university_updated: boolean;
  courses_copied: number;
  courses_updated: number;
  courses_skipped: number;
}

const UNIVERSITY_FIELDS = [
  ["logo_url", "Logo"],
  ["website", "Website"],
  ["basic_description", "Description"],
  ["email", "Email"],
  ["location", "Location"],
  ["state", "State"],
  ["campuses", "Campuses"],
  ["education_levels", "Education levels"],
  ["university_info", "University info"],
  ["properties", "Properties"],
  ["requirements", "Requirements"],
  ["english_requirements", "English requirements"],
  ["financial_requirements", "Financial requirements"],
  ["key_dates", "Key dates"],
  ["intakes", "Intakes"],
] as const;

function CopyForm({ university }: { university: UniversitySummary }) {
  const queryClient = useQueryClient();
  // Everything starts selected, so only the unticked IDs are remembered.
  const [unticked, setUnticked] = useState<ReadonlySet<string>>(new Set());
  const [skipped, setSkipped] = useState<ReadonlySet<string>>(new Set());
  const toggleField = (field: string) => {
    const next = new Set(skipped);
    if (!next.delete(field)) next.add(field);
    setSkipped(next);
  };
  const courses = useQuery({
    queryKey: ["copy-university-courses", university.id],
    queryFn: ({ signal }) => fetchCoursesByUniversity(university.name ?? "", university.id, signal),
  });
  const items = courses.data ?? [];
  const selected = items.filter((course) => !unticked.has(course.id)).map((course) => course.id);
  const copy = useMutation({
    mutationFn: () =>
      apiFetch<CopyResult>("/copy-university", {
        method: "POST",
        body: JSON.stringify({ id: university.id, course_ids: selected, skip_fields: [...skipped] }),
      }),
    onSuccess: () => queryClient.invalidateQueries(),
  });

  const toggle = (id: string) => {
    const next = new Set(unticked);
    if (!next.delete(id)) next.add(id);
    setUnticked(next);
  };

  if (copy.data) {
    return (
      <p role="status" className="text-sm text-slate-700">
        {copy.data.university_created
          ? "University saved as Asterconsult (draft)."
          : copy.data.university_updated
            ? "Asterconsult's university was updated."
            : "Asterconsult already had this university."}{" "}
        Courses added: {copy.data.courses_copied}. Updated: {copy.data.courses_updated}. Unchanged:{" "}
        {copy.data.courses_skipped}.
      </p>
    );
  }

  return (
    <div className="flex flex-col gap-3 text-sm text-slate-700">
      <p className="m-0">
        {university.name} ({university.country_name || university.country_iso}). The copy is saved
        under Asterconsult (new records start as drafts). If Asterconsult already has it, the latest
        data is merged into that record. The source record is not changed.
      </p>
      <fieldset className="m-0 border-0 p-0">
        <legend className="mb-2 font-semibold">University data</legend>
        <p className="mt-0 mb-2 text-slate-500">
          Name and country are always copied. Unticked fields are not copied or updated.
        </p>
        <div className="grid grid-cols-2 gap-2">
          {UNIVERSITY_FIELDS.map(([field, label]) => (
            <label key={field} className="flex cursor-pointer items-start gap-2">
              <input type="checkbox" checked={!skipped.has(field)} onChange={() => toggleField(field)} />
              <span>{label}</span>
            </label>
          ))}
        </div>
      </fieldset>
      {courses.isPending ? <p>Loading courses…</p> : null}
      {courses.isError ? (
        <p role="alert" className="text-red-600">
          Courses could not be loaded. Close this panel and try again.
        </p>
      ) : null}
      {courses.isSuccess ? (
        <fieldset className="m-0 flex flex-col gap-2 border-0 p-0">
          <legend className="mb-2 font-semibold">
            Courses ({selected.length} of {items.length} selected)
          </legend>
          {items.length === 0 ? <p className="m-0">This university has no courses.</p> : null}
          {items.map((course) => (
            <label key={course.id} className="flex cursor-pointer items-start gap-2">
              <input
                type="checkbox"
                checked={!unticked.has(course.id)}
                onChange={() => toggle(course.id)}
              />
              <span>{course.title}</span>
            </label>
          ))}
        </fieldset>
      ) : null}
      {copy.isError ? (
        <p role="alert" className="m-0 text-red-600">
          {(copy.error as { message?: string }).message || "Copy failed. Try again."}
        </p>
      ) : null}
      <Button
        onClick={() => copy.mutate()}
        disabled={!courses.isSuccess || selected.length > 1000 || copy.isPending}
      >
        {copy.isPending ? "Saving…" : "Save as Asterconsult"}
      </Button>
    </div>
  );
}

export function UniversityCopyDrawer({
  university,
  onClose,
}: {
  university: UniversitySummary | null;
  onClose: () => void;
}) {
  return (
    <Drawer open={university !== null} onClose={onClose} title="Copy to Asterconsult">
      {university ? <CopyForm key={university.id} university={university} /> : null}
    </Drawer>
  );
}