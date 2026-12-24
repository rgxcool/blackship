import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from 'lucide-react';
import { formatDateTime, updateCourse, type CourseRecord } from '@/shared/api';
import { DataTable, type DataTableColumn } from '@/shared/ui/DataTable';
import { StatusSelect } from '@/shared/ui/StatusSelect';

type CourseTableProps = {
  rows: CourseRecord[];
  onSelectCourse?: (course: CourseRecord) => void;
  onRowClick?: (course: CourseRecord) => void;
  activeCourseId?: string | null;
  page?: number;
  pageCount?: number;
  pageSize?: number;
  total?: number;
  onPageChange?: (page: number) => void;
  isRefreshing?: boolean;
  ariaLabel?: string;
  minWidth?: number;
  className?: string;
};

export function CourseTable({
  rows,
  onSelectCourse,
  onRowClick,
  activeCourseId,
  page,
  pageCount,
  pageSize,
  total,
  onPageChange,
  isRefreshing,
  ariaLabel = 'Course results',
  minWidth = 1040,
  className,
}: CourseTableProps) {
  const countryFor = (course: CourseRecord): string =>
    course.country_name || course.country_iso || '';

  const columns: DataTableColumn<CourseRecord>[] = [
    {
      key: 'course',
      header: 'Course',
      width: '20%',
      cell: (course) => {
        const title = course.title || 'Untitled course';
        return (
          <div className="min-w-0">
            {onSelectCourse ? (
              <button
                type="button"
                onClick={(event) => {
                  event.stopPropagation();
                  onSelectCourse(course);
                }}
                className="block max-w-full cursor-pointer truncate border-0 bg-transparent p-0 text-left font-[inherit] text-sm font-semibold text-slate-900 hover:text-brand"
              >
                {title}
              </button>
            ) : (
              <p className="m-0 truncate text-sm font-semibold text-slate-900">{title}</p>
            )}
            <p className="m-0 truncate text-xs text-slate-500">{course.code || course.id}</p>
          </div>
        );
      },
    },
    {
      key: 'university',
      header: 'University',
      width: '20%',
      cell: (course) => (
        <div className="min-w-0">
          <p className="m-0 truncate font-medium text-slate-700">
            {course.university_name || course.university_id}
          </p>
          {countryFor(course) ? (
            <p className="m-0 truncate text-xs text-slate-500">{countryFor(course)}</p>
          ) : null}
        </div>
      ),
    },
    {
      key: 'partner',
      header: 'Partner',
      width: '14%',
      cell: (course) => course.partner_name ? (
        <span className="text-slate-700">{course.partner_name}</span>
      ) : (
        <span className="text-slate-400">—</span>
      ),
    },
    {
      key: 'updated',
      header: 'Updated',
      width: '15%',
      className: 'whitespace-nowrap tabular-nums text-slate-600',
      cell: (course) => formatDateTime(course.updated_at),
    },
    {
      key: 'type',
      header: 'Type',
      width: '11%',
      className: 'text-slate-600',
      cell: (course) => course.level || course.degree || course.stream || '—',
    },
    {
      key: 'status',
      header: 'Status',
      width: '11%',
      cell: (course) => (
        <StatusSelect
          status={course.status}
          recordName={course.title || 'course'}
          onSave={(status) => updateCourse(course.id, { status }, course.created_by_enterprise_id)}
        />
      ),
    },
    {
      key: 'action',
      header: <span className="sr-only">Open full page</span>,
      align: 'right',
      width: '9%',
      hideOnMobile: true,
      cell: (course) => (
        <Link
          to="/courses/$id"
          params={{ id: course.id }}
          onClick={(event) => event.stopPropagation()}
          aria-label={`Open ${course.title || 'course'} page`}
          title="Open full page"
          className="inline-grid h-8 w-8 place-items-center rounded-lg text-slate-400 no-underline transition hover:bg-brand-tint hover:text-brand"
        >
          <ArrowUpRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      ),
    },
  ];

  return (
    <DataTable
      columns={columns}
      rows={rows}
      getRowKey={(course) => course.id}
      minWidth={minWidth}
      ariaLabel={ariaLabel}
      page={page}
      pageCount={pageCount}
      pageSize={pageSize}
      total={total}
      onPageChange={onPageChange}
      onRowClick={onRowClick}
      activeRowKey={activeCourseId}
      isRefreshing={isRefreshing}
      className={className}
    />
  );
}