import { courseSortOptions } from "../model/course-directory.mock";
import { SearchableSelect } from "@/shared/ui";

interface ResultsHeaderProps {
  view: "list" | "grid";
  onViewChange: (view: "list" | "grid") => void;
  resultCount: number;
  query: string;
  sortBy: string;
  onSortBy: React.Dispatch<React.SetStateAction<string>>;
}

export function ResultsHeader({ view, onViewChange, resultCount, query, sortBy, onSortBy }: ResultsHeaderProps) {
  return (
    <div className="mb-[14px] flex items-center justify-between gap-5 max-[700px]:flex-col max-[700px]:items-start max-[700px]:gap-3">
      <p className="m-0 text-[13px] text-[#68758a]">
        <strong className="font-bold text-ink">{resultCount} featured {resultCount === 1 ? "course" : "courses"}</strong>
        {query && (
          <>
            , matching <span className="font-semibold text-brand">'{query}'</span>
          </>
        )}
      </p>
      <div className="flex items-center gap-3 max-[700px]:w-full max-[700px]:justify-between">
        <label className="flex items-center gap-[7px] text-xs text-muted max-[410px]:gap-1">
          <span>Sort by</span>
          <SearchableSelect
            label="Sort by"
            options={courseSortOptions}
            value={sortBy}
            placeholder="Any sort option"
            onChange={(value) => onSortBy(value)}
            searchPlaceholder="Search sort option..."
          />
        </label>
        <div className="flex items-center gap-[3px] rounded-[7px] border border-line bg-white p-[3px]" role="group" aria-label="Results view">
          <button
            className={`grid h-7 w-[30px] cursor-pointer place-items-center rounded border-0 text-[17px] ${
              view === "list" ? "bg-brand-tint text-brand" : "bg-transparent text-[#8290a4]"
            }`}
            type="button"
            aria-label="List view"
            aria-pressed={view === "list"}
            onClick={() => onViewChange("list")}
          >
            ☰
          </button>
          <button
            className={`grid h-7 w-[30px] cursor-pointer place-items-center rounded border-0 text-[17px] ${
              view === "grid" ? "bg-brand-tint text-brand" : "bg-transparent text-[#8290a4]"
            }`}
            type="button"
            aria-label="Grid view"
            aria-pressed={view === "grid"}
            onClick={() => onViewChange("grid")}
          >
            ▦
          </button>
        </div>
      </div>
    </div>
  );
}