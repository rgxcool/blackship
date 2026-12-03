import * as React from 'react';
import { ChevronLeft, ChevronRight } from 'lucide-react';

const controlClass =
  'inline-flex h-8 cursor-pointer items-center justify-center gap-1.5 whitespace-nowrap rounded-lg border border-slate-200 bg-white px-3 text-xs font-medium text-slate-800 transition-colors hover:border-slate-300 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#4F39F6]/40 disabled:pointer-events-none disabled:opacity-50';

export interface PaginationProps {
  /** Total number of matching records. */
  total: number;
  /** Current 1-based page number. */
  page: number;
  /** Number of records requested per page. */
  limit: number;
  /** Whether a previous page is available. Defaults to `page > 1`. */
  hasPrevious?: boolean;
  /** Whether a next page is available. Defaults to `page < totalPages`. */
  hasNext?: boolean;
  /** Called with the requested page number when a control is clicked. */
  onPageChange?: (page: number) => void;
  /** Plural label for the records being paginated, e.g. `courses`. */
  itemLabel?: string;
  className?: string;
}

/**
 * Reusable results summary and pagination controls.
 *
 * Displays the current result range, total results, current page, and total
 * pages. It intentionally keeps the data/query logic outside the component so
 * any feature can use it.
 */
export const Pagination: React.FC<PaginationProps> = ({
  total,
  page,
  limit,
  hasPrevious,
  hasNext,
  onPageChange,
  itemLabel = 'results',
  className = '',
}) => {
  const safeLimit = Math.max(1, limit);
  const totalPages = Math.max(1, Math.ceil(total / safeLimit));
  const safePage = Math.min(Math.max(1, page), totalPages);
  const start = total === 0 ? 0 : (safePage - 1) * safeLimit + 1;
  const end = total === 0 ? 0 : Math.min(safePage * safeLimit, total);
  const canGoPrevious = hasPrevious ?? safePage > 1;
  const canGoNext = hasNext ?? safePage < totalPages;
  const singularLabel = itemLabel.endsWith('s')
    ? itemLabel.slice(0, -1)
    : itemLabel;
  const label = total === 1 ? singularLabel : itemLabel;

  const goToPage = (nextPage: number) => {
    if (!onPageChange) return;
    onPageChange(Math.min(Math.max(1, nextPage), totalPages));
  };

  return (
    <nav
      aria-label={`${itemLabel} pagination`}
      className={[
        'flex flex-col gap-3 border-t border-slate-200/80 pt-4 text-xs text-slate-600 sm:flex-row sm:items-center sm:justify-between',
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      <p aria-live="polite">
        {total === 0 ? (
          <>No {itemLabel}</>
        ) : (
          <>
            Showing{' '}
            <span className="font-semibold text-slate-900">
              {start.toLocaleString()}–{end.toLocaleString()}
            </span>{' '}
            of{' '}
            <span className="font-semibold text-slate-900">
              {total.toLocaleString()}
            </span>{' '}
            {label}
          </>
        )}
      </p>

      <div className="flex items-center gap-2">
        <button
          type="button"
          onClick={() => goToPage(safePage - 1)}
          disabled={!onPageChange || !canGoPrevious}
          className={controlClass}
        >
          <ChevronLeft aria-hidden="true" className="h-3.5 w-3.5" />
          Previous
        </button>
        <span className="min-w-[88px] text-center font-medium text-slate-700">
          Page {safePage} of {totalPages}
        </span>
        <button
          type="button"
          onClick={() => goToPage(safePage + 1)}
          disabled={!onPageChange || !canGoNext}
          className={controlClass}
        >
          Next
          <ChevronRight aria-hidden="true" className="h-3.5 w-3.5" />
        </button>
      </div>
    </nav>
  );
};
