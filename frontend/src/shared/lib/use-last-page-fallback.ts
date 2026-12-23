import { useEffect } from 'react';

/**
 * Moves to the last page when the current one no longer exists, e.g. after
 * deleting the only row on it or opening an old ?page= link.
 */
export function useLastPageFallback(
  page: number,
  pageCount: number,
  isSettled: boolean,
  onPageChange: (page: number) => void,
) {
  useEffect(() => {
    if (isSettled && page > pageCount) onPageChange(pageCount);
  }, [page, pageCount, isSettled, onPageChange]);
}