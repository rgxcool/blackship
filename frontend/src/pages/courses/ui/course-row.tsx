import { useState } from "react";
import type { Course } from "../model/course";

interface CourseRowProps {
  course: Course;
  selected: boolean;
  onSelectionChange: (selected: boolean) => void;
  view?: "list" | "grid";
}

export function CourseRow({ course, selected, onSelectionChange, view = "list" }: CourseRowProps) {
  const [isSaved, setIsSaved] = useState(false);
  const tuition = new Intl.NumberFormat(course.tuition.currency === "NPR" ? "en-IN" : "en", {
    maximumFractionDigits: 0,
  }).format(course.tuition.amount);
  const currencySymbols: Record<string, string> = { AUD: "$", CAD: "$", GBP: "£", NPR: "" };
  const currencySymbol = currencySymbols[course.tuition.currency] ?? course.tuition.currency;
  const isGrid = view === "grid";
  const isMasters = course.level.startsWith("Master");
  const rowClasses = isGrid
    ? "grid min-w-0 grid-cols-[20px_minmax(0,1fr)] items-start gap-x-4 gap-y-[10px] rounded-[9px] border border-line bg-white p-[18px] shadow-none max-[700px]:p-4 [&:not(:first-child)]:border-t [&:not(:first-child)]:border-line"
    : "grid min-w-0 grid-cols-[20px_minmax(190px,2fr)_minmax(110px,0.9fr)_minmax(90px,0.9fr)_minmax(130px,1fr)_minmax(130px,1fr)] items-center gap-x-4 rounded-none border-0 bg-white px-5 py-[19px] shadow-none [&:not(:first-child)]:border-t [&:not(:first-child)]:border-line max-[1050px]:grid-cols-[20px_minmax(0,1fr)_150px] max-[1050px]:gap-y-[10px] max-[700px]:grid-cols-[20px_minmax(0,1fr)] max-[700px]:gap-y-[9px] max-[700px]:p-4";
  const placement = {
    main: isGrid
      ? "col-start-2 row-start-1"
      : "max-[1050px]:col-start-2 max-[1050px]:row-start-1 max-[700px]:col-start-2 max-[700px]:row-start-1",
    badge: isGrid
      ? "col-start-2 row-start-2"
      : "max-[1050px]:col-start-3 max-[1050px]:row-start-1 max-[700px]:col-start-2 max-[700px]:row-start-2",
    intakes: isGrid
      ? "col-start-2 row-start-3"
      : "max-[1050px]:col-start-2 max-[1050px]:row-start-2 max-[700px]:col-start-2 max-[700px]:row-start-3",
    tuition: isGrid
      ? "col-start-2 row-start-4"
      : "max-[1050px]:col-start-3 max-[1050px]:row-start-2 max-[700px]:col-start-2 max-[700px]:row-start-4",
    actions: isGrid
      ? "col-start-2 row-start-5"
      : "max-[1050px]:col-start-3 max-[1050px]:row-start-3 max-[700px]:col-start-2 max-[700px]:row-start-5",
  };

  return (
    <article className={rowClasses} data-view={view}>
      <input
        className="m-0 h-[15px] w-[15px] cursor-pointer accent-brand"
        type="checkbox"
        aria-label={`Select ${course.title}`}
        checked={selected}
        onChange={(event) => onSelectionChange(event.target.checked)}
      />
      <div className={`min-w-0 ${placement.main}`}>
        <h3 className="m-0 text-sm font-bold leading-[1.4] text-ink">{course.title}</h3>
        <p className="mb-0 mt-1 text-xs text-[#4f5766]">{course.university}</p>
        <p className="mb-0 mt-[5px] text-[11px] leading-[1.45] text-muted">
          {course.city}, {course.country} <span className="mx-1 text-[#a4afbd]" aria-hidden="true">·</span> {course.partner}
        </p>
      </div>
      <span
        className={`justify-self-start rounded-[20px] border-0 px-[9px] py-[5px] text-[10px] font-semibold whitespace-nowrap ${
          isMasters ? "bg-[#f3f1ff] text-[#5545ca]" : "bg-[#f1f3f6] text-[#596170]"
        } ${placement.badge}`}
      >
        {course.level}
      </span>
      <div className={`m-0 text-xs leading-[1.5] text-[#555d6c] ${placement.intakes}`}>{course.intakes.join(" · ")}</div>
      <div className={`flex min-w-0 flex-col gap-1 ${placement.tuition}`}>
        <strong className="text-ink text-[13px] whitespace-nowrap">{course.tuition.currency} {currencySymbol}{tuition}</strong>
        <span className="text-muted text-[11px]">{course.tuition.period}</span>
      </div>
      <div
        className={`flex min-w-0 gap-[6px] ${
          isGrid ? "flex-row items-center justify-between" : "flex-col items-stretch"
        } max-[700px]:flex-row max-[700px]:items-center max-[700px]:justify-start max-[700px]:gap-3 ${placement.actions}`}
      >
        <button className="inline-flex min-h-[34px] cursor-pointer items-center justify-center gap-[9px] rounded-[7px] border border-[#d8d4ff] bg-white px-[10px] font-[inherit] text-[11px] font-semibold whitespace-nowrap text-brand max-[700px]:min-w-[130px]" type="button">
          View course
          <span aria-hidden="true">→</span>
        </button>
        <button
          className={`inline-flex h-[26px] w-auto flex-none cursor-pointer items-center justify-center gap-[6px] rounded-[5px] border-0 bg-transparent font-[inherit] text-[11px] ${
            isSaved ? "text-brand" : "text-[#656d7c]"
          }`}
          type="button"
          aria-label={isSaved ? `Unsave ${course.title}` : `Save ${course.title}`}
          aria-pressed={isSaved}
          onClick={() => setIsSaved((saved) => !saved)}
        >
          <svg
            aria-hidden="true"
            viewBox="0 0 20 20"
            className="h-[14px] w-[14px] fill-none stroke-current stroke-[1.6] [stroke-linecap:round] [stroke-linejoin:round]"
          >
            <path d="M5.5 3.5h9v13l-4.5-3-4.5 3v-13Z" />
          </svg>
          {isSaved ? "Saved" : "Save"}
        </button>
      </div>
    </article>
  );
}
