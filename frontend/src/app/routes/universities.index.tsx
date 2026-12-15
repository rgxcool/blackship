import { createFileRoute } from '@tanstack/react-router';
import { UniversitiesPage } from '@/pages/universities';

export const Route = createFileRoute('/universities/')({
  validateSearch: (search: Record<string, unknown>): { page?: number } => {
    const page = Number(search.page);
    return Number.isInteger(page) && page > 1 ? { page } : {};
  },
  component: function UniversitiesRoute() {
    const { page = 1 } = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
      <UniversitiesPage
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
  },
});