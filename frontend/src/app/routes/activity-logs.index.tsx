import { createFileRoute } from '@tanstack/react-router';
import { ActivityLogsPage } from '@/pages/activity-logs';
import { PaginatedRoute, validatePageSearch } from '@/shared/ui/PaginatedRoute';

export const Route = createFileRoute('/activity-logs/')({
  validateSearch: validatePageSearch,
  component: () => (
    <PaginatedRoute
      useSearch={Route.useSearch}
      useNavigate={Route.useNavigate}
      Page={ActivityLogsPage}
    />
  ),
});