import type { ReactNode } from 'react';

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
};

export function DataTable<T>({ columns, rows, getRowKey, minWidth = 900 }: DataTableProps<T>) {
  const last = columns.length - 1;
  const cellClass = (index: number, column: DataTableColumn<T>) =>
    [
      index === 0 || index === last ? 'px-5' : 'px-4',
      column.align === 'right' ? 'text-right' : '',
      column.className ?? '',
    ].filter(Boolean).join(' ');

  return (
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
          {rows.map((row) => (
            <tr key={getRowKey(row)} className="transition-colors hover:bg-slate-50/80">
              {columns.map((column, index) => (
                <td key={column.key} className={`py-4 ${cellClass(index, column)}`}>
                  {column.cell(row)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}