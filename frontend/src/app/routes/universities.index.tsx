import { createFileRoute } from '@tanstack/react-router';
import { UniversitiesPage } from '@/pages/universities';

export const Route = createFileRoute('/universities/')({
  component: UniversitiesPage,
});