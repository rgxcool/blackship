import type { ReactNode } from 'react';
import { Button } from '@/shared/ui/Button';

export type DataTableColumn<T> = {
  key: string;
  header: ReactNode;
  cell: (row: T) => ReactNode;
  align?: 'left' | 'right';
  className?: string;
  width?: string;
  /** Hide this column in the phone card layout. */
  hideOnMobile?: boolean;
};

type DataTableProps<T> = {
  columns: DataTableColumn<T>[];
  rows: T[];
  getRowKey: (row: T) => string;
  minWidth?: number;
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
  className?: string;
};

export function DataTable<T>({
  columns,
  rows,
  getRowKey,
  minWidth = 900,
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
  className,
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
      className={`flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-card ${className ?? ''}`}
      aria-label={ariaLabel}
    >
      {/* Phones: one card per row. */}
      <div
        className={`h-0 min-h-0 flex-1 overflow-auto overscroll-contain transition-opacity md:hidden ${isRefreshing ? 'opacity-60' : ''}`}
      >
        <ul className="m-0 list-none divide-y divide-slate-100 p-0">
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

      </div>

      {/* Desktop header and rows are separate so only the rows scroll vertically. */}
      <div className={`hidden min-h-0 flex-1 overflow-x-auto overscroll-contain transition-opacity md:block ${isRefreshing ? 'opacity-60' : ''}`}>
        <div className="flex h-full min-w-full flex-col" style={{ minWidth: minWidth || undefined }}>
          <div className="shrink-0 overflow-y-auto [scrollbar-gutter:stable]">
            <table aria-hidden="true" className="w-full table-fixed border-separate border-spacing-0 text-left text-sm">
              <colgroup>
                {columns.map((column) => <col key={column.key} style={{ width: column.width }} />)}
              </colgroup>
              <thead className="bg-slate-50 text-xs font-medium text-slate-500">
                <tr>
                  {columns.map((column, index) => (
                    <th
                      key={column.key}
                      scope="col"
                      className={`border-b border-slate-200 py-2.5 font-medium ${cellClass(index, column)}`}
                    >
                      {column.header}
                    </th>
                  ))}
                </tr>
              </thead>
            </table>
          </div>
          <div className="h-0 min-h-0 flex-1 overflow-y-auto overscroll-contain [scrollbar-gutter:stable]">
            <table aria-label={ariaLabel} className="w-full table-fixed border-separate border-spacing-0 text-left text-sm">
              <colgroup>
                {columns.map((column) => <col key={column.key} style={{ width: column.width }} />)}
              </colgroup>
              <thead className="sr-only">
                <tr>
                  {columns.map((column) => (
                    <th key={column.key} scope="col">{column.header}</th>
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
        </div>
      </div>

      {onPageChange ? (
        <div className="grid shrink-0 grid-cols-1 items-center gap-2 border-t border-slate-200 bg-white px-4 py-2 sm:grid-cols-[1fr_auto_1fr] sm:gap-4 sm:px-5">
          <p className="m-0 text-xs tabular-nums text-slate-500" aria-live="polite">
            {rangeLabel}
          </p>
          <span className="text-center text-xs font-medium text-slate-700" aria-live="polite">
            Page {page} of {pageCount}
          </span>
          <div className="flex justify-self-center gap-2 sm:justify-self-end">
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