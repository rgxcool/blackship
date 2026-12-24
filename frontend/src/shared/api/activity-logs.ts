import { apiFetch } from '@/shared/api/client';

export interface ActivityLog {
  id: number;
  entity_type: 'university' | 'course';
  entity_id: string;
  action: 'CREATE' | 'UPDATE' | 'DELETE' | 'IMPORT' | 'COPY';
  actor_enterprise_id?: string;
  actor_name: string;
  actor_is_platform: boolean;
  actor_email?: string;
  actor_avatar?: string;
  target_name: string;
  partner_name?: string;
  university_id: string;
  university_name?: string;
  message: string;
  changes: Record<string, { old?: unknown; new?: unknown }>;
  changed_at: string;
}

export interface ActivityLogPage {
  items: ActivityLog[];
  total: number;
  page: number;
  limit: number;
  has_next: boolean;
  has_previous: boolean;
}

export async function fetchActivityLogs(
  options: {
    page: number;
    limit: number;
    entityType?: string;
    action?: string;
    enterprise?: string;
    startDate?: string;
    endDate?: string;
  },
  signal?: AbortSignal,
): Promise<ActivityLogPage> {
  const params = new URLSearchParams({
    page: String(options.page),
    limit: String(options.limit),
  });
  if (options.entityType) params.set('entity_type', options.entityType);
  if (options.action) params.set('action', options.action);
  if (options.enterprise) params.set('enterprise', options.enterprise);
  if (options.startDate) params.set('start_date', options.startDate);
  if (options.endDate) params.set('end_date', options.endDate);
  return apiFetch<ActivityLogPage>(`/activity-logs?${params.toString()}`, { signal });
}