import type { ReactNode } from 'react';
import { Button } from './Button';

export type DataTableColumn<T> = {
  key: string;
  header: ReactNode;
  cell: (row: T) => ReactNode;
  align?: 'left' | 'right';
  className?: string;
};

type DataTableProps<T> = {
  columns: DataTableColumn<T>[];
  rows: T[];
  getRowKey: (row: T) => string;
  minWidth?: number;
  ariaLabel?: string;
  /** Toolbar line above the table, e.g. "20 matching courses". Hidden if omitted. */
  summary?: ReactNode;
  hint?: string;
  /** Pagination footer. Hidden unless onPageChange is provided. */
  page?: number;
  pageCount?: number;
  onPageChange?: (page: number) => void;
  /** Makes whole rows clickable. Keep a real button inside the row for keyboard users. */
  onRowClick?: (row: T) => void;
  /** Highlights the row whose key matches (e.g. the one open in a drawer). */
  activeRowKey?: string | null;
};

export function DataTable<T>({
  columns,
  rows,
  getRowKey,
  minWidth = 900,
  ariaLabel,
  summary,
  hint,
  page = 1,
  pageCount = 1,
  onPageChange,
  onRowClick,
  activeRowKey,
}: DataTableProps<T>) {
  const last = columns.length - 1;
  const cellClass = (index: number, column: DataTableColumn<T>) =>
    [
      index === 0 || index === last ? 'px-5' : 'px-4',
      column.align === 'right' ? 'text-right' : '',
      column.className ?? '',
    ]
      .filter(Boolean)
      .join(' ');

  return (
    <section
      className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm"
      aria-label={ariaLabel}
    >
      {summary ? (
        <div className="flex items-center justify-between border-b border-slate-200 px-4 py-3 sm:px-5">
          <p className="m-0 text-sm text-slate-500">{summary}</p>
          {hint ? (
            <span className="hidden text-xs text-slate-400 sm:inline">{hint}</span>
          ) : null}
        </div>
      ) : null}

      <div className="overflow-x-auto">
        <table className="w-full border-collapse text-left text-sm" style={{ minWidth }}>
          <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
            <tr>
              {columns.map((column, index) => (
                <th key={column.key} className={`py-3 ${cellClass(index, column)}`}>
                  {column.header}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {rows.map((row) => {
              const key = getRowKey(row);
              const active = activeRowKey === key;
              return (
              <tr
                key={key}
                aria-selected={onRowClick ? active : undefined}
                onClick={onRowClick ? () => onRowClick(row) : undefined}
                className={[
                  'transition-colors',
                  onRowClick ? 'cursor-pointer' : '',
                  active ? 'bg-indigo-50/70' : 'hover:bg-slate-50/80',
                ]
                  .filter(Boolean)
                  .join(' ')}
              >
                {columns.map((column, index) => (
                  <td key={column.key} className={`py-3 ${cellClass(index, column)}`}>
                    {column.cell(row)}
                  </td>
                ))}
              </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      {onPageChange ? (
        <div className="flex items-center justify-between gap-4 border-t border-slate-200 px-4 py-3 sm:px-5">
          <p className="m-0 text-xs text-slate-500">
            Page {page} of {pageCount}
          </p>
          <div className="flex gap-2">
            <Button
              variant="secondary"
              size="sm"
              disabled={page <= 1}
              onClick={() => onPageChange(page - 1)}
            >
              Previous
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={page >= pageCount}
              onClick={() => onPageChange(page + 1)}
            >
              Next
            </Button>
          </div>
        </div>
      ) : null}
    </section>
  );
}