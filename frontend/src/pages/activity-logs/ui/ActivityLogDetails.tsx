import { useState, type ReactNode } from 'react';
import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from 'lucide-react';
import type { ActivityLog } from '@/shared/api';
import { ActorChip, Badge, Drawer, DrawerNav, drawerLinkClass } from '@/shared/ui';
import {
  actionLabel,
  actionVariant,
  changedFields,
  entityLabel,
  fieldLabel,
  formatFull,
  isEmptyValue,
  hasOldValues,
} from '@/pages/activity-logs/model/format';

type ActivityLogDetailsProps = {
  log: ActivityLog | null;
  onClose: () => void;
  onPrevious?: () => void;
  onNext?: () => void;
};

function ValueBlock({ label, value, tone }: { label?: string; value: unknown; tone: 'old' | 'new' | 'plain' }) {
  const empty = isEmptyValue(value);
  const isObject = !empty && typeof value === 'object';
  const toneClass =
    tone === 'old'
      ? 'border-red-100 bg-red-50/60 text-red-900'
      : tone === 'new'
        ? 'border-emerald-100 bg-emerald-50/60 text-emerald-900'
        : 'border-slate-200 bg-slate-50 text-slate-800';

  return (
    <div className="min-w-0">
      {label ? <p className="m-0 mb-1 text-xs font-medium text-slate-500">{label}</p> : null}
      <div className={`rounded-lg border px-3 py-2 text-sm ${toneClass}`}>
        {empty ? (
          <span className="italic text-slate-400">Empty</span>
        ) : isObject ? (
          <pre className="m-0 max-h-48 overflow-auto whitespace-pre-wrap break-words font-mono text-xs leading-5">
            {JSON.stringify(value, null, 2)}
          </pre>
        ) : (
          <span className="break-words">{String(value)}</span>
        )}
      </div>
    </div>
  );
}

function Changes({ log }: { log: ActivityLog }) {
  const fields = changedFields(log);

  if (fields.length === 0) {
    return (
      <p className="m-0 rounded-lg border border-dashed border-slate-200 px-4 py-6 text-center text-sm text-slate-500">
        No field changes were recorded for this entry.
      </p>
    );
  }

  const heading =
    log.action === 'COPY' ? 'What was copied' : log.action === 'CREATE' ? 'Initial values' : log.action === 'IMPORT' && !hasOldValues(log) ? 'Imported values' : log.action === 'DELETE' ? 'Values before deletion' : 'What changed';

  return (
    <section aria-labelledby="log-changes">
      <h3 id="log-changes" className="m-0 mb-3 text-sm font-semibold text-slate-900">
        {heading}
        <span className="ml-2 font-normal text-slate-400">{fields.length}</span>
      </h3>
      <ul className="m-0 list-none space-y-3 p-0">
        {fields.map((field) => {
          const change = log.changes[field] ?? {};
          return (
            <li key={field} className="rounded-xl border border-slate-200 p-3">
              <p className="m-0 mb-2 text-sm font-medium text-slate-900">{fieldLabel(field)}</p>
              {log.action === 'UPDATE' || (log.action === 'IMPORT' && hasOldValues(log)) || (log.action === 'COPY' && change.old != null) ? (
                <div className="grid gap-2 sm:grid-cols-2">
                  <ValueBlock label="Before" value={change.old} tone="old" />
                  <ValueBlock label="After" value={change.new} tone="new" />
                </div>
              ) : log.action === 'CREATE' || log.action === 'IMPORT' || log.action === 'COPY' ? (
                <ValueBlock value={change.new} tone="plain" />
              ) : (
                <ValueBlock value={change.old} tone="plain" />
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}

function Meta({ log }: { log: ActivityLog }) {
  const rows: { label: string; value: ReactNode }[] = [
    { label: 'Performed by', value: <ActorChip name={log.actor_name} email={log.actor_email} avatar={log.actor_avatar} /> },
    { label: 'Account', value: log.actor_enterprise_id || (log.actor_is_platform ? 'Platform' : '—') },
    { label: 'When', value: <time dateTime={log.changed_at}>{formatFull(log.changed_at)}</time> },
    { label: 'Section', value: `${entityLabel(log.entity_type)} directory` },
    { label: 'Record ID', value: <code className="break-all font-mono text-xs">{log.entity_id}</code> },
  ];
  if (log.university_name || (log.entity_type === 'course' && log.university_id)) {
    rows.push({
      label: 'University',
      value:
        log.university_id && log.entity_type === 'course' ? (
          <Link
            to="/universities/$id"
            params={{ id: log.university_id }}
            className="text-brand hover:underline"
          >
            {log.university_name || log.university_id}
          </Link>
        ) : (
          log.university_name
        ),
    });
  }

  return (
    <dl className="m-0 divide-y divide-slate-100 rounded-xl border border-slate-200">
      {rows.map((row) => (
        <div key={row.label} className="grid grid-cols-[7.5rem_minmax(0,1fr)] gap-3 px-3 py-2.5 text-sm">
          <dt className="text-slate-500">{row.label}</dt>
          <dd className="m-0 min-w-0 break-words text-slate-900">{row.value}</dd>
        </div>
      ))}
    </dl>
  );
}

function OpenRecordLink({ log }: { log: ActivityLog }) {
  const className = drawerLinkClass.primary;

  if (log.action === 'DELETE') {
    return (
      <p className="m-0 text-sm text-slate-500">
        This {log.entity_type} was deleted, so there is no page to open.
      </p>
    );
  }

  const label = `Open ${log.entity_type}`;
  const icon = <ArrowUpRight aria-hidden="true" className="h-4 w-4" />;
  return log.entity_type === 'course' ? (
    <Link to="/courses/$id" params={{ id: log.entity_id }} className={className}>
      {label}
      {icon}
    </Link>
  ) : (
    <Link to="/universities/$id" params={{ id: log.entity_id }} className={className}>
      {label}
      {icon}
    </Link>
  );
}

export function ActivityLogDetails({ log, onClose, onPrevious, onNext }: ActivityLogDetailsProps) {
  const [view, setView] = useState<'simple' | 'json'>('simple');

  return (
    <Drawer
      open={log !== null}
      onClose={onClose}
      eyebrow={
        log ? (
          <>
            <Badge variant={actionVariant(log.action)}>{actionLabel(log)}</Badge>
            <span className="text-xs text-slate-400">Log #{log.id}</span>
          </>
        ) : null
      }
      title={log?.target_name || 'Activity details'}
      headerActions={
        <DrawerNav onPrevious={onPrevious} onNext={onNext} previousLabel="Newer entry" nextLabel="Older entry" />
      }
      footer={log ? <OpenRecordLink log={log} /> : null}
    >
      {log ? (
        <div className="flex flex-col gap-6">
          <div className="inline-flex self-start rounded-lg bg-slate-100 p-1" role="tablist" aria-label="Details view">
            {(['simple', 'json'] as const).map((option) => (
              <button
                key={option}
                type="button"
                role="tab"
                aria-selected={view === option}
                onClick={() => setView(option)}
                className={`cursor-pointer rounded-md px-3 py-1.5 text-xs font-medium transition ${
                  view === option ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800'
                }`}
              >
                {option === 'simple' ? 'Simple view' : 'JSON view'}
              </button>
            ))}
          </div>

          {view === 'simple' ? (
            <>
              <Meta log={log} />
              <Changes log={log} />
            </>
          ) : (
            <pre className="m-0 max-h-[70vh] overflow-auto rounded-xl bg-slate-900 p-4 text-xs leading-6 text-slate-100">
              <code>{JSON.stringify(log, null, 2)}</code>
            </pre>
          )}
        </div>
      ) : null}
    </Drawer>
  );
}
