import { useState, type ReactNode } from 'react';
import { Drawer, DrawerNav } from '@/shared/ui/Drawer';
import { RecordFields } from '@/shared/ui/RecordViewer';

export const drawerLinkClass = {
  primary:
    'inline-flex h-10 items-center justify-center gap-2 rounded-lg bg-brand px-4 text-sm font-medium text-white no-underline shadow-sm transition-colors hover:bg-brand-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/40 focus-visible:ring-offset-2',
  secondary:
    'inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-4 text-sm font-medium text-slate-800 no-underline transition-colors hover:border-slate-300 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/40 focus-visible:ring-offset-2',
};

export type RecordHighlight = { label: string; value: ReactNode };

/** An extra tab beside Simple view and JSON view, e.g. "Update". */
export type RecordExtraView = { key: string; label: string; content: ReactNode };

type RecordDrawerProps = {
  open: boolean;
  onClose: () => void;
  eyebrow?: ReactNode;
  title: ReactNode;
  description?: ReactNode;
  /** Key facts shown above the full record. */
  highlights?: RecordHighlight[];
  /** Full record from the API; shown in Simple / JSON views once loaded. */
  record?: unknown;
  isLoading?: boolean;
  error?: string | null;
  recordLabel?: string;
  onPrevious?: () => void;
  onNext?: () => void;
  footer?: ReactNode;
  /** Extra tabs shown once the full record has loaded. */
  extraViews?: RecordExtraView[];
};

/**
 * The details panel used by every directory table (activity, universities, courses),
 * so a clicked row always opens the same kind of view.
 */
export function RecordDrawer({
  open,
  onClose,
  eyebrow,
  title,
  description,
  highlights = [],
  record,
  isLoading = false,
  error = null,
  recordLabel = 'record',
  onPrevious,
  onNext,
  footer,
  extraViews = [],
}: RecordDrawerProps) {
  const [view, setView] = useState('simple');
  const tabs = [{ key: 'simple', label: 'Simple view' }, { key: 'json', label: 'JSON view' }, ...extraViews];
  const extra = extraViews.find((item) => item.key === view);
  // Another record always opens read-only, never straight on Update or Delete.
  const fromSimpleView = (action: () => void) => () => {
    setView('simple');
    action();
  };

  return (
    <Drawer
      open={open}
      onClose={fromSimpleView(onClose)}
      eyebrow={eyebrow}
      title={title}
      description={description}
      headerActions={
        <DrawerNav
          onPrevious={onPrevious && fromSimpleView(onPrevious)}
          onNext={onNext && fromSimpleView(onNext)}
          previousLabel={`Previous ${recordLabel}`}
          nextLabel={`Next ${recordLabel}`}
        />
      }
      footer={footer}
    >
      <div className="flex flex-col gap-6">
        {highlights.length > 0 ? (
          <dl className="m-0 divide-y divide-slate-100 rounded-xl border border-slate-200 bg-white">
            {highlights.map((item) => (
              <div key={item.label} className="grid grid-cols-[7.5rem_minmax(0,1fr)] items-baseline gap-3 px-4 py-2.5 text-sm">
                <dt className="text-xs font-medium text-slate-500">{item.label}</dt>
                <dd className="m-0 min-w-0 break-words text-slate-900">{item.value || '—'}</dd>
              </div>
            ))}
          </dl>
        ) : null}

        {isLoading ? (
          <p className="m-0 rounded-lg border border-dashed border-slate-200 px-4 py-6 text-center text-sm text-slate-500" role="status">
            Loading full {recordLabel}…
          </p>
        ) : error ? (
          <p className="m-0 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">
            The full {recordLabel} could not be loaded: {error}
          </p>
        ) : record !== undefined ? (
          <>
            <div className="inline-flex self-start rounded-lg bg-slate-100 p-1" role="tablist" aria-label="Details view">
              {tabs.map((option) => (
                <button
                  key={option.key}
                  type="button"
                  role="tab"
                  aria-selected={view === option.key}
                  onClick={() => setView(option.key)}
                  className={`cursor-pointer rounded-md px-3 py-1.5 text-xs font-medium transition ${
                    view === option.key ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800'
                  }`}
                >
                  {option.label}
                </button>
              ))}
            </div>
            {extra ? (
              extra.content
            ) : view === 'simple' ? (
              <RecordFields record={record} columns={1} />
            ) : (
              <pre className="m-0 max-h-[70vh] overflow-auto rounded-xl bg-slate-900 p-4 text-xs leading-6 text-slate-100">
                <code>{JSON.stringify(record, null, 2)}</code>
              </pre>
            )}
          </>
        ) : null}
      </div>
    </Drawer>
  );
}
