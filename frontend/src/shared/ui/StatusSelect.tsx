import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ChevronDown } from 'lucide-react';
import { isDirectoryQueryKey } from '@/shared/api/directory-edit';

const STATUSES = ['DRAFT', 'PUBLISHED'] as const;

const tones: Record<string, string> = {
  PUBLISHED: 'bg-emerald-50 text-emerald-700 hover:ring-emerald-300',
  DRAFT: 'bg-amber-50 text-amber-700 hover:ring-amber-300',
};

/** A status pill that saves as soon as another status is picked. */
export function StatusSelect({
  status,
  recordName,
  onSave,
}: {
  status: string | undefined;
  recordName: string;
  onSave: (status: string) => Promise<unknown>;
}) {
  const queryClient = useQueryClient();
  const save = useMutation({
    mutationFn: onSave,
    // Stay in the saving state until the lists have the new value.
    onSuccess: () =>
      queryClient.invalidateQueries({ predicate: (query) => isDirectoryQueryKey(query.queryKey) }),
  });
  const current = (status ?? '').toUpperCase();
  const shown = save.isPending ? save.variables : current;

  return (
    // Rows open a drawer on click; using the dropdown must not.
    <span className="inline-flex flex-col items-start gap-1" onClick={(event) => event.stopPropagation()}>
      <span className="relative inline-flex items-center">
        <select
          aria-label={`Status of ${recordName}`}
          aria-busy={save.isPending}
          value={shown}
          disabled={save.isPending}
          onChange={(event) => save.mutate(event.target.value)}
          className={`cursor-pointer appearance-none rounded-full border-0 py-1 pl-3 pr-7 text-xs font-medium ring-1 ring-transparent transition disabled:cursor-wait disabled:opacity-60 ${tones[shown] ?? 'bg-slate-100 text-slate-600 hover:ring-slate-300'}`}
        >
          {STATUSES.includes(shown as (typeof STATUSES)[number]) ? null : (
            <option value={shown} disabled>{shown || 'Unknown'}</option>
          )}
          {STATUSES.map((option) => (
            <option key={option} value={option}>{option}</option>
          ))}
        </select>
        <ChevronDown aria-hidden="true" className="pointer-events-none absolute right-2 h-3 w-3 opacity-60" />
      </span>
      {save.isError ? (
        <span role="alert" className="max-w-40 whitespace-normal text-xs text-red-700">
          {save.error instanceof Error ? save.error.message : 'Status not saved.'}
        </span>
      ) : null}
    </span>
  );
}