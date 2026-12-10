import { useEffect, useId, useRef, useState } from "react";

interface SearchableSelectProps {
  label: string;
  options: readonly (string | SearchableSelectOption)[];
  value: string;
  placeholder: string;
  searchPlaceholder: string;
  onChange: (value: string) => void;
  onSearchChange?: (search: string) => void;
  loading?: boolean;
  isLoading?: boolean;
  isFetchingNextPage?: boolean;
  hasNextPage?: boolean;
  onLoadMore?: () => void;
  emptyMessage?: string;
  disabled?: boolean;
  clearable?: boolean;
}

interface SearchableSelectOption {
  value: string;
  label: string;
  keywords?: readonly string[];
}

export function SearchableSelect({
  label,
  options,
  value,
  placeholder,
  searchPlaceholder,
  onChange,
  onSearchChange,
  loading = false,
  isLoading,
  isFetchingNextPage = false,
  hasNextPage = false,
  onLoadMore,
  emptyMessage,
  disabled = false,
  clearable = true,
}: SearchableSelectProps) {
  const [isOpen, setIsOpen] = useState(false);
  const [search, setSearch] = useState("");
  const [committedSearch, setCommittedSearch] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const [cachedSelectedOption, setCachedSelectedOption] = useState<SearchableSelectOption | null>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const searchInputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLUListElement>(null);
  const optionRefs = useRef<Array<HTMLButtonElement | null>>([]);
  const id = useId();
  const listboxId = `${id}-options`;
  const searchInputId = `${id}-search`;
  const normalizedOptions = options.map((option) =>
    typeof option === "string" ? { value: option, label: option, keywords: [] } : option,
  );
  const normalizedSearch = search.trim().toLowerCase();
  const isSearchPending = Boolean(onSearchChange) && isOpen && search !== committedSearch;
  const filteredOptions = onSearchChange
    ? (isSearchPending ? [] : normalizedOptions)
    : normalizedOptions.filter((option) =>
        [option.label, option.value, ...(option.keywords ?? [])].some((searchableValue) =>
          searchableValue.toLowerCase().includes(normalizedSearch),
        ),
      );
  const matchedOption = normalizedOptions.find((option) => option.value === value);
  const selectedOption = value
    ? (matchedOption ?? (cachedSelectedOption?.value === value ? cachedSelectedOption : undefined))
    : undefined;
  const showLoading = (isLoading ?? loading) || isSearchPending;

  useEffect(() => {
    if (matchedOption) {
      setCachedSelectedOption(matchedOption);
    } else if (!value) {
      setCachedSelectedOption(null);
    }
  }, [matchedOption, value]);

  useEffect(() => {
    if (!isOpen) return;

    const closeMenu = () => {
      setIsOpen(false);
      setSearch("");
      setCommittedSearch("");
      setActiveIndex(0);
      onSearchChange?.("");
    };

    const handlePointerDown = (event: PointerEvent) => {
      if (event.target instanceof Node && !containerRef.current?.contains(event.target)) {
        closeMenu();
      }
    };
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        closeMenu();
        triggerRef.current?.focus();
      }
    };

    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [isOpen, onSearchChange]);

  useEffect(() => {
    if (isOpen) searchInputRef.current?.focus();
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen || !onSearchChange) return;
    const timer = setTimeout(() => {
      setCommittedSearch(search);
      onSearchChange(search);
    }, 250);
    return () => clearTimeout(timer);
  }, [isOpen, onSearchChange, search]);

  useEffect(() => {
    if (isOpen && listRef.current) {
      listRef.current.scrollTop = 0;
    }
  }, [isOpen, normalizedSearch]);

  useEffect(() => {
    if (isOpen) optionRefs.current[activeIndex]?.scrollIntoView?.({ block: "nearest" });
  }, [activeIndex, isOpen]);

  const handleListScroll = () => {
    const el = listRef.current;
    if (!el || !onLoadMore || !hasNextPage || isFetchingNextPage) return;
    if (el.scrollTop + el.clientHeight >= el.scrollHeight - 24) {
      onLoadMore();
    }
  };

  const selectOption = (nextValue: string) => {
    const chosen = normalizedOptions.find((option) => option.value === nextValue) ?? null;
    setCachedSelectedOption(nextValue ? chosen : null);
    onChange(nextValue);
    setSearch("");
    setCommittedSearch("");
    onSearchChange?.("");
    setActiveIndex(0);
    setIsOpen(false);
  };

  return (
    <div
      className="relative min-w-[170px] max-w-[240px] max-[700px]:w-full max-[700px]:min-w-0 max-[700px]:max-w-none max-[700px]:[&:nth-child(2n)>div:last-child]:right-0 max-[700px]:[&:nth-child(2n)>div:last-child]:left-auto"
      ref={containerRef}
    >
      <div className="relative">
        <button
          aria-controls={listboxId}
          aria-expanded={isOpen}
          aria-haspopup="listbox"
          aria-label={`${label}: ${selectedOption?.label || placeholder}`}
          className="flex min-h-[38px] w-full cursor-pointer items-center justify-between gap-[10px] rounded-[7px] border border-line bg-white px-[11px] text-left text-xs text-[#555d6c] font-[inherit]"
          disabled={disabled}
          onClick={() => {
            if (disabled) return;
            if (isOpen) {
              setIsOpen(false);
              setSearch("");
              setCommittedSearch("");
              setActiveIndex(0);
              onSearchChange?.("");
            } else {
              setIsOpen(true);
            }
          }}
          ref={triggerRef}
          type="button"
        >
          <span className={`min-w-0 overflow-hidden text-ellipsis whitespace-nowrap ${value ? "pr-6" : ""}`}>{selectedOption?.label || placeholder}</span>
          <span aria-hidden="true" className="inline-flex flex-none items-center text-slate-500">
            <svg className="h-3 w-3 fill-none stroke-current [stroke-linecap:round] [stroke-linejoin:round] stroke-[1.8]" viewBox="0 0 12 12">
              <path d="M2.5 4.5 6 8l3.5-3.5" />
            </svg>
          </span>
        </button>
        {clearable && value && (
          <button
            aria-label={`Clear ${label}`}
            className="absolute top-1/2 right-[27px] grid h-5 w-5 -translate-y-1/2 cursor-pointer place-items-center rounded border-0 bg-transparent p-0 text-slate-500 hover:bg-[#f0f3ff] hover:text-brand"
            onClick={() => selectOption("")}
            title={`Clear ${label}`}
            type="button"
          >
            <svg aria-hidden="true" className="h-[11px] w-[11px] fill-none stroke-current [stroke-linecap:round] stroke-[1.8]" viewBox="0 0 12 12">
              <path d="M3 3l6 6M9 3l-6 6" />
            </svg>
          </button>
        )}
      </div>
      {isOpen && (
        <div className="absolute top-[calc(100%+6px)] left-0 z-30 w-[min(290px,calc(100vw_-_32px))] rounded-[9px] border border-line bg-white p-3 shadow-[0_12px_30px_rgb(26_47_79_/_0.14)]">
          <p className="m-0 mb-[10px] text-[13px] font-[650] text-[#293951]">Select {label}</p>
          <label className="flex min-h-[38px] items-center gap-2 rounded-[7px] border border-[#e0e6ef] px-[9px] text-[#8190a4]" htmlFor={searchInputId}>
            <span aria-hidden="true">⌕</span>
            <input
              className="w-full min-w-0 border-0 text-xs text-[#293951] outline-0 font-[inherit]"
              aria-activedescendant={filteredOptions[activeIndex] ? `${listboxId}-${activeIndex}` : undefined}
              aria-label={searchPlaceholder}
              autoComplete="off"
              id={searchInputId}
              onChange={(event) => {
                setSearch(event.target.value);
                setActiveIndex(0);
              }}
              onKeyDown={(event) => {
                if (event.key === "ArrowDown" && filteredOptions.length) {
                  event.preventDefault();
                  setActiveIndex((index) => (index + 1) % filteredOptions.length);
                } else if (event.key === "ArrowUp" && filteredOptions.length) {
                  event.preventDefault();
                  setActiveIndex((index) => (index - 1 + filteredOptions.length) % filteredOptions.length);
                } else if (event.key === "Enter" && filteredOptions[activeIndex]) {
                  event.preventDefault();
                  const nextValue = filteredOptions[activeIndex].value;
                  selectOption(value === nextValue ? "" : nextValue);
                }
              }}
              placeholder={searchPlaceholder}
              ref={searchInputRef}
              type="search"
              value={search}
            />
          </label>
          <ul aria-label={`${label} options`} className="mx-2 mt-2 mb-[-4px] max-h-56 list-none overflow-auto px-1 pb-1" id={listboxId} role="listbox" ref={listRef} onScroll={handleListScroll}>
            <li role="presentation">
              <button
                aria-selected={!value}
                className="flex w-full cursor-pointer items-center justify-between gap-2 rounded-md border-0 bg-transparent px-2 py-[9px] text-left text-xs text-[#536177] font-[inherit] hover:bg-[#f0f3ff] hover:text-brand aria-selected:bg-[#f0f3ff] aria-selected:text-brand"
                onClick={() => selectOption("")}
                role="option"
                type="button"
              >
                {placeholder}
              </button>
            </li>
            {filteredOptions.map((option, index) => {
              const isSelected = value === option.value;
              return (
                <li key={option.value} role="presentation">
                  <button
                    aria-selected={isSelected}
                    className={`flex w-full cursor-pointer items-center justify-between gap-2 rounded-md border-0 bg-transparent px-2 py-[9px] text-left text-xs text-[#536177] font-[inherit] hover:bg-[#f0f3ff] hover:text-brand aria-selected:bg-[#f0f3ff] aria-selected:text-brand [&.is-active]:bg-[#f0f3ff] [&.is-active]:text-brand${activeIndex === index ? " is-active" : ""}`}
                    id={`${listboxId}-${index}`}
                    onClick={() => selectOption(isSelected ? "" : option.value)}
                    ref={(element) => { optionRefs.current[index] = element; }}
                    role="option"
                    type="button"
                  >
                    <span>{option.label}</span>
                    {isSelected && (
                      <svg aria-hidden="true" className="h-3 w-3 flex-none fill-none stroke-current [stroke-linecap:round] [stroke-linejoin:round] stroke-2" viewBox="0 0 12 12">
                        <path d="M2.5 6.2 5 8.7 9.5 3.5" />
                      </svg>
                    )}
                  </button>
                </li>
              );
            })}
            {showLoading && (
              <li className="px-2 py-[10px] text-xs text-[#748197]" role="presentation">Loading...</li>
            )}
            {!showLoading && isFetchingNextPage && (
              <li className="px-2 py-[10px] text-xs text-[#748197]" role="presentation">Loading more...</li>
            )}
            {!showLoading && !isFetchingNextPage && !filteredOptions.length && (
              <li className="px-2 py-[10px] text-xs text-[#748197]" role="presentation">
                {emptyMessage ?? `No ${label.toLowerCase()} found.`}
              </li>
            )}
          </ul>
        </div>
      )}
    </div>
  );
}