import * as React from 'react';
import { X } from 'lucide-react';
import { Button } from '@/shared/ui';
import type { Course } from '@/entities/course';

interface ComparisonRow {
  label: string;
  render: (course: Course) => React.ReactNode;
}

const COMPARISON_ROWS: ComparisonRow[] = [
  { label: 'Study level', render: (course) => course.level || '—' },
  { label: 'University', render: (course) => course.universityId || '—' },
  { label: 'Stream', render: (course) => course.stream || '—' },
  { label: 'Faculty', render: (course) => course.faculty || '—' },
  {
    label: 'Tuition',
    render: (course) => {
      const tf = course.tuitionFee as Record<string, unknown> | undefined;
      if (!tf) return '—';
      const amount = tf.amount as number | undefined;
      const currency = tf.currency as string | 'USD';
      return amount ? `${currency} ${amount.toLocaleString()}` : '—';
    },
  },
  {
    label: 'Intakes',
    render: (course) => (
      <span className="flex flex-wrap gap-1">
        {course.intakes.map((month) => (
          <span
            key={month}
            className="rounded-md border border-slate-200 bg-slate-50 px-1.5 py-0.5 text-[11px] font-medium text-slate-600"
          >
            {month}
          </span>
        ))}
      </span>
    ),
  },
  {
    label: 'Duration',
    render: (course) => {
      if (!course.durationMonths) return '—';
      if (course.durationMonths % 12 === 0) {
        const years = course.durationMonths / 12;
        return `${years} ${years === 1 ? 'year' : 'years'}`;
      }
      return `${course.durationMonths} months`;
    },
  },
];

export interface CourseComparisonProps {
  courses: Course[];
  onClose: () => void;
  onRemove: (id: string) => void;
}

export const CourseComparison: React.FC<CourseComparisonProps> = ({
  courses,
  onClose,
  onRemove,
}) => {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-4">
      <button
        type="button"
        aria-label="Close comparison"
        onClick={onClose}
        className="absolute inset-0 cursor-default bg-slate-950/55 backdrop-blur-[2px]"
      />
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="comparison-title"
        className="relative flex max-h-[85vh] w-full max-w-5xl flex-col overflow-hidden rounded-2xl bg-white shadow-2xl"
      >
        <div className="flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4 sm:px-6">
          <div>
            <h3
              id="comparison-title"
              className="text-lg font-bold tracking-[-0.02em] text-slate-900"
            >
              Compare {courses.length}{' '}
              {courses.length === 1 ? 'program' : 'programs'}
            </h3>
            <p className="mt-0.5 text-xs text-slate-500">
              Tuition, intakes and study details side by side.
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close comparison"
            className="cursor-pointer rounded-lg p-1.5 text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-800"
          >
            <X aria-hidden="true" className="h-4 w-4" />
          </button>
        </div>

        <div className="overflow-auto">
          <table className="w-full min-w-[640px] border-separate border-spacing-0 text-left text-sm">
            <thead>
              <tr>
                <th
                  scope="col"
                  className="sticky top-0 left-0 z-20 w-40 border-b border-slate-100 bg-white px-5 py-4 text-xs font-semibold tracking-wide text-slate-600"
                >
                  Program
                </th>
                {courses.map((course) => (
                  <th
                    key={course.id}
                    scope="col"
                    className="sticky top-0 z-10 border-b border-slate-100 bg-white px-5 py-4 align-top"
                  >
                    <div className="flex items-center gap-2">
                      <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-slate-900 text-[9px] font-bold text-white">
                        {course.code || course.id.slice(0, 3).toUpperCase()}
                      </span>
                      <span className="text-xs font-bold leading-snug text-slate-900">
                        {course.title}
                      </span>
                    </div>
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {COMPARISON_ROWS.map((row) => (
                <tr key={row.label}>
                  <th
                    scope="row"
                    className="sticky left-0 z-10 border-b border-slate-100 bg-white px-5 py-3 text-xs font-medium text-slate-500"
                  >
                    {row.label}
                  </th>
                  {courses.map((course) => (
                    <td
                      key={course.id}
                      className="border-b border-slate-100 px-5 py-3 align-top text-xs text-slate-600"
                    >
                      {row.render(course)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div className="flex items-center justify-between gap-3 border-t border-slate-100 px-5 py-4 sm:px-6">
          <button
            type="button"
            onClick={() => courses.forEach((c) => onRemove(c.id))}
            className="cursor-pointer text-xs font-semibold text-slate-500 transition-colors hover:text-slate-800"
          >
            Clear comparison
          </button>
          <Button
            variant="primary"
            size="sm"
            onClick={onClose}
          >
            Done
          </Button>
        </div>
      </div>
    </div>
  );
};