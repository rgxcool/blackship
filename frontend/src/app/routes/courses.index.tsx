import { createFileRoute } from '@tanstack/react-router';
import { CourseManagementPage } from '@/pages/courses';
import { PaginatedRoute, validatePageSearch } from '@/shared/ui/PaginatedRoute';

export const Route = createFileRoute('/courses/')({
  validateSearch: validatePageSearch,
  component: () => (
    <PaginatedRoute
      useSearch={Route.useSearch}
      useNavigate={Route.useNavigate}
      Page={CourseManagementPage}
    />
  ),
});
