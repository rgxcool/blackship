import { Activity, BookOpen, GraduationCap } from 'lucide-react';
import { Link } from '@tanstack/react-router';
import { ProfileMenu } from '@/shared/ui';

const navigationClass =
  'relative flex items-center gap-2.5 rounded-lg px-3 py-2 text-[13px] font-medium text-slate-600 no-underline transition-colors hover:bg-slate-100 hover:text-slate-900 [&.active]:bg-brand-tint [&.active]:text-brand [&.active]:before:absolute [&.active]:before:-left-3 [&.active]:before:top-2 [&.active]:before:bottom-2 [&.active]:before:w-[3px] [&.active]:before:rounded-r-full [&.active]:before:bg-brand';

const NAV_ITEMS = [
  { to: '/universities', label: 'Universities', Icon: GraduationCap },
  { to: '/courses', label: 'Courses', Icon: BookOpen },
  { to: '/activity-logs', label: 'Activity logs', Icon: Activity },
] as const;

export function Sidebar() {
  return (
    <aside
      className="sticky top-0 hidden h-dvh w-68 shrink-0 flex-col border-r border-slate-200 bg-white lg:flex"
      aria-label="Application sidebar"
    >
      <Link
        to="/"
        className="flex h-14 shrink-0 items-center gap-2 border-b border-slate-200 px-5 text-sm font-semibold tracking-[-0.01em] text-slate-900 no-underline transition-colors hover:text-slate-700"
      >
        <span className="inline-flex h-7 w-7 items-center justify-center rounded-md bg-brand text-[11px] font-bold text-white">
          CD
        </span>
        <span className="truncate text-lg font-bold">Centralized Directory</span>
      </Link>

      <nav className="min-h-0 flex-1 overflow-y-auto p-3" aria-label="Primary navigation">
        <ul className="m-0 flex list-none flex-col gap-0.5 p-0">
          {NAV_ITEMS.map(({ to, label, Icon }) => (
            <li key={to}>
              <Link to={to} activeOptions={{ exact: false }} className={navigationClass}>
                <Icon className="h-4 w-4 shrink-0" aria-hidden="true" />
                {label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>

      <div className="shrink-0 border-t border-slate-200 p-3">
        <ProfileMenu variant="sidebar" />
      </div>
    </aside>
  );
}
