import { directoryStats } from "@/pages/courses/model/course-directory.mock";

export function StatsCards() {
  return (
    <section
      aria-label="Directory statistics"
      className="mb-[26px] grid grid-cols-4 gap-4 max-[700px]:grid-cols-2 max-[700px]:gap-[10px]"
    >
      {directoryStats.map((stat) => (
        <article
          className="flex min-h-24 items-center gap-[14px] rounded-xl border border-line bg-white p-5 shadow-[0_3px_14px_rgb(30_36_50_/_0.03)] max-[700px]:min-h-[82px] max-[700px]:gap-[10px] max-[700px]:p-[13px]"
          key={stat.label}
        >
          <span
            aria-hidden="true"
            className="grid h-11 w-11 flex-none place-items-center rounded-xl bg-brand-tint text-[22px] text-brand max-[700px]:h-9 max-[700px]:w-9 max-[700px]:basis-9"
          >
            {stat.icon}
          </span>
          <div>
            <p className="m-0 text-[22px] font-bold leading-[1.2] text-ink max-[700px]:text-[19px]">
              {stat.value.toLocaleString("en-US")}
            </p>
            <p className="mb-0 mt-[5px] text-xs text-muted">{stat.label}</p>
          </div>
        </article>
      ))}
    </section>
  );
}