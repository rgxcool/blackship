import { createFileRoute } from '@tanstack/react-router';
import { UniversityDetailPage } from '@/pages/universities';

function UniversityDetailRoute() {
  const { id } = Route.useParams();
  return <UniversityDetailPage id={id} />;
}

export const Route = createFileRoute('/universities/$id')({
  component: UniversityDetailRoute,
});