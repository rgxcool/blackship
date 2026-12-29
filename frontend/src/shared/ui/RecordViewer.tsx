import { useState, type ReactNode } from 'react';
import { plainText } from '@/shared/lib';

type RecordViewerProps = {
  record: unknown;
  simpleContent?: ReactNode;
};

const ACRONYMS = new Set(['id', 'iso', 'url', 'uuid', 'api', 'ip']);

const labelFor = (key: string) =>
  key
    .replace(/([a-z0-9])([A-Z])/g, '$1 $2')
    .replace(/[_-]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
    .split(' ')
    .map((word, index) => {
      const lower = word.toLowerCase();
      if (ACRONYMS.has(lower)) return lower.toUpperCase();
      return index === 0 ? lower.charAt(0).toUpperCase() + lower.slice(1) : lower;
    })
    .join(' ');

/** The name or title shown as an item's heading, so it is not repeated as a row. */
const headingKey = (item: object) =>
  ['name', 'title'].find((key) => {
    const heading = (item as Record<string, unknown>)[key];
    return typeof heading === 'string' && heading.trim() !== '';
  });

export function ValueView({ value }: { value: unknown }) {
  if (value === null || value === undefined || value === '') {
    return <span className="text-slate-400">Not provided</span>;
  }

  if (Array.isArray(value)) {
    if (value.length === 0) return <span className="text-slate-400">No items</span>;
    if (value.every((item) => item === null || typeof item !== 'object')) {
      return <span className="whitespace-pre-line">{value.map((item) => plainText(String(item ?? ''))).join(', ')}</span>;
    }
    return (
      <div className="space-y-2">
        {value.map((item, index) => {
          if (item === null || typeof item !== 'object' || Array.isArray(item)) return <ValueView value={item} key={index} />;
          const heading = headingKey(item);
          const rest = Object.fromEntries(Object.entries(item).filter(([key]) => key !== heading));
          return (
            <div className="rounded-lg border border-slate-100 bg-slate-50/70 p-3" key={index}>
              <p className="m-0 mb-2 text-sm font-medium text-slate-900">
                {heading ? plainText(item[heading]) : `Item ${index + 1}`}
              </p>
              {Object.keys(rest).length > 0 ? <ValueView value={rest} /> : null}
            </div>
          );
        })}
      </div>
    );
  }

  if (typeof value === 'object') {
    // `raw` is the CRM's copy of the same details; JSON View still shows it
    const entries = Object.entries(value).filter(([key]) => key !== 'raw');
    if (entries.length === 0) return <span className="text-slate-400">No details</span>;
    return (
      <dl className="divide-y divide-slate-100 rounded-lg border border-slate-100 bg-white">
        {entries.map(([key, nestedValue]) => (
          <div className="grid gap-1 px-3 py-2.5 sm:grid-cols-[minmax(9rem,0.35fr)_minmax(0,1fr)] sm:gap-4" key={key}>
            <dt className="text-xs font-medium text-slate-500">{labelFor(key)}</dt>
            <dd className="m-0 min-w-0 break-words text-sm text-slate-800">
              <ValueView value={nestedValue} />
            </dd>
          </div>
        ))}
      </dl>
    );
  }

  if (typeof value === 'boolean') return <span>{value ? 'Yes' : 'No'}</span>;
  const text = plainText(String(value));
  if (!text.trim()) return <span className="text-slate-400">Not provided</span>;
  return <span className="whitespace-pre-line">{text}</span>;
}

export function RecordFields({ record, columns = 2 }: { record: unknown; columns?: 1 | 2 }) {
  const topLevel =
    record && typeof record === 'object' && !Array.isArray(record)
      ? Object.entries(record as Record<string, unknown>)
      : [['Response', record] as [string, unknown]];

  if (columns === 1) {
    return (
      <dl className="m-0 divide-y divide-slate-100 rounded-xl border border-slate-200 bg-white">
        {topLevel.map(([key, value]) => (
          <div className="grid gap-1 px-4 py-3 sm:grid-cols-[9rem_minmax(0,1fr)] sm:gap-4" key={key}>
            <dt className="text-xs font-medium text-slate-500 sm:pt-0.5">{labelFor(key)}</dt>
            <dd className="m-0 min-w-0 break-words text-sm leading-6 text-slate-900">
              <ValueView value={value} />
            </dd>
          </div>
        ))}
      </dl>
    );
  }

  return (
    <dl className="m-0 grid gap-3 md:grid-cols-2">
      {topLevel.map(([key, value]) => (
        <div className="min-w-0 rounded-lg border border-slate-200 bg-slate-50/50 p-3" key={key}>
          <dt className="mb-2 text-xs font-medium text-slate-500">{labelFor(key)}</dt>
          <dd className="m-0 min-w-0 break-words text-sm leading-6 text-slate-800">
            <ValueView value={value} />
          </dd>
        </div>
      ))}
    </dl>
  );
}

export function RecordViewer({ record, simpleContent }: RecordViewerProps) {
  const [view, setView] = useState<'simple' | 'json'>('simple');

  return (
    <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 px-4 py-3 sm:px-5">
        <div>
          <h2 className="m-0 text-sm font-semibold text-slate-900">Record data</h2>
          <p className="m-0 mt-1 text-xs text-slate-500">Switch between the readable fields and the complete API response.</p>
        </div>
        <div className="inline-flex rounded-lg bg-slate-100 p-1" role="tablist" aria-label="Record view">
          <button
            type="button"
            role="tab"
            aria-selected={view === 'simple'}
            onClick={() => setView('simple')}
            className={`rounded-md px-3 py-1.5 text-xs font-medium transition ${view === 'simple' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800'}`}
          >
            Simple View
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={view === 'json'}
            onClick={() => setView('json')}
            className={`rounded-md px-3 py-1.5 text-xs font-medium transition ${view === 'json' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800'}`}
          >
            JSON View
          </button>
        </div>
      </div>

      {view === 'simple' ? (
        <div className="space-y-4 p-4 sm:p-5">
          <RecordFields record={record} />
          {simpleContent}
        </div>
      ) : (
        <pre className="m-0 max-h-[72vh] overflow-auto bg-slate-900 p-4 text-xs leading-6 text-slate-100 sm:p-6">
          <code>{JSON.stringify(record, null, 2) ?? 'null'}</code>
        </pre>
      )}
    </section>
  );
}