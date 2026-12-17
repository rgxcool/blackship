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
      className="shrink-0 rounded-xl border border-slate-200 bg-white p-3 shadow-sm sm:p-4"
      aria-label={ariaLabel}
    >
      <div className="flex flex-col gap-3 lg:flex-row lg:items-end">
        <div className="min-w-0 flex-1">{children}</div>
        <div className="flex flex-wrap items-end gap-2 lg:shrink-0">{actions}</div>
      </div>
      {footer}
    </section>
  );
}