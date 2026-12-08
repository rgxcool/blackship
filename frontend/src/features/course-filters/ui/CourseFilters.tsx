import * as React from 'react';
import { Bookmark, RotateCcw, ChevronRight } from 'lucide-react';
import { Button, Input, SearchableSelect } from '@/shared/ui';
import type { CourseFiltersValue, CourseSort } from '@/entities/course';
import type { CourseFiltersProps } from '../model/types';
import { searchCountriesPage, getCountryByIso3 } from '@/shared/api';
import { useQuery, useInfiniteQuery, useQueryClient } from '@tanstack/react-query';

import {
  DURATION_OPTIONS,
  SCHOLARSHIP_OPTIONS,
  SCHOLARSHIP_MODE_OPTIONS,
  INTAKE_OPTIONS,
} from '@/entities/course';

interface SearchableFilterSelectProps {
  label: string;
  value: string;
  placeholder: string;
  options: readonly (string | { value: string; label: string; keywords?: readonly string[] })[];
  onChange: (value: string) => void;
  onSearchChange?: (search: string) => void;
  isLoading?: boolean;
  isFetchingNextPage?: boolean;
  hasNextPage?: boolean;
  onLoadMore?: () => void;
  emptyMessage?: string;
  disabled?: boolean;
}

function SearchableFilterSelect({
  label,
  value,
  placeholder,
  options,
  onChange,
  onSearchChange,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  onLoadMore,
  emptyMessage,
  disabled,
}: SearchableFilterSelectProps) {
  return (
    <div className="mt-2.5">
      <SearchableSelect
        label={label}
        options={options}
        value={value}
        placeholder={placeholder}
        searchPlaceholder={`Search ${label.toLowerCase()}...`}
        onChange={onChange}
        onSearchChange={onSearchChange}
        isLoading={isLoading}
        isFetchingNextPage={isFetchingNextPage}
        hasNextPage={hasNextPage}
        onLoadMore={onLoadMore}
        emptyMessage={emptyMessage}
        disabled={disabled}
      />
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

interface CollapsibleSectionProps {
  title: string;
  children: React.ReactNode;
  defaultOpen?: boolean;
}

function CollapsibleSection({
  title,
  children,
  defaultOpen = true,
}: CollapsibleSectionProps) {
  const [isOpen, setIsOpen] = React.useState(defaultOpen);
  return (
    <details className="group">
      <summary
        className="flex items-center justify-between cursor-pointer list-none text-xs font-semibold uppercase tracking-[0.1em] text-slate-400"
        onClick={(e) => {
          e.preventDefault();
          setIsOpen(!isOpen);
        }}
      >
        {title}
        <ChevronRight
          className={`h-3.5 w-3.5 text-slate-400 transition-transform ${isOpen ? 'rotate-90' : ''}`}
          aria-hidden="true"
        />
      </summary>
      <div className={`mt-2 overflow-hidden transition-all duration-200 ${isOpen ? 'opacity-100' : 'opacity-0 max-h-0'}`}>
        {children}
      </div>
    </details>
  );
}

const SORT_OPTIONS: readonly { value: CourseSort; label: string }[] = [
  { value: 'relevance', label: 'Relevance' },
  { value: 'tuition-low', label: 'Tuition: low to high' },
  { value: 'tuition-high', label: 'Tuition: high to low' },
];

export const CourseFilters: React.FC<CourseFiltersProps> = ({
  value,
  facets,
  onChange,
  onReset,
  onSaveSearch,
  savedSearch,
  isLoadingFacets,
}) => {
  const [isSavingSearch, setIsSavingSearch] = React.useState(false);
  const queryClient = useQueryClient();
  const [countrySearch, setCountrySearch] = React.useState("");

  // Country search with infinite query
  const {
    data: countriesData,
    isLoading: isCountriesLoading,
    isError: isCountriesError,
    isFetchingNextPage: isFetchingCountries,
    hasNextPage: hasMoreCountries,
    fetchNextPage: fetchMoreCountries,
  } = useInfiniteQuery({
    queryKey: ["countries", "search", countrySearch],
    queryFn: ({ pageParam, signal }) => searchCountriesPage(countrySearch, pageParam, 10, signal),
    initialPageParam: 1,
    getNextPageParam: (lastPage) => (lastPage.hasNext ? lastPage.page + 1 : undefined),
    staleTime: 5 * 60 * 1000,
    enabled: Boolean(countrySearch) || Boolean(value.country),
  });

  const countries = React.useMemo(() => {
    const items = countriesData?.pages.flatMap((p) => p.items) ?? [];
    const seen = new Set<string>();
    return items.filter((country) => {
      if (seen.has(country.iso3)) return false;
      seen.add(country.iso3);
      return true;
    });
  }, [countriesData]);

  // Selected country query (for when a country is selected but not in search results)
  const { data: selectedCountry } = useQuery({
    queryKey: ["countries", "by-iso3", value.country],
    queryFn: ({ signal }) => getCountryByIso3(value.country, signal),
    enabled: Boolean(value.country) && !countries.some((c) => c.iso3 === value.country),
    staleTime: 5 * 60 * 1000,
  });

  const countryOptions = React.useMemo(() => {
    const list =
      !countrySearch.trim() &&
      selectedCountry &&
      !countries.some((c) => c.iso3 === selectedCountry.iso3)
        ? [selectedCountry, ...countries]
        : countries;
    return list.map(({ name, iso3 }) => ({
      label: `${name} (${iso3})`,
      value: iso3,
      keywords: [name, iso3],
    }));
  }, [countries, countrySearch, selectedCountry]);

  const handleCountryChange = (countryIso3: string) => {
    const matched = countries.find((c) => c.iso3 === countryIso3);
    if (matched) {
      queryClient.setQueryData(["countries", "by-iso3", countryIso3], matched);
    }
    handleChange('country', countryIso3);
    setCountrySearch("");
  };

  const handleChange = (field: keyof CourseFiltersValue, next: string | boolean | number) => {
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
        {/* Search & Sort */}
        <CollapsibleSection title="Search & Sort" defaultOpen={true}>
          <div className="space-y-2.5">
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

            <SearchableFilterSelect
              label="Sort by"
              value={value.sort}
              placeholder="Relevance"
              options={SORT_OPTIONS}
              onChange={(v) => handleChange('sort', v as CourseSort)}
            />
          </div>
        </CollapsibleSection>

        {/* Location */}
        <CollapsibleSection title="Location" defaultOpen={true}>
          <SearchableFilterSelect
            label="Country"
            value={value.country}
            placeholder="Any country"
            options={countryOptions}
            onChange={handleCountryChange}
            onSearchChange={setCountrySearch}
            isLoading={isCountriesLoading}
            isFetchingNextPage={isFetchingCountries}
            hasNextPage={hasMoreCountries}
            onLoadMore={fetchMoreCountries}
            emptyMessage={isCountriesError ? "Failed to load countries." : undefined}
          />
          <InputField
            id="university"
            label="University"
            value={value.university}
            placeholder="University name"
            onChange={(v) => handleChange('university', v)}
          />
        </CollapsibleSection>

        {/* Study Details */}
        <CollapsibleSection title="Study Details" defaultOpen={true}>
           <SearchableFilterSelect
             label="Level"
             value={value.level}
             placeholder="Any level"
             options={[
               { value: '', label: 'Any level' },
               ...facets.levels.map((level) => ({
                 value: level.id,
                 label: level.label,
               })),
             ]}
             onChange={(v) => handleChange('level', v)}
             disabled={isLoadingFacets}
           />
           <SearchableFilterSelect
             label="Stream"
             value={value.stream}
             placeholder="Any stream"
             options={[
               { value: '', label: 'Any stream' },
               ...facets.streams.map((stream) => ({
                 value: stream.id,
                 label: stream.label,
               })),
             ]}
             onChange={(v) => handleChange('stream', v)}
             disabled={isLoadingFacets}
           />
          <InputField
            id="faculty"
            label="Faculty"
            value={value.faculty}
            placeholder="Faculty name"
            onChange={(v) => handleChange('faculty', v)}
          />
          <InputField
            id="specialization"
            label="Specialization"
            value={value.specialization}
            placeholder="Specialization"
            onChange={(v) => handleChange('specialization', v)}
          />
           <SearchableFilterSelect
             label="Duration band"
             value={value.duration}
             placeholder="Any duration"
             options={DURATION_OPTIONS}
             onChange={(v) => handleChange('duration', v)}
           />
           <SearchableFilterSelect
             label="Intake month"
             value={value.intake}
             placeholder="Any intake"
             options={INTAKE_OPTIONS}
             onChange={(v) => handleChange('intake', v)}
           />
          <InputField
            id="language"
            label="Language"
            value={value.language}
            placeholder="Teaching language"
            onChange={(v) => handleChange('language', v)}
          />
          <InputField
            id="partner"
            label="Partner"
            value={value.partner}
            placeholder="Partner name"
            onChange={(v) => handleChange('partner', v)}
          />
        </CollapsibleSection>

        {/* Tuition Range */}
        <CollapsibleSection title="Tuition Fee" defaultOpen={true}>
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
        </CollapsibleSection>

         {/* Scholarship */}
         <CollapsibleSection title="Scholarship" defaultOpen={true}>
           <SearchableFilterSelect
             label="Availability"
             value={value.scholarship}
             placeholder="Any"
             options={SCHOLARSHIP_OPTIONS}
             onChange={(v) => handleChange('scholarship', v)}
           />
           <SearchableFilterSelect
             label="Type"
             value={value.scholarshipMode}
             placeholder="Any type"
             options={SCHOLARSHIP_MODE_OPTIONS}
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
        </CollapsibleSection>

        {/* Options */}
        <CollapsibleSection title="Options" defaultOpen={true}>
          <div className="space-y-2">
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
        </CollapsibleSection>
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