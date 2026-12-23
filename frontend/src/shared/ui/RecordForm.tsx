import { useId, useState, type FormEvent } from 'react';
import { Button } from '@/shared/ui/Button';

export type FormField = {
  name: string;
  label: string;
  type?: 'text' | 'number' | 'textarea' | 'select' | 'checkbox' | 'list';
  options?: string[];
  required?: boolean;
  wide?: boolean;
};

const control =
  'w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-800 outline-none focus:border-brand focus:ring-2 focus:ring-brand/20';

/** Form value (string or boolean) for a record value. */
const toInput = (value: unknown) =>
  typeof value === 'boolean' ? value : Array.isArray(value) ? value.join(', ') : String(value ?? '');

/** Request value for a form value; undefined means "do not send". */
function toBody(field: FormField, value: string | boolean) {
  if (typeof value === 'boolean') return value;
  if (field.type === 'list') return value.split(',').map((item) => item.trim()).filter(Boolean);
  if (field.type === 'number') return value === '' ? undefined : Number(value);
  return value.trim();
}

export function RecordForm({ record, fields, onSave, onSuccess }: {
  record: object;
  fields: FormField[];
  onSave: (changes: Record<string, unknown>) => Promise<unknown>;
  onSuccess?: () => void;
}) {
  const id = useId();
  const source = record as Record<string, unknown>;
  const [edits, setEdits] = useState<Record<string, string | boolean>>({});
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState<{ ok: boolean; text: string } | null>(null);

  const original = (field: FormField) =>
    field.type === 'checkbox' ? Boolean(source[field.name]) : toInput(source[field.name]);
  const changed = fields.filter((f) => f.name in edits && edits[f.name] !== original(f));
  const changes = Object.fromEntries(
    changed.map((f) => [f.name, toBody(f, edits[f.name])] as const).filter(([, v]) => v !== undefined),
  );
  const count = Object.keys(changes).length;
  const missing = changed.some((f) => f.required && !String(edits[f.name]).trim());

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    setMessage(null);
    try {
      await onSave(changes);
      setMessage({ ok: true, text: 'Changes saved.' });
      onSuccess?.();
    } catch (error) {
      setMessage({ ok: false, text: error instanceof Error ? error.message : 'Could not save. Try again.' });
    } finally {
      setSaving(false);
    }
  };

  return (
    <form onSubmit={(e) => void submit(e)} className="flex flex-col gap-4">
      <div className="grid gap-4 sm:grid-cols-2">
        {fields.map((field) => {
          const value = edits[field.name] ?? original(field);
          const set = (next: string | boolean) => {
            setMessage(null);
            setEdits((current) => ({ ...current, [field.name]: next }));
          };
          const common = { id: `${id}-${field.name}`, className: control, required: field.required };
          if (field.type === 'checkbox') {
            return (
              <label key={field.name} className="flex items-center gap-2 text-sm text-slate-700">
                <input type="checkbox" checked={Boolean(value)} onChange={(e) => set(e.target.checked)} className="h-4 w-4 accent-brand" />
                {field.label}
              </label>
            );
          }
          return (
            <div key={field.name} className={field.wide ? 'sm:col-span-2' : ''}>
              <label htmlFor={common.id} className="mb-1 block text-xs font-medium text-slate-600">
                {field.label}
              </label>
              {field.type === 'textarea' ? (
                <textarea {...common} rows={4} value={String(value)} onChange={(e) => set(e.target.value)} />
              ) : field.type === 'select' ? (
                <select {...common} value={String(value)} onChange={(e) => set(e.target.value)}>
                  {field.options?.map((option) => (
                    <option key={option} value={option}>{option === 'DRAFT' ? 'Draft' : 'Published'}</option>
                  ))}
                </select>
              ) : (
                <input {...common} type={field.type === 'number' ? 'number' : 'text'} min={0} value={String(value)} onChange={(e) => set(e.target.value)} />
              )}
              {field.type === 'list' ? <p className="m-0 mt-1 text-xs text-slate-500">Separate with commas.</p> : null}
            </div>
          );
        })}
      </div>
      <div className="sticky bottom-0 flex flex-wrap items-center gap-2 border-t border-slate-200 bg-white py-3">
        <p role="status" className={`m-0 mr-auto text-sm ${message && !message.ok ? 'text-red-700' : 'text-slate-500'}`}>
          {message?.text ?? (count ? `${count} unsaved ${count === 1 ? 'change' : 'changes'}` : 'No changes')}
        </p>
        <Button variant="outline" disabled={!count || saving} onClick={() => setEdits({})}>Discard</Button>
        <Button type="submit" loading={saving} disabled={!count || missing}>Save changes</Button>
      </div>
    </form>
  );
}