import type { ReactNode } from 'react';

type PageHeaderProps = {
  title: string;
  description?: string;
  /** Count or status shown beside the title. Pass null to hide it (e.g. on error). */
  meta?: ReactNode;
  actions?: ReactNode;
};

export function PageHeader({ title, description, meta, actions }: PageHeaderProps) {
  return (
    <div className="flex shrink-0 flex-wrap items-end justify-between gap-x-4 gap-y-2">
      <div className="min-w-0">
        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h1 className="m-0 text-xl text-slate-900 sm:text-2xl">{title}</h1>
          {meta ? <span className="text-sm tabular-nums text-slate-500">{meta}</span> : null}
        </div>
        {description ? (
          <p className="mb-0 mt-1 hidden max-w-2xl text-sm text-slate-500 sm:block">{description}</p>
        ) : null}
      </div>
      {actions ? <div className="flex shrink-0 items-center gap-2">{actions}</div> : null}
    </div>
  );
}