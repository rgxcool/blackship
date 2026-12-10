import { COURSE_SORT_OPTIONS, type CourseSort } from '@/shared/api';
import { SearchableSelect } from '@/shared/ui';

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

      <div className="flex shrink-0 items-center gap-2 text-xs font-medium text-slate-500">
        <span>Sort:</span>
        <SearchableSelect
          label="Sort courses"
          value={sortBy}
          options={COURSE_SORT_OPTIONS}
          placeholder="Relevance"
          searchPlaceholder="Search sort options"
          onChange={(value) => onSortChange(value as CourseSort)}
          clearable={false}
        />
      </div>
    </div>
  );
}
