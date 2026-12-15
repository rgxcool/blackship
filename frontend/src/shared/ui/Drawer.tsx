import { useEffect, useId, useRef, type ReactNode } from 'react';
import { ChevronDown, ChevronUp, X } from 'lucide-react';

export interface DrawerProps {
  open: boolean;
  onClose: () => void;
  title: ReactNode;
  /** Small line under the title. */
  description?: ReactNode;
  /** Rendered in the header, before the close button (e.g. prev/next). */
  headerActions?: ReactNode;
  /** Rendered above the title (e.g. a status badge). */
  eyebrow?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
}

/**
 * Right-side slide-over built on the native <dialog> element, so Escape,
 * focus trapping and inert background are handled by the browser.
 */
export function Drawer({
  open,
  onClose,
  title,
  description,
  headerActions,
  eyebrow,
  children,
  footer,
}: DrawerProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  const titleId = useId();

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      dialog.showModal();
      closeRef.current?.focus();
    }
    if (!open && dialog.open) dialog.close();
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const root = document.documentElement;
    const previous = root.style.overflow;
    root.style.overflow = 'hidden';
    return () => {
      root.style.overflow = previous;
    };
  }, [open]);

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      onClose={onClose}
      onClick={(event) => {
        // A click on the dialog box itself (not its children) is a backdrop click.
        if (event.target === event.currentTarget) onClose();
      }}
      className="drawer fixed inset-y-0 left-auto right-0 m-0 h-dvh max-h-dvh w-full sm:max-w-[38rem] flex-col border-0 border-l border-slate-200 bg-white p-0 text-slate-900 shadow-pop backdrop:bg-slate-900/40 open:flex"
    >
      <header className="flex items-start justify-between gap-3 border-b border-slate-200 px-4 py-4 sm:px-6">
        <div className="min-w-0">
          {eyebrow ? <div className="mb-2 flex flex-wrap items-center gap-2">{eyebrow}</div> : null}
          <h2 id={titleId} className="m-0 break-words text-lg font-semibold tracking-tight text-slate-900">
            {title}
          </h2>
          {description ? <p className="m-0 mt-1 text-sm text-slate-500">{description}</p> : null}
        </div>
        <div className="flex shrink-0 items-center gap-1">
          {headerActions}
          <button
            type="button"
            ref={closeRef}
            onClick={onClose}
            aria-label="Close details"
            className="grid h-8 w-8 cursor-pointer place-items-center rounded-lg text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/40"
          >
            <X aria-hidden="true" className="h-4 w-4" />
          </button>
        </div>
      </header>

      <div className="min-h-0 flex-1 overflow-y-auto px-4 py-5 sm:px-6">{children}</div>

      {footer ? <footer className="border-t border-slate-200 bg-slate-50 px-4 py-3 sm:px-6">{footer}</footer> : null}
    </dialog>
  );
}

const navButtonClass =
  'grid h-8 w-8 cursor-pointer place-items-center rounded-lg text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/40 disabled:cursor-default disabled:opacity-30 disabled:hover:bg-transparent';

/** Up/down arrows for stepping through the rows of the table behind the drawer. */
export function DrawerNav({
  onPrevious,
  onNext,
  previousLabel = 'Previous record',
  nextLabel = 'Next record',
}: {
  onPrevious?: () => void;
  onNext?: () => void;
  previousLabel?: string;
  nextLabel?: string;
}) {
  return (
    <>
      <button type="button" aria-label={previousLabel} title={previousLabel} disabled={!onPrevious} onClick={onPrevious} className={navButtonClass}>
        <ChevronUp aria-hidden="true" className="h-4 w-4" />
      </button>
      <button type="button" aria-label={nextLabel} title={nextLabel} disabled={!onNext} onClick={onNext} className={navButtonClass}>
        <ChevronDown aria-hidden="true" className="h-4 w-4" />
      </button>
    </>
  );
}
