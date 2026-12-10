import { createFileRoute } from '@tanstack/react-router';
import { ActivityLogsPage } from '@/pages/activity-logs';

export const Route = createFileRoute('/activity-logs/')({
  component: ActivityLogsPage,
});