import * as React from 'react';
import { Bookmark, MapPin, ArrowRight } from 'lucide-react';
import { Button } from '@/shared/ui';
import type { Course } from '@/entities/course';

interface CourseRowProps {
  course: Course;
  query: string;
  selected: boolean;
  saved: boolean;
  onToggleSelect: (id: string) => void;
  onToggleSave: (id: string) => void;
  onView: (id: string) => void;
}

export const CourseRow: React.FC<CourseRowProps> = ({
  course,
  query,
  selected,
  saved,
  onToggleSelect,
  onToggleSave,
  onView,
}) => {
  const tf = course.tuitionFee as Record<string, unknown> | undefined;
  const amount = tf?.amount as number | undefined;
  const currency = tf?.currency as string | 'USD';
  const tuitionDisplay = amount ? `${currency} ${amount.toLocaleString()}` : '—';

  return (
    <div className={`rounded-2xl border ${selected ? 'border-indigo-300 bg-indigo-50' : 'border-slate-200/80 bg-white'} p-5 transition-colors`}>
      <div className="flex items-start gap-4">
        <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[#0D0A2C] text-[11px] font-bold text-white">
          {course.code || course.id.slice(0, 3).toUpperCase()}
        </div>

        <div className="min-w-0 flex-1 space-y-2">
          <div className="flex items-start justify-between gap-3">
            <div className="min-w-0">
              <p className="text-sm font-semibold leading-snug text-slate-900 truncate">
                {course.title}
              </p>
              <p className="mt-0.5 text-xs text-slate-500 truncate">
                {course.universityId}
              </p>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
              <button
                type="button"
                onClick={() => onToggleSave(course.id)}
                aria-label={saved ? 'Remove from saved' : 'Save course'}
                className="rounded-lg p-1.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-indigo-600"
              >
                <Bookmark
                  aria-hidden="true"
                  className={`h-4 w-4 ${saved ? 'fill-current text-indigo-600' : ''}`}
                />
              </button>
              <button
                type="button"
                onClick={() => onToggleSelect(course.id)}
                aria-label={selected ? 'Remove from comparison' : 'Add to comparison'}
                className="rounded-lg p-1.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-indigo-600"
              >
                <ArrowRight
                  aria-hidden="true"
                  className={`h-4 w-4 ${selected ? 'text-indigo-600' : ''}`}
                />
              </button>
            </div>
          </div>

          <dl className="grid grid-cols-2 gap-2 text-xs">
            <div className="flex items-center gap-1.5 text-slate-500">
              <MapPin aria-hidden="true" className="h-3 w-3 shrink-0" />
              <dd className="truncate font-medium text-slate-700">
                {course.faculty || '—'}
              </dd>
            </div>
            <div className="flex items-center gap-1.5 text-slate-500">
              <dd className="font-medium text-slate-700">{tuitionDisplay}</dd>
            </div>
            <div className="flex items-center gap-1.5 text-slate-500">
              <dd className="truncate font-medium text-slate-700">
                {course.stream || '—'}
              </dd>
            </div>
            <div className="flex items-center gap-1.5 text-slate-500">
              <dd className="font-medium text-slate-700">
                {course.durationMonths ? `${course.durationMonths} months` : '—'}
              </dd>
            </div>
            <div className="flex items-center gap-1.5 text-slate-500">
              <dd className="truncate font-medium text-slate-700">
                {course.intakes.join(', ') || '—'}
              </dd>
            </div>
            <div className="flex items-center gap-1.5 text-slate-500">
              <dd className="font-medium text-slate-700">
                {course.level || '—'}
              </dd>
            </div>
          </dl>

          <div className="flex flex-wrap gap-1">
            {course.interviewRequired && (
              <span className="rounded-md border border-slate-200 bg-slate-50 px-1.5 py-0.5 text-[11px] font-medium text-slate-600">
                Interview required
              </span>
            )}
            {course.isVerified && (
              <span className="rounded-md border border-emerald-200 bg-emerald-50 px-1.5 py-0.5 text-[11px] font-medium text-emerald-700">
                Verified
              </span>
            )}
            {course.isOnline && (
              <span className="rounded-md border border-indigo-200 bg-indigo-50 px-1.5 py-0.5 text-[11px] font-medium text-indigo-700">
                Online
              </span>
            )}
          </div>
        </div>

        <div className="flex shrink-0 flex-col items-end gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => onView(course.id)}
            className="w-full"
          >
            View details
          </Button>
        </div>
      </div>
    </div>
  );
};