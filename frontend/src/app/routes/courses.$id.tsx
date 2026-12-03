import { createFileRoute } from '@tanstack/react-router';
import { CourseDetailPage } from '@/pages/courses';

function CourseDetailRoute() {
  const { id } = Route.useParams();
  return <CourseDetailPage id={id} />;
}

export const Route = createFileRoute('/courses/$id')({
  component: CourseDetailRoute,
});