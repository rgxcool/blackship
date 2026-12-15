import { createFileRoute } from '@tanstack/react-router';
import { UniversitiesPage } from '@/pages/universities';
import { PaginatedRoute, validatePageSearch } from '@/shared/ui/PaginatedRoute';

export const Route = createFileRoute('/universities/')({
  validateSearch: validatePageSearch,
  component: () => (
    <PaginatedRoute
      useSearch={Route.useSearch}
      useNavigate={Route.useNavigate}
      Page={UniversitiesPage}
    />
  ),
});