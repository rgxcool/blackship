import type { ReactNode } from 'react';
import { Button } from './Button';

type TableCardProps = {
  ariaLabel: string;
  summary: ReactNode;
  hint?: string;
  page: number;
  pageCount: number;
  onPageChange: (page: number) => void;
  children: ReactNode;
};

export function TableCard({
  ariaLabel,
  summary,
  hint,
  page,
  pageCount,
  onPageChange,
  children,
}: TableCardProps) {
  return (
    <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm" aria-label={ariaLabel}>
      <div className="flex items-center justify-between border-b border-slate-200 px-4 py-3 sm:px-5">
        <p className="m-0 text-sm text-slate-500">{summary}</p>
        {hint ? <span className="hidden text-xs text-slate-400 sm:inline">{hint}</span> : null}
      </div>
      {children}
      <div className="flex items-center justify-between gap-4 border-t border-slate-200 px-4 py-3 sm:px-5">
        <p className="m-0 text-xs text-slate-500">Page {page} of {pageCount}</p>
        <div className="flex gap-2">
          <Button variant="secondary" size="sm" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>Previous</Button>
          <Button variant="secondary" size="sm" disabled={page >= pageCount} onClick={() => onPageChange(page + 1)}>Next</Button>
        </div>
      </div>
    </section>
  );
}