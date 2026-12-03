import { ChevronDown } from 'lucide-react';
import { COURSE_SORT_OPTIONS, type CourseSort } from '@/shared/api';
import { Select } from '@/shared/ui';

export type CourseSortOption = CourseSort;

interface ResultsHeaderProps {
  totalCount: number;
  query: string;
  contextLabel?: string;
  sortBy: CourseSort;
  onSortChange: (value: CourseSort) => void;
  isLoading?: boolean;
}

export function ResultsHeader({
  totalCount,
  query,
  contextLabel = 'in Courses',
  sortBy,
  onSortChange,
  isLoading = false,
}: ResultsHeaderProps) {
  return (
    <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
      <div aria-live="polite">
        <h2 className="text-[15px] font-bold tracking-[-0.01em] text-slate-900">
          {isLoading
            ? 'Loading courses…'
            : `${totalCount.toLocaleString()} ${totalCount === 1 ? 'course' : 'courses'}`}
        </h2>
        {!isLoading ? (
          <p className="mt-0.5 text-xs text-slate-500">
            {query ? (
              <>
                matching{' '}
                <span className="font-semibold text-[#4F39F6]">
                  “{query}”
                </span>{' '}
                {contextLabel}
              </>
            ) : (
              <>showing all programs {contextLabel}</>
            )}
          </p>
        ) : null}
      </div>

      <label className="flex shrink-0 items-center gap-2 text-xs font-medium text-slate-500">
        <span>Sort:</span>
        <span className="relative">
          <Select
            aria-label="Sort courses"
            value={sortBy}
            options={COURSE_SORT_OPTIONS}
            onChange={(value) => onSortChange(value as CourseSort)}
            className="h-9 min-w-[158px] cursor-pointer appearance-none rounded-lg border border-slate-200 bg-white pl-3 pr-8 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
          />
          <ChevronDown
            aria-hidden="true"
            className="pointer-events-none absolute right-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400"
          />
        </span>
      </label>
    </div>
  );
}
