import { useId, useState, type ReactNode } from 'react';
import { ChevronDown, Search, SlidersHorizontal, X } from 'lucide-react';

type DirectoryToolbarProps = {
  ariaLabel: string;
  query: string;
  onQueryChange: (value: string) => void;
  searchLabel: string;
  searchPlaceholder: string;
  /** Secondary filters. On phones they open from a "Filters" button. */
  children?: ReactNode;
  /** How many secondary filters are active; shown on the phone button. */
  activeFilterCount?: number;
  hasActiveFilters: boolean;
  onClearAll: () => void;
  /** Extra controls at the end of the search row, e.g. Refresh. */
  actions?: ReactNode;
};

/** Search and filters on one surface, so the table keeps most of the screen. */
export function Directoryfilter_body_section({
  ariaLabel,
  query,
  onQueryChange,
  searchLabel,
  searchPlaceholder,
  children,
  activeFilterCount = 0,
  hasActiveFilters,
  onClearAll,
  actions,
}: DirectoryToolbarProps) {
  const [open, setOpen] = useState(false);
  const searchId = useId();
  const panelId = useId();

  return (
    <section
      className="shrink-0 rounded-xl border border-slate-200 bg-white p-2.5 shadow-card sm:p-3 lg:flex lg:flex-wrap lg:items-end lg:gap-3"
      aria-label={ariaLabel}
    >
      <div className="flex items-center gap-2 lg:contents">
        <label htmlFor={searchId} className="sr-only">
          {searchLabel}
        </label>
        <div className="flex h-10 min-w-0 flex-1 items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 transition-colors focus-within:border-brand focus-within:bg-white focus-within:ring-2 focus-within:ring-brand/15 lg:min-w-64">
          <Search className="h-4 w-4 shrink-0 text-slate-400" aria-hidden="true" />
          <input
            id={searchId}
            type="search"
            value={query}
            placeholder={searchPlaceholder}
            onChange={(event) => onQueryChange(event.target.value)}
            className="min-w-0 flex-1 border-0 bg-transparent text-sm text-slate-900 outline-none placeholder:text-slate-400 [&::-webkit-search-cancel-button]:hidden"
          />
          {/* Always rendered so the field never shifts when the first character is typed. */}
          <button
            type="button"
            aria-label={`Clear ${searchLabel.toLowerCase()}`}
            onClick={() => onQueryChange('')}
            tabIndex={query ? 0 : -1}
            className={`grid h-6 w-6 shrink-0 cursor-pointer place-items-center rounded-md text-slate-400 transition hover:bg-slate-200 hover:text-slate-700 ${query ? '' : 'invisible'}`}
          >
            <X className="h-3.5 w-3.5" aria-hidden="true" />
          </button>
        </div>

        {children ? (
          <button
            type="button"
            aria-expanded={open}
            aria-controls={panelId}
            onClick={() => setOpen((value) => !value)}
            className="inline-flex h-10 shrink-0 cursor-pointer items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 text-sm font-medium text-slate-700 transition-colors hover:bg-slate-50 lg:hidden"
          >
            <SlidersHorizontal className="h-4 w-4" aria-hidden="true" />
            Filters
            {activeFilterCount > 0 ? (
              <span className="grid h-5 min-w-5 place-items-center rounded-full bg-brand px-1 text-[11px] font-semibold text-white">
                {activeFilterCount}
              </span>
            ) : (
              <ChevronDown className={`h-3.5 w-3.5 transition-transform ${open ? 'rotate-180' : ''}`} aria-hidden="true" />
            )}
          </button>
        ) : null}
        {actions ? <div className="flex items-center gap-2 lg:order-last">{actions}</div> : null}
      </div>

      {children ? (
        <div
          id={panelId}
          className={`${open ? 'flex' : 'hidden'} mt-3 flex-col gap-3 border-t border-slate-100 pt-3 lg:contents`}
        >
          {children}
          {/* On phones the space is reserved so filters do not jump. On large screens
              it is removed until a filter is active, so it cannot wrap into an empty row. */}
          <button
            type="button"
            onClick={onClearAll}
            disabled={!hasActiveFilters}
            className={`inline-flex h-10 cursor-pointer items-center gap-1.5 self-start rounded-lg px-3 text-sm font-medium text-slate-600 transition hover:bg-slate-100 lg:self-end ${hasActiveFilters ? '' : 'invisible lg:hidden'}`}
          >
            <X className="h-3.5 w-3.5" aria-hidden="true" />
            Clear filters
          </button>
        </div>
      ) : null}
    </section>
  );
}

/** Label + control pair used inside Directoryfilter_body_section. */
export function ToolbarField({ label, htmlFor, children, className = '' }: { label: string; htmlFor?: string; children: ReactNode; className?: string }) {
  return (
    <div className={`flex min-w-0 flex-col gap-1.5 lg:w-56 ${className}`}>
      <label htmlFor={htmlFor} className="text-xs font-medium text-slate-500">
        {label}
      </label>
      {children}
    </div>
  );
}