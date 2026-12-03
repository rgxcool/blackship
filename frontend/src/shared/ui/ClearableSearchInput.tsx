import { X } from 'lucide-react';

interface ClearableSearchInputProps {
  id: string;
  value: string;
  placeholder: string;
  clearLabel: string;
  onChange: (value: string) => void;
  onClear: () => void;
  list?: string;
}

export function ClearableSearchInput({
  id,
  value,
  placeholder,
  clearLabel,
  onChange,
  onClear,
  list,
}: ClearableSearchInputProps) {
  return (
    <span className="mt-1.5 flex min-h-11 items-center gap-2 rounded-lg border border-slate-200 bg-white px-3 focus-within:border-indigo-300 focus-within:ring-2 focus-within:ring-indigo-100">
      <input
        className="min-w-0 flex-1 border-0 bg-transparent text-sm text-slate-800 outline-none placeholder:text-slate-400 [&::-webkit-search-cancel-button]:hidden"
        id={id}
        list={list}
        type="search"
        value={value}
        placeholder={placeholder}
        onChange={(event) => onChange(event.target.value)}
      />
      <button
        className="grid h-7 w-7 flex-none place-items-center rounded-md text-slate-400 transition hover:bg-slate-100 hover:text-slate-700 disabled:cursor-default disabled:opacity-30"
        type="button"
        aria-label={clearLabel}
        disabled={!value}
        onClick={onClear}
      >
        <X className="h-4 w-4" aria-hidden="true" />
      </button>
    </span>
  );
}