import * as React from 'react';
import { Bookmark, Check, ChevronDown, RotateCcw } from 'lucide-react';
import {
  Button,
  Input,
  SearchableSelect,
  Select,
} from '@/shared/ui';
import type {
  CourseFiltersValue,
  CourseFacets,
} from '@/shared/api';

export type CourseFilterState = CourseFiltersValue;

interface CourseFiltersProps {
  value: CourseFiltersValue;
  facets: {
    levels: Array<{ id: string; label: string }>;
    streams: Array<{ id: string; label: string }>;
  };
  onChange: (next: CourseFiltersValue) => void;
  onReset: () => void;
  onSaveSearch?: () => void;
  savedSearch?: boolean;
  durationOptions: Array<{ value: string; label: string }>;
  scholarshipOptions: Array<{ value: string; label: string }>;
  scholarshipModeOptions: Array<{ value: string; label: string }>;
  isLoadingFacets?: boolean;
}

interface FilterSelectProps {
  id: string;
  label: string;
  value: string;
  placeholder: string;
  options: readonly { value: string; label: string }[];
  onChange: (value: string) => void;
}

function FilterSelect({
  id,
  label,
  value,
  placeholder,
  options,
  onChange,
}: FilterSelectProps) {
  return (
    <div className="mt-2.5">
      <label className="sr-only" htmlFor={id}>
        {label}
      </label>
      <div className="relative">
        <Select
          id={id}
          value={value}
          placeholder={placeholder}
          options={options}
          onChange={onChange}
          className="h-9 w-full cursor-pointer appearance-none rounded-lg border border-slate-200 bg-white pl-2.5 pr-8 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
        />
        <ChevronDown
          aria-hidden="true"
          className="pointer-events-none absolute right-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400"
        />
      </div>
    </div>
  );
}

function InputField({
  id,
  label,
  value,
  placeholder,
  onChange,
  type = 'text',
  className = '',
}: {
  id: string;
  label: string;
  value: string;
  placeholder: string;
  onChange: (value: string) => void;
  type?: string;
  className?: string;
}) {
  return (
    <div className="mt-2.5">
      <label className="sr-only" htmlFor={id}>{label}</label>
      <Input
        id={id}
        type={type}
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChange(e.target.value)}
        className={`h-9 w-full rounded-lg border border-slate-200 bg-white pl-2.5 pr-3 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10 ${className}`}
      />
    </div>
  );
}

function CheckboxFilter({
  label,
  checked,
  onChange,
}: {
  label: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
}) {
  return (
    <label className="flex items-center gap-2 cursor-pointer">
      <input
        type="checkbox"
        checked={checked}
        onChange={(e) => onChange(e.target.checked)}
        className="h-3.5 w-3.5 rounded border-slate-300 text-[#4F39F6] focus:ring-[#4F39F6]"
      />
      <span className="text-xs font-medium text-slate-700">{label}</span>
    </label>
  );
}

export const CourseFilters: React.FC<CourseFiltersProps> = ({
  value,
  facets,
  onChange,
  onReset,
  onSaveSearch,
  savedSearch,
  durationOptions,
  scholarshipOptions,
  scholarshipModeOptions,
  isLoadingFacets,
}) => {
  const [isSavingSearch, setIsSavingSearch] = React.useState(false);

  const handleChange = (field: keyof CourseFiltersValue, next: string | boolean | number) => {
    onChange({ ...value, [field]: next });
  };

  const handleMultiSelectChange = (field: keyof CourseFiltersValue, next: string[]) => {
    onChange({ ...value, [field]: next });
  };

  return (
    <aside className="sticky top-24 space-y-6 border-r border-slate-200 pr-4 lg:pr-0">
      <div className="flex items-center justify-between">
        <h2 className="text-sm font-semibold text-slate-900">Filters</h2>
        <Button
          variant="ghost"
          size="sm"
          onClick={onReset}
          className="text-slate-500 hover:text-slate-700"
        >
          <RotateCcw className="h-3.5 w-3.5 mr-1" />
          Reset
        </Button>
      </div>

      <div className="space-y-5">
        {/* Search */}
        <div>
          <label className="sr-only" htmlFor="search">Search courses</label>
          <Input
            id="search"
            type="search"
            value={value.query}
            placeholder="Search courses..."
            onChange={(e) => handleChange('query', e.target.value)}
            className="h-9 w-full rounded-lg border border-slate-200 bg-white pl-2.5 pr-3 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
          />
        </div>

        {/* Country */}
        <div>
          <label className="sr-only" htmlFor="country">Country</label>
          <Input
            id="country"
            type="text"
            value={value.country}
            placeholder="Country (ISO-3, e.g. USA)"
            onChange={(e) => handleChange('country', e.target.value)}
            className="h-9 w-full rounded-lg border border-slate-200 bg-white pl-2.5 pr-3 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
          />
        </div>

        {/* University */}
        <div>
          <label className="sr-only" htmlFor="university">University</label>
          <Input
            id="university"
            type="text"
            value={value.university}
            placeholder="University name"
            onChange={(e) => handleChange('university', e.target.value)}
            className="h-9 w-full rounded-lg border border-slate-200 bg-white pl-2.5 pr-3 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
          />
        </div>

        {/* Level */}
        <FilterSelect
          id="level"
          label="Level"
          value={value.level}
          placeholder="Any level"
          options={[
            { value: '', label: 'Any level' },
            ...facets.levels,
          ]}
          onChange={(v) => handleChange('level', v)}
        />

        {/* Stream */}
        <FilterSelect
          id="stream"
          label="Stream"
          value={value.stream}
          placeholder="Any stream"
          options={[
            { value: '', label: 'Any stream' },
            ...facets.streams,
          ]}
          onChange={(v) => handleChange('stream', v)}
        />

        {/* Faculty */}
        <div>
          <label className="sr-only" htmlFor="faculty">Faculty</label>
          <Input
            id="faculty"
            type="text"
            value={value.faculty}
            placeholder="Faculty name"
            onChange={(e) => handleChange('faculty', e.target.value)}
            className="h-9 w-full rounded-lg border border-slate-200 bg-white pl-2.5 pr-3 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
          />
        </div>

        {/* Specialization */}
        <div>
          <label className="sr-only" htmlFor="specialization">Specialization</label>
          <Input
            id="specialization"
            type="text"
            value={value.specialization}
            placeholder="Specialization"
            onChange={(e) => handleChange('specialization', e.target.value)}
            className="h-9 w-full rounded-lg border border-slate-200 bg-white pl-2.5 pr-3 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
          />
        </div>

        {/* Duration */}
        <FilterSelect
          id="duration"
          label="Duration"
          value={value.duration}
          placeholder="Any duration"
          options={durationOptions}
          onChange={(v) => handleChange('duration', v)}
        />

        {/* Intake */}
        <FilterSelect
          id="intake"
          label="Intake"
          value={value.intake}
          placeholder="Any intake"
          options={[
            { value: '', label: 'Any intake' },
            { value: 'JAN', label: 'January' },
            { value: 'FEB', label: 'February' },
            { value: 'MAR', label: 'March' },
            { value: 'APR', label: 'April' },
            { value: 'MAY', label: 'May' },
            { value: 'JUN', label: 'June' },
            { value: 'JUL', label: 'July' },
            { value: 'AUG', label: 'August' },
            { value: 'SEP', label: 'September' },
            { value: 'OCT', label: 'October' },
            { value: 'NOV', label: 'November' },
            { value: 'DEC', label: 'December' },
          ]}
          onChange={(v) => handleChange('intake', v)}
        />

        {/* Language */}
        <div>
          <label className="sr-only" htmlFor="language">Language</label>
          <Input
            id="language"
            type="text"
            value={value.language}
            placeholder="Language"
            onChange={(e) => handleChange('language', e.target.value)}
            className="h-9 w-full rounded-lg border border-slate-200 bg-white pl-2.5 pr-3 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
          />
        </div>

        {/* Partner */}
        <div>
          <label className="sr-only" htmlFor="partner">Partner</label>
          <Input
            id="partner"
            type="text"
            value={value.partner}
            placeholder="Partner name"
            onChange={(e) => handleChange('partner', e.target.value)}
            className="h-9 w-full rounded-lg border border-slate-200 bg-white pl-2.5 pr-3 text-xs font-medium text-slate-700 outline-none transition-colors hover:border-slate-300 focus:border-[#4F39F6] focus:ring-2 focus:ring-[#4F39F6]/10"
          />
        </div>

        {/* Tuition Range */}
        <div className="space-y-2.5 border-t border-slate-200 pt-4">
          <h3 className="text-xs font-semibold uppercase tracking-[0.1em] text-slate-400">
            Tuition fee
          </h3>
          <div className="grid grid-cols-2 gap-2">
            <InputField
              id="minimum_tuition"
              label="Min tuition"
              value={value.minimumTuition}
              placeholder="Min"
              onChange={(v) => handleChange('minimumTuition', v)}
              type="number"
            />
            <InputField
              id="maximum_tuition"
              label="Max tuition"
              value={value.maximumTuition}
              placeholder="Max"
              onChange={(v) => handleChange('maximumTuition', v)}
              type="number"
            />
          </div>
        </div>

        {/* Scholarship */}
        <div className="space-y-2.5 border-t border-slate-200 pt-4">
          <h3 className="text-xs font-semibold uppercase tracking-[0.1em] text-slate-400">
            Scholarship
          </h3>
          <FilterSelect
            id="scholarship"
            label="Availability"
            value={value.scholarship}
            placeholder="Any"
            options={scholarshipOptions}
            onChange={(v) => handleChange('scholarship', v)}
          />
          <FilterSelect
            id="scholarship_mode"
            label="Type"
            value={value.scholarshipMode}
            placeholder="Any type"
            options={scholarshipModeOptions}
            onChange={(v) => handleChange('scholarshipMode', v)}
          />
          <div className="grid grid-cols-2 gap-2">
            <InputField
              id="minimum_scholarship"
              label="Min amount"
              value={value.minimumScholarship}
              placeholder="Min"
              onChange={(v) => handleChange('minimumScholarship', v)}
              type="number"
            />
            <InputField
              id="maximum_scholarship"
              label="Max amount"
              value={value.maximumScholarship}
              placeholder="Max"
              onChange={(v) => handleChange('maximumScholarship', v)}
              type="number"
            />
          </div>
        </div>

        {/* Boolean flags */}
        <div className="space-y-2 border-t border-slate-200 pt-4">
          <h3 className="text-xs font-semibold uppercase tracking-[0.1em] text-slate-400">
            Options
          </h3>
          <CheckboxFilter
            label="Verified courses only"
            checked={value.verified}
            onChange={(v) => handleChange('verified', v)}
          />
          <CheckboxFilter
            label="Interview required"
            checked={value.interviewNeeded}
            onChange={(v) => handleChange('interviewNeeded', v)}
          />
        </div>
      </div>

      {savedSearch && (
        <div className="pt-4 border-t border-slate-200">
          <div className="flex items-center gap-2 text-xs text-slate-500">
            <Bookmark className="h-3.5 w-3.5 text-indigo-600" />
            <span>Search saved</span>
          </div>
        </div>
      )}

      {onSaveSearch && !savedSearch && !isSavingSearch && (
        <div className="pt-4 border-t border-slate-200">
          <Button
            variant="outline"
            size="sm"
            className="w-full"
            onClick={() => {
              setIsSavingSearch(true);
              onSaveSearch?.();
              setIsSavingSearch(false);
            }}
          >
            Save search
          </Button>
        </div>
      )}
    </aside>
  );
};