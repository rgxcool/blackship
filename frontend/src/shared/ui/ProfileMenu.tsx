import { useEffect, useRef, useState } from 'react';
import { LogOut, Moon, Sun } from 'lucide-react';
import { getProfile, logout } from '@/shared/auth';
import { useTheme } from '@/shared/lib';

const THEME_OPTIONS = [
  { value: 'light', label: 'Day', Icon: Sun },
  { value: 'dark', label: 'Night', Icon: Moon },
] as const;

type ProfileMenuProps = {
  variant: 'compact' | 'sidebar';
};

export function ProfileMenu({ variant }: ProfileMenuProps) {
  const [open, setOpen] = useState(false);
  const [avatarFailed, setAvatarFailed] = useState(false);
  const [theme, setTheme] = useTheme();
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

    function handleEscape(event: KeyboardEvent) {
      if (event.key === 'Escape') setOpen(false);
    }

    document.addEventListener('mousedown', handleClickOutside);
    document.addEventListener('keydown', handleEscape);
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
      document.removeEventListener('keydown', handleEscape);
    };
  }, []);

  const handleLogout = () => {
    setOpen(false);
    void logout();
  };

  const isCompact = variant === 'compact';

  return (
    <div className={`relative ${isCompact ? '' : 'w-full'}`} ref={menuRef}>
      <button
        type="button"
        onClick={() => setOpen((previous) => !previous)}
        className={isCompact
          ? 'inline-flex h-9 w-9 cursor-pointer items-center justify-center overflow-hidden rounded-full border border-slate-200 bg-slate-100 text-slate-600 hover:bg-slate-200 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400'
          : 'flex w-full cursor-pointer items-center gap-3 rounded-xl border-0 bg-transparent p-2 text-left hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400'}
        aria-label="Open profile menu"
        aria-expanded={open}
        aria-haspopup="true"
        title={displayName}
      >
        <span className={`inline-flex shrink-0 items-center justify-center overflow-hidden rounded-full bg-slate-100 text-slate-600 ${isCompact ? 'h-full w-full border-0' : 'h-9 w-9 border border-slate-200'}`}>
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
        </span>
        {!isCompact ? (
          <span className="min-w-0 flex-1">
            <span className="block truncate text-sm font-medium text-slate-800">{displayName}</span>
            <span className="block truncate text-xs text-slate-500">{profile?.email ?? 'Signed in'}</span>
          </span>
        ) : null}
      </button>

      {open ? (
        <div
          className={`absolute z-50 w-56 min-w-48 rounded-xl border border-slate-200 bg-white px-3 py-2 shadow-pop ${isCompact ? 'right-0 top-full mt-2' : 'bottom-full left-0 mb-2'}`}
          role="menu"
          aria-orientation="vertical"
        >
          <div className="flex flex-col gap-1 border-b border-slate-100 pb-3">
            <p className="m-0 text-sm font-medium whitespace-normal text-slate-900">{displayName}</p>
            <p className="m-0 text-xs whitespace-normal text-slate-500">{profile?.email ?? 'Signed in'}</p>
          </div>
          <div role="group" aria-label="Theme" className="my-2 grid grid-cols-2 gap-1 rounded-lg bg-slate-100 p-1">
            {THEME_OPTIONS.map(({ value, label, Icon }) => (
              <button
                key={value}
                type="button"
                role="menuitemradio"
                aria-checked={theme === value}
                onClick={() => setTheme(value)}
                className={`flex cursor-pointer items-center justify-center gap-1.5 rounded-md border-0 px-2 py-1.5 text-xs font-medium ${
                  theme === value ? 'bg-brand text-white' : 'bg-transparent text-slate-600 hover:text-slate-900'
                }`}
              >
                <Icon className="h-3.5 w-3.5" aria-hidden="true" />
                {label}
              </button>
            ))}
          </div>
          <button
            type="button"
            onClick={handleLogout}
            role="menuitem"
            className="flex w-full cursor-pointer items-center gap-2 border-0 bg-transparent px-3 py-2 text-left font-[inherit] text-sm text-red-600 hover:bg-red-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400"
          >
            <LogOut className="h-4 w-4" aria-hidden="true" />
            Log out
          </button>
        </div>
      ) : null}
    </div>
  );
}