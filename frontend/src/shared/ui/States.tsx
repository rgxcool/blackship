import type { ReactNode } from 'react';
import { AlertTriangle, SearchX } from 'lucide-react';
import { Button } from '@/shared/ui/Button';

const panel =
  'flex flex-col items-center justify-center gap-1 rounded-xl border bg-white px-6 py-10 text-center shadow-card';

export function EmptyState({ title, body, action }: { title: string; body: string; action?: ReactNode }) {
  return (
    <div className={`${panel} border-slate-200`}>
      <SearchX className="h-7 w-7 text-slate-300" aria-hidden="true" />
      <h2 className="m-0 mt-2 text-base font-semibold text-slate-800">{title}</h2>
      <p className="m-0 max-w-md text-sm text-slate-500">{body}</p>
      {action ? <div className="mt-3">{action}</div> : null}
    </div>
  );
}

export function ErrorState({ title, message, onRetry }: { title: string; message: string; onRetry: () => void }) {
  return (
    <div className={`${panel} border-red-200`} role="alert">
      <AlertTriangle className="h-7 w-7 text-red-400" aria-hidden="true" />
      <h2 className="m-0 mt-2 text-base font-semibold text-red-700">{title}</h2>
      <p className="m-0 max-w-md text-sm text-slate-500">{message}</p>
      <div className="mt-3">
        <Button variant="secondary" size="sm" onClick={onRetry}>
          Try again
        </Button>
      </div>
    </div>
  );
}