import { useId, useState, type ReactNode } from 'react';
import { Send, Trash2 } from 'lucide-react';
import { ApiRequestError } from '@/shared/api/client';
import { Button } from '@/shared/ui/Button';

/**
 * Update and delete panels shared by courses and universities, laid out like the
 * API docs: method and path, JSON request body, send, then the response.
 */

type ApiResult = { status: number | null; ok: boolean; body: unknown };

export type UpdateRequest = {
  path: string;
  initialBody: Record<string, unknown>;
  fields: { name: string; type: string }[];
  onSend: (body: unknown) => Promise<unknown>;
  onSuccess?: () => void;
};

export type DeleteRequest = {
  path: string;
  body?: Record<string, unknown>;
  /** What the person types to confirm. */
  confirmText: string;
  onDelete: () => Promise<unknown>;
  onSuccess?: () => void;
};

type PanelProps = {
  recordLabel: string;
  /** Who the change will be recorded as. */
  actor?: ReactNode;
};

function useRequest() {
  const [sending, setSending] = useState(false);
  const [result, setResult] = useState<ApiResult | null>(null);

  const send = async (request: () => Promise<unknown>, onSuccess?: () => void) => {
    setSending(true);
    setResult(null);
    try {
      const body = await request();
      setResult({ status: 200, ok: true, body });
      onSuccess?.();
    } catch (error) {
      setResult(
        error instanceof ApiRequestError
          ? { status: error.status, ok: false, body: error.body }
          : { status: null, ok: false, body: error instanceof Error ? error.message : String(error) },
      );
    } finally {
      setSending(false);
    }
  };

  return { sending, result, send };
}

function parseBody(text: string): { value?: unknown; error?: string } {
  try {
    const value: unknown = JSON.parse(text);
    if (!value || typeof value !== 'object' || Array.isArray(value)) {
      return { error: 'The body must be a JSON object.' };
    }
    return { value };
  } catch (error) {
    return { error: error instanceof Error ? error.message : 'Invalid JSON.' };
  }
}

const pretty = (value: unknown) => JSON.stringify(value, null, 2);

function Endpoint({ path }: { path: string }) {
  return (
    <p className="m-0 flex flex-wrap items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2">
      <span className="rounded bg-emerald-600 px-2 py-0.5 text-[11px] font-bold uppercase tracking-wide text-white">
        POST
      </span>
      <code className="break-all font-mono text-xs text-slate-800">/api/v1{path}</code>
    </p>
  );
}

function RecordedAs({ actor }: { actor?: ReactNode }) {
  if (!actor) return null;
  return (
    <div className="rounded-lg border border-slate-200 px-3 py-2">
      <p className="m-0 mb-2 text-xs font-medium text-slate-500">Saved to the activity log as</p>
      {actor}
    </div>
  );
}

function ResponseView({ result }: { result: ApiResult | null }) {
  if (!result) return null;
  return (
    <section aria-label="Response" role="status">
      <p className="m-0 mb-2 flex items-center gap-2 text-xs font-semibold text-slate-700">
        Response
        <span className={`rounded px-2 py-0.5 font-mono ${result.ok ? 'bg-emerald-100 text-emerald-800' : 'bg-red-100 text-red-800'}`}>
          {result.status ?? 'No response'}
        </span>
      </p>
      <pre className="m-0 max-h-72 overflow-auto whitespace-pre-wrap break-words rounded-xl bg-slate-900 p-4 text-xs leading-6 text-slate-100">
        <code>{typeof result.body === 'string' ? result.body : pretty(result.body)}</code>
      </pre>
    </section>
  );
}

export function UpdatePanel({ recordLabel, actor, path, initialBody, fields, onSend, onSuccess }: PanelProps & UpdateRequest) {
  const bodyId = useId();
  const [text, setText] = useState(() => pretty(initialBody));
  const { sending, result, send } = useRequest();
  const parsed = parseBody(text);

  return (
    <section className="flex flex-col gap-3" aria-label={`Update ${recordLabel}`}>
      <Endpoint path={path} />
      <p className="m-0 text-xs text-slate-500">
        Edit the JSON and send it.
      </p>
      <div>
        <div className="mb-1.5 flex flex-wrap items-center justify-between gap-2">
          <label htmlFor={bodyId} className="text-xs font-semibold text-slate-700">
            Request body <span className="font-normal text-slate-400">application/json</span>
          </label>
          <span className="flex gap-1">
            <Button variant="ghost" size="sm" disabled={!parsed.value} onClick={() => setText(pretty(parsed.value))}>
              Format
            </Button>
            <Button variant="ghost" size="sm" onClick={() => setText(pretty(initialBody))}>
              Reset
            </Button>
          </span>
        </div>
        <textarea
          id={bodyId}
          value={text}
          onChange={(event) => setText(event.target.value)}
          spellCheck={false}
          aria-invalid={Boolean(parsed.error)}
          rows={16}
          className="block w-full resize-y rounded-xl border border-slate-800 bg-slate-900 p-4 font-mono text-xs leading-6 text-slate-100 outline-none focus:ring-2 focus:ring-indigo-300"
        />
        {parsed.error ? (
          <p className="m-0 mt-1.5 text-xs text-red-700" role="alert">
            {parsed.error}
          </p>
        ) : null}
      </div>
      <details className="rounded-lg border border-slate-200 px-3 py-2">
        <summary className="cursor-pointer text-xs font-semibold text-slate-700">Accepted fields ({fields.length})</summary>
        <dl className="mb-0 mt-2 divide-y divide-slate-100">
          {fields.map((field) => (
            <div key={field.name} className="flex flex-wrap justify-between gap-2 py-1.5 font-mono text-xs">
              <dt className="text-slate-900">{field.name}</dt>
              <dd className="m-0 text-slate-500">{field.type}</dd>
            </div>
          ))}
        </dl>
      </details>
      <RecordedAs actor={actor} />
      <Button
        className="self-start"
        loading={sending}
        disabled={!parsed.value}
        leftIcon={<Send className="h-4 w-4" />}
        onClick={() => void send(() => onSend(parsed.value), onSuccess)}
      >
        Send API request
      </Button>
      <ResponseView result={result} />
    </section>
  );
}

export function DeletePanel({ recordLabel, actor, confirmText, onDelete, onSuccess }: PanelProps & DeleteRequest) {
  const confirmId = useId();
  const [open, setOpen] = useState(false);
  const [typed, setTyped] = useState('');
  const { sending, result, send } = useRequest();

  return (
    <section className="flex flex-col gap-3 rounded-xl border border-red-200 bg-red-50/50 p-4" aria-label={`Delete ${recordLabel}`}>
      <h3 className="m-0 text-base font-semibold text-slate-900">Delete this {recordLabel}</h3>
      <p className="m-0 text-sm text-slate-600">
        <strong className="break-words">{confirmText}</strong> will be removed from the directory.
      </p>
      {!open ? (
        <Button variant="outline" className="self-start text-red-700!" onClick={() => setOpen(true)}>
          Delete {recordLabel}
        </Button>
      ) : (
        <>
          <label htmlFor={confirmId} className="text-sm text-slate-700">
            Type <strong className="select-all break-words">{confirmText}</strong> to confirm
          </label>
          <input
            id={confirmId}
            autoFocus
            value={typed}
            onChange={(event) => setTyped(event.target.value)}
            autoComplete="off"
            className="h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm outline-none focus:border-red-400 focus:ring-2 focus:ring-red-100"
          />
          {actor}
          <div className="flex gap-2">
            <Button
              className="bg-red-600! hover:bg-red-700!"
              loading={sending}
              disabled={typed.trim() !== confirmText.trim() || result?.ok}
              leftIcon={<Trash2 className="h-4 w-4" />}
              onClick={() => void send(onDelete, onSuccess)}
            >
              Delete {recordLabel}
            </Button>
            <Button variant="ghost" disabled={sending || result?.ok} onClick={() => { setOpen(false); setTyped(''); }}>
              Cancel
            </Button>
          </div>
        </>
      )}
      {result ? (
        <p role="status" className={`m-0 text-sm ${result.ok ? 'text-emerald-700' : 'text-red-700'}`}>
          {result.ok ? 'Deleted.' : `Could not delete the ${recordLabel}. ${result.status ? `Error ${result.status}.` : 'Check your connection.'}`}
        </p>
      ) : null}
    </section>
  );
}
