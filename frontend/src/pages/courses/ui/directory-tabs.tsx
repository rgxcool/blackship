import { useState } from "react";
import { directoryTabs } from "@/pages/courses/model/course-directory.mock";

export function DirectoryTabs() {
  const [activeTab, setActiveTab] = useState("Courses");

  return (
    <div className="flex items-center justify-between gap-4 border-b border-line px-6 max-[700px]:gap-2 max-[700px]:px-4">
      <div className="flex gap-[30px] max-[700px]:gap-[18px]" role="tablist" aria-label="Directory type">
        {directoryTabs.map((tab) => {
          const isActive = activeTab === tab.label;
          return (
            <button
              className={`relative flex min-h-[58px] items-center gap-[9px] border-0 bg-transparent px-0.5 font-[inherit] text-sm font-semibold cursor-pointer ${
                isActive
                  ? 'text-brand after:absolute after:inset-x-0 after:-bottom-px after:h-0.5 after:bg-brand after:content-[""]'
                  : "text-muted"
              }`}
              id={`tab-${tab.label.toLowerCase()}`}
              key={tab.label}
              type="button"
              role="tab"
              aria-selected={isActive}
              onClick={() => setActiveTab(tab.label)}
            >
              {tab.label}
              <span
                className={`rounded-[20px] px-[7px] py-[3px] text-[11px] font-semibold ${
                  isActive ? "bg-brand-tint text-brand" : "bg-[#f1f3f6] text-muted"
                }`}
              >
                {tab.count.toLocaleString("en-US")}
              </span>
            </button>
          );
        })}
      </div>
      <button
        className="inline-flex min-h-10 items-center gap-2 border-0 bg-transparent p-0 text-[13px] font-semibold text-[#555d6c] cursor-pointer whitespace-nowrap max-[700px]:gap-[5px] max-[700px]:text-[11px]"
        type="button"
      >
        <svg
          aria-hidden="true"
          className="h-4 w-4 fill-none stroke-current stroke-[1.6] [stroke-linecap:round] [stroke-linejoin:round]"
          viewBox="0 0 20 20"
        >
          <path d="M5.5 3.5h9v13l-4.5-3-4.5 3v-13Z" />
        </svg>
        Saved searches
      </button>
    </div>
  );
}