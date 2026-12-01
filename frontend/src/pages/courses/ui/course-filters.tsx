import { useMemo, useState } from "react";
import { useInfiniteQuery, useQuery, useQueryClient } from "@tanstack/react-query";
import { SearchableSelect } from "@/shared/ui";
import { getCountryByIso3, searchCountriesPage, fetchCourseFilterOptions } from "@/shared/api";
import type { CourseFilterValues } from "../model/course";
import { advancedCourseFilterOptions } from "../model/course-directory.mock";

interface CourseFiltersProps {
  filters: CourseFilterValues;
  onFiltersChange: (filters: CourseFilterValues) => void;
}

export function CourseFilters({ filters, onFiltersChange }: CourseFiltersProps) {
  const queryClient = useQueryClient();
  const [isAdvancedOpen, setIsAdvancedOpen] = useState(false);
  const [countrySearch, setCountrySearch] = useState("");
  const {
    data,
    isLoading,
    isError,
    isFetchingNextPage,
    hasNextPage,
    fetchNextPage,
  } = useInfiniteQuery({
    queryKey: ["countries", "search", countrySearch],
    queryFn: ({ pageParam, signal }) => searchCountriesPage(countrySearch, pageParam, 10, signal),
    initialPageParam: 1,
    getNextPageParam: (lastPage) => (lastPage.hasNext ? lastPage.page + 1 : undefined),
    staleTime: 5 * 60 * 1000,
  });
  const countries = useMemo(() => {
    const items = data?.pages.flatMap((p) => p.items) ?? [];
    const seen = new Set<string>();
    return items.filter((country) => {
      if (seen.has(country.iso3)) return false;
      seen.add(country.iso3);
      return true;
    });
  }, [data]);
  const { data: selectedCountry } = useQuery({
    queryKey: ["countries", "by-iso3", filters.country],
    queryFn: ({ signal }) => getCountryByIso3(filters.country, signal),
    enabled: Boolean(filters.country) && !countries.some((c) => c.iso3 === filters.country),
    staleTime: 5 * 60 * 1000,
  });
  // Levels are common to every university, so they load unconditionally.
  const { data: commonOptions, isLoading: isLoadingLevels } = useQuery({
    queryKey: ["course-filter-options", "common"],
    queryFn: ({ signal }) => fetchCourseFilterOptions("", signal),
    staleTime: 5 * 60 * 1000,
  });
  // Streams depend on the chosen university, so they load only once one is picked.
  const { data: universityOptions, isLoading: isLoadingStreams } = useQuery({
    queryKey: ["course-filter-options", filters.university],
    queryFn: ({ signal }) => fetchCourseFilterOptions(filters.university, signal),
    enabled: Boolean(filters.university),
    staleTime: 5 * 60 * 1000,
  });
  const universityList = commonOptions?.universities ?? [];
  const levelOptions = commonOptions?.levels ?? [];
  const intakeOptions = commonOptions?.intakes ?? [];
  const languageOptions = commonOptions?.languages ?? [];
  const streamOptions = universityOptions?.streams ?? [];
  const facultyOptions = universityOptions?.faculties ?? [];
  const specializationOptions = universityOptions?.specializations ?? [];
  const partnerOptions = universityOptions?.partners ?? [];
  const isUniversitySelected = Boolean(filters.university);
  const countryOptions = useMemo(() => {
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
  const updateFilters = (updates: Partial<CourseFilterValues>) =>
    onFiltersChange({ ...filters, ...updates });

  return (
    <div className="mt-4 max-[900px]:flex-col max-[900px]:items-start" aria-label="Course filters">
      <div className="flex items-center justify-between gap-4 max-[900px]:flex-col max-[900px]:items-start">
        <div className="flex flex-wrap items-center gap-[9px] max-[700px]:grid max-[700px]:w-full max-[700px]:grid-cols-2">
          <SearchableSelect
            label="Country"
            onChange={(countryIso3) => {
              const matched = countries.find((c) => c.iso3 === countryIso3);
              if (matched) {
                queryClient.setQueryData(["countries", "by-iso3", countryIso3], matched);
              }
              updateFilters({ country: countryIso3 });
            }}
            options={countryOptions}
            placeholder="Any country"
            searchPlaceholder="Search country or ISO-3 code..."
            value={filters.country}
            onSearchChange={setCountrySearch}
            isLoading={isLoading}
            isFetchingNextPage={isFetchingNextPage}
            hasNextPage={!!hasNextPage}
            onLoadMore={() => fetchNextPage()}
            emptyMessage={isError ? "Failed to load countries." : undefined}
          />
          <SearchableSelect
            label="University"
            onChange={(university) => updateFilters({ university, stream: "" })}
            options={universityList}
            placeholder="Any university"
            searchPlaceholder="Search university..."
            value={filters.university}
          />
          <label>
            <span className="sr-only">Study level</span>
            <SearchableSelect
              label="Study level"
              options={levelOptions}
              value={filters.level}
              placeholder="Any level"
              onChange={(level) => updateFilters({ level })}
              searchPlaceholder="Search level..."
              isLoading={isLoadingLevels}
              emptyMessage="No levels available."
            />
          </label>
          <label className="filter-field">
            <span className="sr-only">Intake</span>
            <SearchableSelect
              label="Intake"
              options={intakeOptions}
              value={filters.intake}
              placeholder="Any intake"
              onChange={(intake) => updateFilters({ intake })}
              searchPlaceholder="Search intake..."
            />
          </label>
        </div>
        <div className="flex flex-none items-center gap-2">
          <button
            className="inline-flex min-h-[38px] cursor-pointer items-center gap-[7px] rounded-[7px] border border-line bg-[#f1f3f6] px-[10px] font-[inherit] text-xs font-semibold whitespace-nowrap text-[#526178] transition-colors"
            type="button"
            aria-expanded={isAdvancedOpen}
            aria-controls="advanced-course-filters"
            onClick={() => setIsAdvancedOpen((open) => !open)}
          >
            <span aria-hidden="true">☷</span>
            Advanced filters
          </button>
          <button
            className="inline-flex min-h-[38px] cursor-pointer items-center gap-[7px] rounded-[7px] border border-line bg-white px-[10px] font-[inherit] text-xs font-semibold whitespace-nowrap text-[#4b5362] transition-colors"
            type="button"
          >
            <svg
              aria-hidden="true"
              viewBox="0 0 20 20"
              className="h-4 w-4 fill-none stroke-current stroke-[1.6] [stroke-linecap:round] [stroke-linejoin:round]"
            >
              <path d="M5.5 3.5h9v13l-4.5-3-4.5 3v-13Z" />
            </svg>
            Save search
          </button>
        </div>
      </div>
      {isAdvancedOpen && (
        <section
          className="mt-[14px] rounded-[9px] border border-line bg-[#f9faff] p-[18px] max-[560px]:p-[14px]"
          id="advanced-course-filters"
          aria-label="Advanced course filters"
        >
          <div className="grid grid-cols-4 gap-4 max-[900px]:grid-cols-2 max-[560px]:grid-cols-1">
            <label className="m-0 flex min-w-0 flex-col gap-[7px] border-0 p-0 text-xs font-semibold text-[#536177]">
              <span>Stream</span>
              <SearchableSelect
                label="Stream"
                options={streamOptions}
                value={filters.stream}
                placeholder={
                  isUniversitySelected ? "Any stream" : "Select a university first"
                }
                onChange={(value) => updateFilters({ stream: value })}
                searchPlaceholder="Search stream..."
                isLoading={isUniversitySelected && isLoadingStreams}
                disabled={!isUniversitySelected}
                emptyMessage={
                  isUniversitySelected
                    ? "No streams available for this university."
                    : undefined
                }
              />
            </label>
            <label className="m-0 flex min-w-0 flex-col gap-[7px] border-0 p-0 text-xs font-semibold text-[#536177]">
              <span>Faculty</span>
              <SearchableSelect
                label="Faculty"
                options={facultyOptions}
                value={filters.faculty}
                placeholder="Any faculty"
                onChange={(value) => updateFilters({ faculty: value })}
                searchPlaceholder="Search faculty..."
              />
            </label>
            <label className="m-0 flex min-w-0 flex-col gap-[7px] border-0 p-0 text-xs font-semibold text-[#536177]">
              <span>Specialization</span>
              <SearchableSelect
                label="Specialization"
                options={specializationOptions}
                value={filters.specialization}
                placeholder="Any specialization"
                onChange={(value) => updateFilters({ specialization: value })}
                searchPlaceholder="Search specialization..."
              />
            </label>
            <label className="m-0 flex min-w-0 flex-col gap-[7px] border-0 p-0 text-xs font-semibold text-[#536177]">
              <span>Partner</span>
              <SearchableSelect
                label="Partner"
                options={partnerOptions}
                value={filters.partner}
                placeholder="Any partner"
                onChange={(value) => updateFilters({ partner: value })}
                searchPlaceholder="Search partner..."
              />
            </label>
            <label className="m-0 flex min-w-0 flex-col gap-[7px] border-0 p-0 text-xs font-semibold text-[#536177]">
              <span>Course duration</span>
              <SearchableSelect
                label="Course duration"
                options={advancedCourseFilterOptions.durations}
                value={filters.duration}
                placeholder="Any duration"
                onChange={(value) => updateFilters({ duration: value })}
                searchPlaceholder="Search duration..."
              />
            </label>
            <fieldset className="m-0 flex min-w-0 flex-col gap-[7px] border-0 p-0 text-xs font-semibold text-[#536177]">
              <legend className="mb-[7px] p-0">Tuition fee</legend>
              <div className="flex gap-2">
                <label>
                  <span className="sr-only">Minimum fee</span>
                  <input
                    className="min-h-[38px] w-full min-w-0 rounded-[7px] border border-[#e0e6ef] bg-white px-[10px] font-[inherit] text-xs text-[#536177]"
                    type="number"
                    min="0"
                    inputMode="numeric"
                    placeholder="Minimum fee"
                    value={filters.minimumTuition}
                    onChange={(event) => updateFilters({ minimumTuition: event.target.value })}
                  />
                </label>
                <label>
                  <span className="sr-only">Maximum fee</span>
                  <input
                    className="min-h-[38px] w-full min-w-0 rounded-[7px] border border-[#e0e6ef] bg-white px-[10px] font-[inherit] text-xs text-[#536177]"
                    type="number"
                    min="0"
                    inputMode="numeric"
                    placeholder="Maximum fee"
                    value={filters.maximumTuition}
                    onChange={(event) => updateFilters({ maximumTuition: event.target.value })}
                  />
                </label>
              </div>
            </fieldset>
            <fieldset className="m-0 flex min-w-0 flex-col gap-2 border-0 p-0 text-xs font-semibold text-[#536177]">
              <legend className="mb-[7px] p-0">Scholarship</legend>
              <SearchableSelect
                label="Scholarship"
                options={[{ value: "available", label: "Available" }, { value: "unavailable", label: "Not available" }]}
                value={filters.scholarship}
                placeholder="Any scholarship status"
                onChange={(value) => updateFilters({ scholarship: value })}
                searchPlaceholder="Search scholarship status..."
              />
              <div className="grid grid-cols-2 gap-1 rounded-[7px] border border-[#e0e6ef] bg-white p-[3px]" role="group" aria-label="Scholarship range unit">
                <button
                  className="min-h-[30px] cursor-pointer rounded-[5px] border-0 bg-transparent px-2 py-1 font-[inherit] text-[11px] font-semibold text-[#536177] aria-pressed:bg-brand aria-pressed:text-white focus-visible:outline-2 focus-visible:outline-brand focus-visible:outline-offset-2"
                  type="button"
                  aria-pressed={filters.scholarshipMode === "flat"}
                  onClick={() => updateFilters({ scholarshipMode: "flat", minimumScholarship: "", maximumScholarship: "" })}
                >
                  Flat amount
                </button>
                <button
                  className="min-h-[30px] cursor-pointer rounded-[5px] border-0 bg-transparent px-2 py-1 font-[inherit] text-[11px] font-semibold text-[#536177] aria-pressed:bg-brand aria-pressed:text-white focus-visible:outline-2 focus-visible:outline-brand focus-visible:outline-offset-2"
                  type="button"
                  aria-pressed={filters.scholarshipMode === "percentage"}
                  onClick={() => updateFilters({ scholarshipMode: "percentage", minimumScholarship: "", maximumScholarship: "" })}
                >
                  Percentage
                </button>
              </div>
              <div className="flex gap-2">
                <label className="min-w-0 flex-1">
                  <span className="sr-only">Minimum scholarship {filters.scholarshipMode}</span>
                  <input
                    className="min-h-[38px] w-full min-w-0 rounded-[7px] border border-[#e0e6ef] bg-white px-[10px] font-[inherit] text-xs text-[#536177]"
                    type="number"
                    min="0"
                    step="any"
                    inputMode="decimal"
                    aria-label={`Minimum scholarship ${filters.scholarshipMode}`}
                    placeholder={filters.scholarshipMode === "flat" ? "Min amount" : "Min %"}
                    value={filters.minimumScholarship}
                    onChange={(event) => updateFilters({ minimumScholarship: event.target.value })}
                  />
                </label>
                <label className="min-w-0 flex-1">
                  <span className="sr-only">Maximum scholarship {filters.scholarshipMode}</span>
                  <input
                    className="min-h-[38px] w-full min-w-0 rounded-[7px] border border-[#e0e6ef] bg-white px-[10px] font-[inherit] text-xs text-[#536177]"
                    type="number"
                    min="0"
                    step="any"
                    inputMode="decimal"
                    aria-label={`Maximum scholarship ${filters.scholarshipMode}`}
                    placeholder={filters.scholarshipMode === "flat" ? "Max amount" : "Max %"}
                    value={filters.maximumScholarship}
                    onChange={(event) => updateFilters({ maximumScholarship: event.target.value })}
                  />
                </label>
              </div>
              <span className="text-[10px] font-normal leading-[1.4] text-muted">
                Flat amounts use each course’s listed currency; percentages are of tuition.
              </span>
            </fieldset>
            <label className="m-0 flex min-w-0 flex-col gap-[7px] border-0 p-0 text-xs font-semibold text-[#536177]">
              <span>Course language</span>
              <SearchableSelect
                label="Course language"
                options={languageOptions}
                value={filters.language}
                placeholder="Any language"
                onChange={(value) => updateFilters({ language: value })}
                searchPlaceholder="Search language..."
              />
            </label>
            <label className="flex min-h-[38px] items-center gap-[6px] self-end text-xs font-medium text-[#536177]">
              <input
                type="checkbox"
                checked={filters.verified}
                onChange={(event) => updateFilters({ verified: event.target.checked })}
              />
              Verified courses
            </label>
            <label className="flex min-h-[38px] items-center gap-[6px] self-end text-xs font-medium text-[#536177]">
              <input
                type="checkbox"
                checked={filters.interviewNeeded}
                onChange={(event) => updateFilters({ interviewNeeded: event.target.checked })}
              />
              Interview needed
            </label>
          </div>
          <div className="mt-[14px] flex justify-end">
            <button
              className="cursor-pointer rounded-md border border-[#e0e6ef] bg-white px-[10px] py-[7px] font-[inherit] text-xs text-[#526178]"
              type="button"
              onClick={() => onFiltersChange(emptyFilters)}
            >
              Clear filters
            </button>
          </div>
        </section>
      )}
    </div>
  );
}

const emptyFilters: CourseFilterValues = {
  country: "",
  university: "",
  level: "",
  stream: "",
  faculty: "",
  specialization: "",
  duration: "",
  minimumTuition: "",
  maximumTuition: "",
  scholarship: "",
  scholarshipMode: "flat",
  minimumScholarship: "",
  maximumScholarship: "",
  intake: "",
  language: "",
  verified: false,
  interviewNeeded: false,
  partner: "",
};
