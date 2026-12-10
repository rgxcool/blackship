import { createFileRoute } from '@tanstack/react-router';
import { useEffect, useRef, useState } from 'react';
import { ArrowLeft, ShieldAlert } from 'lucide-react';
import { completeLogin, switchAccount } from '@/shared/auth';

export const Route = createFileRoute('/callback')({
  component: CallbackRoute,
});

function CallbackRoute() {
  const ran = useRef(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (ran.current) return;
    ran.current = true;

    completeLogin(window.location.search)
      .then((path) => window.location.replace(path))
      .catch((err: Error) => setError(err.message));
  }, []);

  if (!error) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4">
        <div role="status" className="flex flex-col items-center text-center">
          <div className="mb-4 h-8 w-8 animate-spin rounded-full border-2 border-slate-200 border-t-slate-900 motion-reduce:animate-none" />
          <p className="m-0 text-sm font-medium text-slate-600">Signing you in…</p>
        </div>
      </main>
    );
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4">
      <div role="alert" className="flex w-full max-w-md flex-col items-center text-center">
        <span className="mb-6 inline-flex h-16 w-16 items-center justify-center rounded-2xl bg-red-50 text-red-600 ring-8 ring-red-50/50">
          <ShieldAlert className="h-8 w-8" aria-hidden="true" />
        </span>
        <p className="m-0 text-xs font-semibold tracking-[0.18em] text-red-600 uppercase">Error 401</p>
        <h1 className="mt-2 mb-0 text-3xl font-bold tracking-[-0.02em] text-slate-900">Unauthorized</h1>
        <p className="mt-3 mb-0 text-[15px] leading-relaxed text-slate-500">
          You don&apos;t have access to Centralized Directory. If you think this is a mistake, contact your administrator.
        </p>
        <p className="mt-4 mb-0 rounded-md bg-slate-100 px-3 py-1.5 font-mono text-xs text-slate-500">{error}</p>
        <button
          type="button"
          onClick={() => void switchAccount()}
          className="mt-8 inline-flex cursor-pointer items-center gap-2 rounded-lg border-0 bg-slate-900 px-5 py-2.5 font-[inherit] text-sm font-medium text-white transition-colors hover:bg-slate-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400"
        >
          <ArrowLeft className="h-4 w-4" aria-hidden="true" />
          Go back to login
        </button>
      </div>
    </main>
  );
}
