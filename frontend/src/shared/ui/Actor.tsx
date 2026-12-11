import { useState } from 'react';

function initials(name: string): string {
  const letters = name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('');
  return letters || '?';
}

/** Casdoor profile picture, with initials when there is none or it fails to load. */
export function Avatar({ name, src }: { name: string; src?: string }) {
  const [failed, setFailed] = useState('');

  if (src && failed !== src) {
    return (
      <img
        src={src}
        alt=""
        referrerPolicy="no-referrer"
        onError={() => setFailed(src)}
        className="h-8 w-8 shrink-0 rounded-full bg-slate-100 object-cover"
      />
    );
  }
  return (
    <span
      aria-hidden="true"
      className="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-slate-900 text-xs font-semibold text-white"
    >
      {initials(name)}
    </span>
  );
}

/** Profile picture, name and email of one person. */
export function ActorChip({ name, email, avatar }: { name?: string; email?: string; avatar?: string }) {
  const shown = name || email || 'Unknown user';
  return (
    <span className="flex min-w-0 items-center gap-3">
      <Avatar name={shown} src={avatar} />
      <span className="min-w-0">
        <span className="block truncate text-sm font-semibold text-slate-900">{shown}</span>
        {email ? <span className="block truncate text-xs text-slate-500">{email}</span> : null}
      </span>
    </span>
  );
}
