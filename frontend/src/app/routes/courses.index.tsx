import { createFileRoute } from '@tanstack/react-router';
import { CourseManagementPage } from '@/pages/courses';

export const Route = createFileRoute('/courses/')({
  component: CourseManagementPage,
});
