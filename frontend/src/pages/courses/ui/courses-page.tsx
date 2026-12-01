import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { getCountryByIso3 } from "@/shared/api";
import { initialCourseSearchQuery, initialCourseSort } from "../model/course-directory.mock";
import type { Course, CourseFilterValues } from "../model/course";
import { courses } from "../model/courses.mock";
import { CourseFilters } from "./course-filters";
import { CourseRow } from "./course-row";
import { CourseSearchBar } from "./course-search-bar";
import { DirectoryTabs } from "./directory-tabs";
import { ResultsHeader } from "./results-header";
import { StatsCards } from "./stats-cards";

export function CoursesPage() {
  const [view, setView] = useState<"list" | "grid">("list");
  const [query, setQuery] = useState(initialCourseSearchQuery);
  const [filters, setFilters] = useState<CourseFilterValues>({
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
  });
  const [sortBy, setSortBy] = useState<string>(initialCourseSort);
  const [selectedCourseIds, setSelectedCourseIds] = useState<string[]>([]);
  const { data: selectedCountry } = useQuery({
    queryKey: ["countries", "by-iso3", filters.country],
    queryFn: ({ signal }) => getCountryByIso3(filters.country, signal),
    enabled: Boolean(filters.country),
    staleTime: 5 * 60 * 1000,
  });
  const filteredCourses = useMemo(
    () => filterCourses(courses, query, filters, selectedCountry?.name),
    [query, filters, selectedCountry?.name],
  );
  const allCoursesSelected = filteredCourses.length > 0 && filteredCourses.every((course) => selectedCourseIds.includes(course.id));

  const toggleCourseSelection = (courseId: string, selected: boolean) => {
    setSelectedCourseIds((selectedIds) =>
      selected
        ? Array.from(new Set([...selectedIds, courseId]))
        : selectedIds.filter((selectedId) => selectedId !== courseId),
    );
  };

  return (
    <main
      className="min-h-screen bg-canvas px-6 py-12 pb-20 font-sans text-ink max-[700px]:px-4 max-[700px]:pt-8 max-[700px]:pb-14 [&_button:focus-visible]:outline-3 [&_button:focus-visible]:outline-offset-2 [&_button:focus-visible]:outline-[#5b46f63d] [&_input:focus-visible]:outline-3 [&_input:focus-visible]:outline-offset-2 [&_input:focus-visible]:outline-[#5b46f63d] [&_select:focus-visible]:outline-3 [&_select:focus-visible]:outline-offset-2 [&_select:focus-visible]:outline-[#5b46f63d]"
    >
      <div className="mx-auto w-[min(1120px,100%)]">
        <header className="mb-7">
          <p className="m-0 mb-2 text-xs font-bold tracking-[0.1em] text-brand uppercase">Global education directory</p>
          <h1 className="m-0 text-[clamp(30px,4vw,38px)] font-bold tracking-[-0.04em] text-ink">Course directory</h1>
          <p className="mb-0 mt-2 text-[15px] text-muted">
            Explore courses from universities around the world.
          </p>
        </header>

        <StatsCards />

        <section
          aria-label="Find courses"
          className="relative z-[2] overflow-visible rounded-[14px] border border-line bg-white shadow-[0_3px_14px_rgb(30_36_50_/_0.03)]"
        >
          <DirectoryTabs />
          <div className="px-6 pt-[22px] pb-5 max-[700px]:p-4">
            <CourseSearchBar query={query} onQueryChange={setQuery} />
            <CourseFilters filters={filters} onFiltersChange={setFilters} />
          </div>
        </section>

        <section className="mt-[27px]" aria-label="Course results">
          <ResultsHeader
            view={view}
            onViewChange={setView}
            resultCount={filteredCourses.length}
            query={query}
            sortBy={sortBy}
            onSortBy={setSortBy}
          />
          <div className="group/table overflow-hidden rounded-[10px] border border-line bg-white" data-view={view}>
            <div className="grid min-h-12 grid-cols-[20px_minmax(190px,2fr)_minmax(110px,0.9fr)_minmax(90px,0.9fr)_minmax(130px,1fr)_minmax(130px,1fr)] items-center gap-x-4 border-b border-line bg-white px-5 text-[10px] font-bold tracking-[0.055em] text-[#727a88] uppercase max-[1050px]:hidden group-data-[view=grid]/table:hidden">
              <span>
                <input
                  type="checkbox"
                  aria-label="Select all courses"
                  checked={allCoursesSelected}
                  onChange={(event) =>
                    setSelectedCourseIds((selectedIds) => event.target.checked
                      ? Array.from(new Set([...selectedIds, ...filteredCourses.map((course) => course.id)]))
                      : selectedIds.filter((id) => !filteredCourses.some((course) => course.id === id))
                    )
                  }
                />
              </span>
              <span>Course &amp; institution</span>
              <span>Study level</span>
              <span>Intakes</span>
              <span>Tuition</span>
              <span className="whitespace-nowrap text-right">{filteredCourses.length} results</span>
            </div>
            <div
              aria-live="polite"
              className="grid gap-0 data-[view=grid]:grid-cols-2 data-[view=grid]:gap-3 data-[view=grid]:p-3 max-[1050px]:data-[view=grid]:grid-cols-1"
              data-view={view}
            >
              {filteredCourses.length ? filteredCourses.map((course) => (
                <CourseRow
                  course={course}
                  key={course.id}
                  selected={selectedCourseIds.includes(course.id)}
                  view={view}
                  onSelectionChange={(selected) => toggleCourseSelection(course.id, selected)}
                />
              )) : <p className="m-0 p-7 text-center text-[#68758a]">No courses match your filters.</p>}
            </div>
          </div>
        </section>
      </div>
    </main>
  );
}

function filterCourses(
  coursesToFilter: Course[],
  query: string,
  filters: CourseFilterValues,
  selectedCountryName?: string,
) {
  const normalizedQuery = query.trim().toLowerCase();

  return coursesToFilter.filter((course) => {
    const searchableText = course.title.toLowerCase();
    if (normalizedQuery && !searchableText.includes(normalizedQuery)) return false;
    if (filters.country) {
      if (
        !selectedCountryName ||
        course.country.toLowerCase() !== selectedCountryName.toLowerCase()
      ) {
        return false;
      }
    }
    if (filters.university && course.university !== filters.university) return false;
    if (filters.level && !course.level.startsWith(filters.level)) return false;
    if (filters.stream && course.stream !== filters.stream) return false;
    if (filters.faculty && course.faculty !== filters.faculty) return false;
    if (filters.specialization && course.specialization !== filters.specialization) return false;
    if (filters.partner && course.partner !== filters.partner) return false;
    if (filters.duration === "Under 1 Year" && course.durationMonths >= 12) return false;
    if (filters.duration === "1–2 Years" && (course.durationMonths < 12 || course.durationMonths > 24)) return false;
    if (filters.duration === "2–3 Years" && (course.durationMonths <= 24 || course.durationMonths > 36)) return false;
    if (filters.duration === "3+ Years" && course.durationMonths <= 36) return false;
    if (filters.minimumTuition && course.tuition.amount < Number(filters.minimumTuition)) return false;
    if (filters.maximumTuition && course.tuition.amount > Number(filters.maximumTuition)) return false;
    if (filters.scholarship === "available" && !course.scholarship) return false;
    if (filters.scholarship === "unavailable" && course.scholarship) return false;
    if (filters.minimumScholarship || filters.maximumScholarship) {
      if (!course.scholarship) return false;
      const scholarshipValue = filters.scholarshipMode === "percentage"
        ? course.scholarship.percentage
        : course.scholarship.amount;
      if (filters.minimumScholarship && scholarshipValue < Number(filters.minimumScholarship)) return false;
      if (filters.maximumScholarship && scholarshipValue > Number(filters.maximumScholarship)) return false;
    }
    if (filters.intake && !course.intakes.some((intake) => intake.toLowerCase().startsWith(filters.intake.slice(0, 3).toLowerCase()))) return false;
    if (filters.language && course.language !== filters.language) return false;
    if (filters.verified && !course.verified) return false;
    return true;
  });
}
