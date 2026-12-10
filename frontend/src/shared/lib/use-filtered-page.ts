import { useState } from 'react';

/**
 * Page number that falls back to 1 whenever `filterKey` changes, without the
 * extra request an effect-based reset would trigger (the query would first run
 * with the new filters on the old page).
 */
export function useFilteredPage(filterKey: string): [number, (page: number) => void] {
  const [state, setState] = useState({ key: filterKey, page: 1 });
  const page = state.key === filterKey ? state.page : 1;
  const setPage = (next: number) => setState({ key: filterKey, page: next });
  return [page, setPage];
}