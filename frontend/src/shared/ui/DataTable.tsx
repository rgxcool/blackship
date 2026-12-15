import type { ReactNode } from 'react';
import { Button } from '@/shared/ui/Button';

export type DataTableColumn<T> = {
  key: string;
  header: ReactNode;
  cell: (row: T) => ReactNode;
  align?: 'left' | 'right';
  className?: string;
  /** Hide this column in the phone card layout. */
  hideOnMobile?: boolean;
};

type DataTableProps<T> = {
  columns: DataTableColumn<T>[];
  rows: T[];
  getRowKey: (row: T) => string;
  minWidth?: number;
  fixedLayout?: boolean;
  justifyText?: boolean;
  ariaLabel?: string;
  /** Pagination footer. Hidden unless onPageChange is provided. */
  page?: number;
  pageCount?: number;
  pageSize?: number;
  total?: number;
  onPageChange?: (page: number) => void;
  /** Makes whole rows clickable. Keep a real button inside the row for keyboard users. */
  onRowClick?: (row: T) => void;
  /** Highlights the row whose key matches (e.g. the one open in a drawer). */
  activeRowKey?: string | null;
  /** Dims the rows while a new page is loading. */
  isRefreshing?: boolean;
};

export function DataTable<T>({
  columns,
  rows,
  getRowKey,
  minWidth = 900,
  fixedLayout = false,
  justifyText = false,
  ariaLabel,
  page = 1,
  pageCount = 1,
  pageSize,
  total,
  onPageChange,
  onRowClick,
  activeRowKey,
  isRefreshing = false,
}: DataTableProps<T>) {
  const last = columns.length - 1;
  const cellClass = (index: number, column: DataTableColumn<T>) =>
    [
      index === 0 || index === last ? 'px-5' : 'px-4',
      column.align === 'right' ? 'text-right' : '',
      justifyText ? 'text-justify' : '',
      column.className ?? '',
    ]
      .filter(Boolean)
      .join(' ');

  const [first, ...rest] = columns;
  const rangeLabel =
    total !== undefined && pageSize
      ? `${Math.min((page - 1) * pageSize + 1, total).toLocaleString()}–${Math.min(page * pageSize, total).toLocaleString()} of ${total.toLocaleString()}`
      : `Page ${page} of ${pageCount}`;

  return (
    <section
      className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-card"
      aria-label={ariaLabel}
    >
      <div
        className={`min-h-0 flex-1 overflow-auto overscroll-contain transition-opacity [scrollbar-gutter:stable] ${isRefreshing ? 'opacity-60' : ''}`}
      >
        {/* Phones: one card per row. */}
        <ul className="m-0 list-none divide-y divide-slate-100 p-0 md:hidden">
          {rows.map((row) => {
            const key = getRowKey(row);
            const active = activeRowKey === key;
            return (
              <li
                key={key}
                onClick={onRowClick ? () => onRowClick(row) : undefined}
                className={`flex flex-col gap-2 px-4 py-3 ${onRowClick ? 'cursor-pointer' : ''} ${active ? 'bg-brand-tint' : 'active:bg-slate-50'}`}
              >
                <div className="min-w-0">{first.cell(row)}</div>
                <dl className="m-0 grid grid-cols-[5.5rem_minmax(0,1fr)] items-center gap-x-3 gap-y-1.5 text-sm">
                  {rest
                    .filter((column) => !column.hideOnMobile)
                    .map((column) => (
                      <div key={column.key} className="contents">
                        <dt className="text-xs text-slate-500">{column.header}</dt>
                        <dd className={`m-0 min-w-0 text-slate-700 ${justifyText ? 'text-justify' : ''}`}>
                          {column.cell(row)}
                        </dd>
                      </div>
                    ))}
                </dl>
              </li>
            );
          })}
        </ul>

        {/* Tablet and up: a table with a sticky header. */}
        <table
          className={`hidden w-full border-separate border-spacing-0 text-left text-sm md:table ${fixedLayout ? 'md:table-fixed' : ''}`}
          style={{ minWidth }}
        >
          <thead className="text-xs font-medium text-slate-500">
            <tr>
              {columns.map((column, index) => (
                <th
                  key={column.key}
                  scope="col"
                  className={`sticky top-0 z-10 border-b border-slate-200 bg-slate-50 py-2.5 font-medium ${cellClass(index, column)}`}
                >
                  {column.header}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => {
              const key = getRowKey(row);
              const active = activeRowKey === key;
              return (
              <tr
                key={key}
                aria-selected={onRowClick ? active : undefined}
                onClick={onRowClick ? () => onRowClick(row) : undefined}
                className={[
                  'group transition-colors',
                  onRowClick ? 'cursor-pointer' : '',
                  active ? 'bg-brand-tint' : 'hover:bg-slate-50',
                ]
                  .filter(Boolean)
                  .join(' ')}
              >
                {columns.map((column, index) => (
                  <td
                    key={column.key}
                    className={`border-b border-slate-100 py-2.5 align-middle group-last:border-b-0 ${cellClass(index, column)}`}
                  >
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
        <div className="flex shrink-0 items-center justify-between gap-4 border-t border-slate-200 bg-white px-4 py-2 sm:px-5">
          <p className="m-0 text-xs tabular-nums text-slate-500" aria-live="polite">
            {rangeLabel}
          </p>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
              Previous
            </Button>
            <Button variant="outline" size="sm" disabled={page >= pageCount} onClick={() => onPageChange(page + 1)}>
              Next
            </Button>
          </div>
        </div>
      ) : null}
    </section>
  );
}

/** Placeholder rows with the same footprint as the table, so nothing jumps when data arrives. */
export function TableSkeleton({ rows = 8 }: { rows?: number }) {
  return (
    <div
      className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-card"
      role="status"
      aria-label="Loading"
    >
      <div className="h-10 shrink-0 border-b border-slate-200 bg-slate-50" />
      <div className="divide-y divide-slate-100">
        {Array.from({ length: rows }, (_, index) => (
          <div key={index} className="flex items-center gap-4 px-5 py-3.5">
            <div className="skeleton h-9 w-9 shrink-0 rounded-lg" />
            <div className="flex flex-1 flex-col gap-2">
              <div className="skeleton h-3.5 w-1/3" />
              <div className="skeleton h-3 w-1/5" />
            </div>
            <div className="skeleton hidden h-3.5 w-24 md:block" />
            <div className="skeleton h-5 w-16 rounded-full" />
          </div>
        ))}
      </div>
      <span className="sr-only">Loading…</span>
    </div>
  );
}