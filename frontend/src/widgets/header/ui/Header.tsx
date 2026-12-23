import { Link } from '@tanstack/react-router';
import { ProfileMenu } from '@/shared/ui';

export function Header() {
    return (
        <header className="sticky top-0 z-50 border-b border-slate-200/80 bg-white/92 backdrop-blur-[12px]">
            <div className="mx-auto flex h-14 max-w-[72rem] items-center justify-between gap-4 px-4 sm:px-6">
                <div className="flex items-center gap-6">
                    <Link
                        to="/"
                        className="inline-flex items-center gap-2 font-semibold tracking-[-0.01em] text-slate-900 no-underline hover:text-slate-700"
                    >
                        <span className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-brand text-sm font-bold text-white">
                            CD
                        </span>
                        <span className="hidden items-baseline gap-[0.4rem] sm:inline-flex">
                         Centralized Directory
                        </span>
                    </Link>

                    <nav className="flex items-center gap-0.5 sm:gap-1">
                        <Link
                            to="/universities"
                            className="whitespace-nowrap rounded-md px-1.5 py-1.5 text-xs font-medium text-slate-600 no-underline transition-colors hover:bg-slate-100 hover:text-slate-900  [&.active]:bg-brand-tint [&.active]:text-brand sm:px-3 sm:text-sm"
                            activeOptions={{ exact: false }}
                        >
                            Universities
                        </Link>
                        <Link
                            to="/courses"
                            className="whitespace-nowrap rounded-md px-1.5 py-1.5 text-xs font-medium text-slate-600 no-underline transition-colors hover:bg-slate-100 hover:text-slate-900  [&.active]:bg-brand-tint [&.active]:text-brand sm:px-3 sm:text-sm"
                            activeOptions={{ exact: false }}
                        >
                            Courses
                        </Link>
                        <Link
                            to="/activity-logs"
                            className="whitespace-nowrap rounded-md px-1.5 py-1.5 text-xs font-medium text-slate-600 no-underline transition-colors hover:bg-slate-100 hover:text-slate-900  [&.active]:bg-brand-tint [&.active]:text-brand sm:px-3 sm:text-sm"
                            activeOptions={{ exact: false }}
                        >
                            Activity logs
                        </Link>
                    </nav>
                </div>

                <ProfileMenu variant="compact" />
            </div>
        </header>
    );
}
