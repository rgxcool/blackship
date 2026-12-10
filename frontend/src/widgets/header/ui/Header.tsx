import { useState, useRef, useEffect } from 'react';
import { Link } from '@tanstack/react-router';
import { getProfile, logout } from '@/shared/auth';

export function Header() {
    const [open, setOpen] = useState(false);
    const [avatarFailed, setAvatarFailed] = useState(false);
    const menuRef = useRef<HTMLDivElement>(null);
    const profile = getProfile();
    const displayName = profile?.displayName || profile?.name || profile?.email || 'Account';
    const initials = displayName
        .split(/\s+/)
        .filter(Boolean)
        .slice(0, 2)
        .map((part) => part[0]?.toUpperCase() ?? '')
        .join('') || 'A';

    useEffect(() => {
        function handleClickOutside(event: MouseEvent) {
            if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
                setOpen(false);
            }
        }

        document.addEventListener('mousedown', handleClickOutside);
        return () => document.removeEventListener('mousedown', handleClickOutside);
    }, []);

    const handleLogout = () => {
        setOpen(false);
        void logout();
    };

    return (
        <header className="sticky top-0 z-50 border-b border-slate-200/80 bg-white/92 backdrop-blur-[12px]">
            <div className="mx-auto flex h-14 max-w-[72rem] items-center justify-between gap-4 px-4 sm:px-6">
                <div className="flex items-center gap-6">
                    <Link
                        to="/"
                        className="inline-flex items-center gap-2 font-semibold tracking-[-0.01em] text-slate-900 no-underline hover:text-slate-700"
                    >
                        <span className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-slate-900 text-sm font-bold text-white">
                            CD
                        </span>
                        <span className="hidden items-baseline gap-[0.4rem] sm:inline-flex">
                         Centralized Directory
                        </span>
                    </Link>

                    <nav className="flex items-center gap-0.5 sm:gap-1">
                        <Link
                            to="/universities"
                            className="rounded-md px-2 py-1.5 text-xs font-medium text-slate-600 no-underline transition-colors hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400 [&.active]:bg-slate-100 [&.active]:text-slate-900 sm:px-3 sm:text-sm"
                            activeOptions={{ exact: false }}
                        >
                            Universities
                        </Link>
                        <Link
                            to="/courses"
                            className="rounded-md px-2 py-1.5 text-xs font-medium text-slate-600 no-underline transition-colors hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400 [&.active]:bg-slate-100 [&.active]:text-slate-900 sm:px-3 sm:text-sm"
                            activeOptions={{ exact: false }}
                        >
                            Courses
                        </Link>
                        <Link
                            to="/activity-logs"
                            className="rounded-md px-2 py-1.5 text-xs font-medium text-slate-600 no-underline transition-colors hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400 [&.active]:bg-slate-100 [&.active]:text-slate-900 sm:px-3 sm:text-sm"
                            activeOptions={{ exact: false }}
                        >
                            Activity logs
                        </Link>
                    </nav>
                </div>

                <div className="relative" ref={menuRef}>
                    <button
                        type="button"
                        onClick={() => setOpen((prev) => !prev)}
                        className="inline-flex h-9 w-9 cursor-pointer items-center justify-center overflow-hidden rounded-full border border-slate-200/80 bg-slate-100 text-slate-600 transition-colors hover:bg-slate-200 hover:text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400"
                        aria-label="Open profile menu"
                        aria-expanded={open}
                        aria-haspopup="true"
                        title={displayName}
                    >
                        {profile?.avatar && !avatarFailed ? (
                            <img
                                src={profile.avatar}
                                alt=""
                                referrerPolicy="no-referrer"
                                onError={() => setAvatarFailed(true)}
                                className="h-full w-full object-cover"
                            />
                        ) : (
                            <span className="text-xs font-bold leading-none">{initials}</span>
                        )}
                    </button>

                    {open && (
                        <div
                            className="absolute right-0 mt-2 w-56 min-w-48 rounded-xl border border-slate-200 bg-white px-3 py-2 shadow-[0_10px_25px_rgb(226_232_240_/_0.5)]"
                            role="menu"
                            aria-orientation="vertical"
                        >
                            <div className="flex flex-1 flex-col gap-1 border-b border-slate-100 pb-3">
                                <p className="m-0 flex-1 text-sm font-medium whitespace-normal text-slate-900">
                                    {displayName}
                                </p>
                                <p className="m-0 flex-1 text-xs whitespace-normal text-slate-500">
                                    {profile?.email ?? 'Signed in'}
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={handleLogout}
                                role="menuitem"
                                className="flex w-full cursor-pointer items-center gap-2 border-0 bg-transparent px-3 py-2 text-left font-[inherit] text-sm text-red-600 hover:bg-red-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400"
                            >
                                <svg
                                    xmlns="http://www.w3.org/2000/svg"
                                    viewBox="0 0 20 20"
                                    fill="currentColor"
                                    className="h-5 w-5"
                                    aria-hidden="true"
                                >
                                    <path
                                        fillRule="evenodd"
                                        d="M3 4.25A2.25 2.25 0 0 1 5.25 2h5.5A2.25 2.25 0 0 1 13 4.25v2a.75.75 0 0 1-1.5 0v-2a.75.75 0 0 0-.75-.75h-5.5a.75.75 0 0 0-.75.75v11.5c0 .414.336.75.75.75h5.5a.75.75 0 0 0 .75-.75v-2a.75.75 0 0 1 1.5 0v2A2.25 2.25 0 0 1 10.75 18h-5.5A2.25 2.25 0 0 1 3 15.75V4.25Z"
                                        clipRule="evenodd"
                                    />
                                    <path
                                        fillRule="evenodd"
                                        d="M19 10a.75.75 0 0 0-.75-.75H8.704l1.048-.943a.75.75 0 1 0-1.004-1.114l-2.5 2.25a.75.75 0 0 0 0 1.114l2.5 2.25a.75.75 0 1 0 1.004-1.114l-1.048-.943h9.546A.75.75 0 0 0 19 10Z"
                                        clipRule="evenodd"
                                    />
                                </svg>
                                Log out
                            </button>
                        </div>
                    )}
                </div>
            </div>
        </header>
    );
}
