import { createFileRoute } from '@tanstack/react-router';
import { ActivityLogsPage } from '@/pages/activity-logs';

export const Route = createFileRoute('/activity-logs/')({
  validateSearch: (search: Record<string, unknown>): { page?: number } => {
    const page = Number(search.page);
    return Number.isInteger(page) && page > 1 ? { page } : {};
  },
  component: function ActivityLogsRoute() {
    const { page = 1 } = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
      <ActivityLogsPage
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