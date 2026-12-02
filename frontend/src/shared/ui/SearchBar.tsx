import { useId, type FormEvent } from "react";

export interface SearchBarProps {
  query: string;
  onQueryChange: (query: string) => void;
  label: string;
  placeholder: string;
  submitLabel?: string;
  clearLabel?: string;
  className?: string;
  onSubmit?: (query: string) => void;
}

export function SearchBar({
  query,
  onQueryChange,
  label,
  placeholder,
  submitLabel = "Search",
  clearLabel = "Clear search",
  className,
  onSubmit,
}: SearchBarProps) {
  const inputId = useId();

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    onSubmit?.(query);
  };

  return (
    <form
      className={[
        "flex min-h-[60px] items-center gap-3 rounded-xl border border-line bg-gradient-to-b from-white to-[#fcfcff] py-[6px] pr-[7px] pl-[18px] shadow-[0_4px_14px_rgb(36_41_74_/_0.05)] transition-[border-color,box-shadow,background-color] duration-150 focus-within:border-brand focus-within:bg-white focus-within:shadow-[0_0_0_3px_rgb(91_70_246_/_0.12),0_6px_18px_rgb(36_41_74_/_0.08)] max-[700px]:gap-2 max-[700px]:pl-[11px] max-[560px]:min-h-[52px] max-[560px]:gap-[7px]",
        className,
      ]
        .filter(Boolean)
        .join(" ")}
      role="search"
      onSubmit={handleSubmit}
    >
      <label className="sr-only" htmlFor={inputId}>
        {label}
      </label>
      <span className="grid h-[22px] w-[22px] flex-none place-items-center text-muted" aria-hidden="true">
        <svg className="h-5 w-5 fill-none stroke-current [stroke-linecap:round] stroke-[1.8]" viewBox="0 0 24 24" focusable="false">
          <circle cx="10.8" cy="10.8" r="6.3" />
          <path d="m15.4 15.4 4.1 4.1" />
        </svg>
      </span>
      <input
        className="min-w-0 flex-1 border-0 py-[9px] text-sm text-ink outline-0 placeholder:text-[#9aa5b5] font-[inherit] [&::-webkit-search-cancel-button]:hidden"
        id={inputId}
        type="search"
        value={query}
        placeholder={placeholder}
        onChange={(event) => onQueryChange(event.target.value)}
      />
      <button
        className="grid h-[34px] w-[34px] flex-none cursor-pointer place-items-center rounded-[7px] border-0 bg-transparent text-[22px] text-[#77859a] transition-colors font-[inherit] disabled:opacity-35 enabled:hover:bg-brand-tint enabled:hover:text-brand"
        type="button"
        aria-label={clearLabel}
        disabled={!query}
        onClick={() => onQueryChange("")}
      >
        ×
      </button>
      <button
        className="inline-flex min-h-11 cursor-pointer items-center justify-center gap-[9px] rounded-[9px] border border-brand bg-brand px-5 text-[13px] font-semibold whitespace-nowrap text-white shadow-[0_3px_8px_rgb(91_70_246_/_0.18)] transition-[background-color,box-shadow,transform,translate] duration-150 font-[inherit] hover:-translate-y-px hover:bg-brand-hover hover:shadow-[0_5px_12px_rgb(91_70_246_/_0.24)] max-[560px]:min-h-10 max-[560px]:px-3"
        type="submit"
      >
        {submitLabel}
        <span aria-hidden="true">→</span>
      </button>
    </form>
  );
}
