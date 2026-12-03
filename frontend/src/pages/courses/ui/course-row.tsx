import * as React from 'react';
import { ArrowRight, Bookmark, MapPin } from 'lucide-react';
import type { CourseDirectoryCourse } from '@/shared/api';
import { Badge, Button } from '@/shared/ui';

export type CourseItem = CourseDirectoryCourse;

/** Legacy mock-driven row fields retained by this unused page component. */
interface LegacyCourseRowData extends CourseDirectoryCourse {
  accentColor: 'indigo' | 'emerald' | 'rose';
  monogram: string;
  studyLevelLabel: string;
  partnerColor: string;
  partner: string;
  university: string;
  location: string;
  tuition: { amount: number; currency: string; period: string; formatted: string };
}

interface CourseRowProps {
  course: LegacyCourseRowData;
  query?: string;
  selected: boolean;
  saved?: boolean;
  onToggleSelect: (id: string) => void;
  onToggleSave?: (id: string) => void;
  onView?: (id: string) => void;
}

function highlightMatch(text: string, query?: string): React.ReactNode {
  const trimmed = query?.trim();
  if (!trimmed) return text;

  const escaped = trimmed.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const parts = text.split(new RegExp(`(${escaped})`, 'gi'));

  return parts.map((part, index) =>
    part.toLowerCase() === trimmed.toLowerCase() ? (
      <mark
        key={index}
        className="rounded bg-amber-200/80 px-0.5 font-semibold text-slate-900"
      >
        {part}
      </mark>
    ) : (
      <React.Fragment key={index}>{part}</React.Fragment>
    ),
  );
}

const accentBorder: Record<LegacyCourseRowData['accentColor'], string> = {
  indigo: 'border-l-[#4F39F6]',
  emerald: 'border-l-emerald-500',
  rose: 'border-l-rose-500',
};

const accentWash: Record<LegacyCourseRowData['accentColor'], string> = {
  indigo: 'bg-indigo-50/30 ring-[#4F39F6]/10',
  emerald: 'bg-emerald-50/25 ring-emerald-500/10',
  rose: 'bg-rose-50/25 ring-rose-500/10',
};

export const CourseRow: React.FC<CourseRowProps> = ({
  course,
  query,
  selected,
  saved = false,
  onToggleSelect,
  onToggleSave,
  onView,
}) => {
  return (
    <article
      className={[
        'group flex flex-col gap-4 rounded-2xl border border-l-4 p-4 transition-all sm:p-5 lg:flex-row lg:items-center',
        selected
          ? `${accentBorder[course.accentColor]} border-y-slate-200 border-r-slate-200 ring-1 ring-inset ${accentWash[course.accentColor]}`
          : 'border-slate-200/90 border-l-transparent bg-white hover:border-slate-300 hover:border-l-slate-300 hover:shadow-[0_8px_24px_rgb(15_23_42_/_0.05)]',
      ].join(' ')}
    >
      <div className="flex min-w-0 flex-1 items-start gap-3.5 sm:items-center">
        <input
          type="checkbox"
          checked={selected}
          onChange={() => onToggleSelect(course.id)}
          aria-label={`Select ${course.title} for comparison`}
          className="mt-1 h-4 w-4 shrink-0 cursor-pointer rounded border-slate-300 accent-[#4F39F6] sm:mt-0"
        />

        <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[#0D0A2C] text-[11px] font-bold tracking-tight text-white shadow-sm">
          {course.monogram}
        </div>

        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="primary">{course.studyLevelLabel}</Badge>
            <Badge variant="neutral" dotColor={course.partnerColor}>
              {course.partner}
            </Badge>
          </div>

          <h3 className="mt-1.5 text-[16px] font-bold leading-snug tracking-[-0.01em] text-slate-900 sm:text-[17px]">
            {highlightMatch(course.title, query)}
          </h3>

          <div className="mt-1 flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-slate-500 sm:text-[13px]">
            <span className="font-medium text-slate-700">
              {highlightMatch(course.university, query)}
            </span>
            <span aria-hidden="true" className="text-slate-300">
              ·
            </span>
            <span className="inline-flex items-center gap-1">
              <MapPin aria-hidden="true" className="h-3.5 w-3.5 text-slate-400" />
              {course.location}
            </span>
          </div>
        </div>
      </div>

      <div className="flex shrink-0 flex-wrap items-center justify-between gap-4 border-t border-slate-100 pt-4 lg:justify-end lg:border-t-0 lg:pt-0">
        <div className="min-w-[92px] lg:text-right">
          <div className="text-[10px] font-semibold uppercase tracking-[0.1em] text-slate-400">
            Tuition
          </div>
          <div className="mt-0.5 text-sm font-bold text-slate-900 sm:text-[15px]">
            {course.tuition.formatted}
          </div>
          <div className="text-[11px] text-slate-500">{course.tuition.period}</div>
        </div>

        <div className="min-w-[92px]">
          <div className="text-[10px] font-semibold uppercase tracking-[0.1em] text-slate-400">
            Intakes
          </div>
          <div className="mt-1 flex flex-wrap gap-1">
            {course.intakes.map((month) => (
              <span
                key={month}
                className="rounded-md border border-slate-200 bg-slate-50 px-1.5 py-0.5 text-[11px] font-medium text-slate-600"
              >
                {month}
              </span>
            ))}
          </div>
        </div>

        <div className="flex items-center gap-1.5">
          <Button
            variant="outline"
            size="sm"
            aria-label={`${saved ? 'Remove' : 'Add'} ${course.title} ${saved ? 'from' : 'to'} bookmarks`}
            aria-pressed={saved}
            onClick={() => onToggleSave?.(course.id)}
            className="h-9 w-9 p-0"
          >
            <Bookmark
              aria-hidden="true"
              className={`h-3.5 w-3.5 ${saved ? 'fill-[#4F39F6] text-[#4F39F6]' : ''}`}
            />
          </Button>
          <Button
            variant="outline"
            size="sm"
            rightIcon={<ArrowRight className="h-3.5 w-3.5" />}
            onClick={() => onView?.(course.id)}
            aria-label={`View ${course.title}`}
            className="h-9"
          >
            View
          </Button>
        </div>
      </div>
    </article>
  );
};
