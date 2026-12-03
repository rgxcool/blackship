import type { CourseFiltersValue } from '@/entities/course';

export interface CourseFiltersProps {
  value: CourseFiltersValue;
  facets: {
    levels: Array<{ id: string; label: string }>;
    streams: Array<{ id: string; label: string }>;
  };
  onChange: (next: CourseFiltersValue) => void;
  onReset: () => void;
  onSaveSearch?: () => void;
  savedSearch?: boolean;
  isLoadingFacets?: boolean;
  /** Kept for compatibility with the existing Courses page props. */
  durationOptions?: ReadonlyArray<{ value: string; label: string }>;
  scholarshipOptions?: ReadonlyArray<{ value: string; label: string }>;
  scholarshipModeOptions?: ReadonlyArray<{ value: string; label: string }>;
}