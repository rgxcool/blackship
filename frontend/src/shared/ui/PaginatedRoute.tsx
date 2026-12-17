import type { ComponentType } from 'react';

type PaginationSearch = { page?: number };

type PaginationNavigate = (options: {
  search: (previous: PaginationSearch) => PaginationSearch;
}) => unknown;

type PaginatedPageProps = {
  page: number;
  onPageChange: (page: number) => void;
};

export function validatePageSearch(
  search: Record<string, unknown>,
): PaginationSearch {
  const page = Number(search.page);
  return Number.isInteger(page) && page > 1 ? { page } : {};
}

export function PaginatedRoute({
  useSearch,
  useNavigate,
  Page,
}: {
  useSearch: () => PaginationSearch;
  useNavigate: () => PaginationNavigate;
  Page: ComponentType<PaginatedPageProps>;
}) {
  const { page = 1 } = useSearch();
  const navigate = useNavigate();

  return (
    <Page
      page={page}
      onPageChange={(nextPage) =>
        void navigate({
          search: (previous) => ({
            ...previous,
            page: nextPage > 1 ? nextPage : undefined,
          }),
        })
      }
    />
  );
}