import { createFileRoute } from '@tanstack/react-router';
import { CourseManagementPage } from '@/pages/courses';

export const Route = createFileRoute('/courses/')({
  validateSearch: (search: Record<string, unknown>): { page?: number } => {
    const page = Number(search.page);
    return Number.isInteger(page) && page > 1 ? { page } : {};
  },
  component: function CoursesRoute() {
    const { page = 1 } = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
      <CourseManagementPage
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
