import type { ReactNode } from 'react';

type DirectoryFilterBarProps = {
  ariaLabel: string;
  children: ReactNode;
  actions: ReactNode;
  footer?: ReactNode;
};

export function DirectoryFilterBar({
  ariaLabel,
  children,
  actions,
  footer,
}: DirectoryFilterBarProps) {
  return (
    <section
      className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5"
      aria-label={ariaLabel}
    >
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end">
        <div className="min-w-0 flex-1">{children}</div>
        <div className="flex flex-wrap items-end gap-3 lg:shrink-0">{actions}</div>
      </div>
      {footer}
    </section>
  );
}