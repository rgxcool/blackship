import type { ActivityLog } from '@/shared/api';
import type { BadgeVariant } from '@/shared/ui';

const ACTIONS: Record<ActivityLog['action'], { past: string; variant: BadgeVariant }> = {
  CREATE: { past: 'created', variant: 'success' },
  UPDATE: { past: 'updated', variant: 'warning' },
  DELETE: { past: 'deleted', variant: 'danger' },
  IMPORT: { past: 'imported', variant: 'primary' },
  COPY: { past: 'copied', variant: 'primary' },
};

export function entityLabel(type: ActivityLog['entity_type']): string {
  return type === 'course' ? 'Course' : 'University';
}

/** "University created", "Course updated" … */
export function actionLabel(log: ActivityLog): string {
  return `${entityLabel(log.entity_type)} ${ACTIONS[log.action]?.past ?? log.action.toLowerCase()}`;
}

export function actionVariant(action: ActivityLog['action']): BadgeVariant {
  return ACTIONS[action]?.variant ?? 'neutral';
}

export function pastTense(action: ActivityLog['action']): string {
  return ACTIONS[action]?.past ?? action.toLowerCase();
}

function parse(value: string): Date | null {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

export function formatDate(value: string): string {
  const date = parse(value);
  return date ? new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' }).format(date) : '—';
}

export function formatClock(value: string): string {
  const date = parse(value);
  return date
    ? new Intl.DateTimeFormat(undefined, { timeStyle: 'short' }).format(date).toLowerCase()
    : '—';
}

export function formatFull(value: string): string {
  const date = parse(value);
  return date
    ? new Intl.DateTimeFormat(undefined, { dateStyle: 'full', timeStyle: 'medium' }).format(date)
    : '—';
}

export function fieldLabel(field: string): string {
  const text = field.replaceAll('_', ' ').trim();
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export function changedFields(log: ActivityLog): string[] {
  return Object.keys(log.changes ?? {}).sort();
}

/** True when an entry changed an existing record rather than adding one. */
export function hasOldValues(log: ActivityLog): boolean {
  return Object.values(log.changes ?? {}).some((change) => change.old != null);
}

export function isEmptyValue(value: unknown): boolean {
  return value === null || value === undefined || value === '';
}

export type LogSentence = {
  actor: string;
  verb: string;
  object: string;
  detail?: string;
};

function displayValue(value: unknown): string {
  return isEmptyValue(value) ? 'empty' : String(value);
}

export function describeLog(log: ActivityLog): LogSentence {
  const isLegacyImport = log.action === 'IMPORT' && log.actor_name === 'Legacy import';
  const actor = isLegacyImport ? 'The legacy directory' : log.actor_name || 'Unknown user';
  const noun = entityLabel(log.entity_type).toLowerCase();
  const article = `the ${noun}`;
  const object = `“${log.target_name || 'Untitled'}”`;

  // The server writes the whole sentence: it depends on what the copy changed.
  if (log.action === 'COPY') {
    const sentence = log.message.startsWith(actor) ? log.message.slice(actor.length) : log.message;
    return { actor, verb: '', object: sentence.trim().replace(/\.$/, '') };
  }

  if (log.action === 'CREATE') return { actor, verb: `created ${article}`, object };
  if (log.action === 'DELETE') return { actor, verb: `deleted ${article}`, object };

  const fields = changedFields(log);

  if (log.action === 'IMPORT') {
    if (isLegacyImport || !hasOldValues(log)) return { actor, verb: `imported ${article}`, object };
  }

  if (log.action === 'UPDATE' && fields.length === 1 && fields[0] === 'status') {
    const change = log.changes.status ?? {};
    return {
      actor,
      verb: `changed the status of ${article}`,
      object,
      detail: `from ${displayValue(change.old)} to ${displayValue(change.new)}`,
    };
  }

  const shown = fields.slice(0, 3).map(fieldLabel);
  const extra = fields.length - shown.length;
  return {
    actor,
    verb: log.action === 'IMPORT' ? `imported changes to ${article}` : `updated ${article}`,
    object,
    detail:
      shown.length > 0 ? `fields changed: ${shown.join(', ')}${extra > 0 ? ` and ${extra} more` : ''}` : undefined,
  };
}