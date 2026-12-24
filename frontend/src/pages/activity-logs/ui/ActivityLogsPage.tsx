import { useState } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { RefreshCw } from 'lucide-react';
import { fetchActivityLogs, type ActivityLog } from '@/shared/api';
import {
  Avatar,
  Badge,
  Button,
  DataTable,
  DirectoryToolbar,
  EmptyState,
  ErrorState,
  PageHeader,
  TableSkeleton,
  ToolbarField,
  type DataTableColumn,
} from '@/shared/ui';
import { RecordCount } from '@/shared/ui/RecordCount';
import { useDebouncedValue, useLastPageFallback } from '@/shared/lib';
import {
  actionLabel,
  actionVariant,
  describeLog,
  entityLabel,
  formatClock,
  formatDate,
} from '@/pages/activity-logs/model/format';
import { ActivityLogDetails } from '@/pages/activity-logs/ui/ActivityLogDetails';

const PAGE_SIZE = 20;

const controlClass =
  'h-10 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-800 outline-none transition focus:border-brand focus:ring-2 focus:ring-brand/15';

export function ActivityLogsPage({
  page,
  onPageChange,
}: {
  page: number;
  onPageChange: (page: number) => void;
}) {
  const [entityType, setEntityType] = useState('');
  const [action, setAction] = useState('');
  const [enterprise, setEnterprise] = useState('');
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [selected, setSelected] = useState<ActivityLog | null>(null);
  // Wait for typing to pause so each keystroke does not start a request.
  const enterpriseSearch = useDebouncedValue(enterprise.trim());

  const logsQuery = useQuery({
    queryKey: ['activity-logs', page, entityType, action, enterpriseSearch, startDate, endDate],
    queryFn: ({ signal }) =>
      fetchActivityLogs({ page, limit: PAGE_SIZE, entityType, action, enterprise: enterpriseSearch, startDate, endDate }, signal),
    placeholderData: keepPreviousData,
  });

  const items = logsQuery.data?.items ?? [];
  const total = logsQuery.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE));
  useLastPageFallback(page, pageCount, logsQuery.isSuccess && !logsQuery.isPlaceholderData, onPageChange);
  const hasFilters = Boolean(entityType || action || enterprise || startDate || endDate);

  const selectedIndex = selected ? items.findIndex((item) => item.id === selected.id) : -1;
  const newer = selectedIndex > 0 ? items[selectedIndex - 1] : undefined;
  const older = selectedIndex >= 0 && selectedIndex < items.length - 1 ? items[selectedIndex + 1] : undefined;

  const changeFilter = (setter: (value: string) => void) => (value: string) => {
    setter(value);
    onPageChange(1);
  };

  const clearFilters = () => {
    setEntityType('');
    setAction('');
    setEnterprise('');
    setStartDate('');
    setEndDate('');
    onPageChange(1);
  };

  const columns: DataTableColumn<ActivityLog>[] = [
    {
      key: 'user',
      header: 'Executor',
      width: '20%',
      cell: (row) => {
        const name = row.actor_name || 'Unknown user';
        return (
          <div className="flex min-w-0 items-center gap-3">
            <Avatar name={name} src={row.actor_avatar} />
            <div className="min-w-0">
              <p className="m-0 break-words font-semibold text-slate-900">{name}</p>
              {row.actor_email ? <p className="m-0 max-w-56 break-words text-xs text-slate-500">{row.actor_email}</p> : null}
            </div>
          </div>
        );
      },
    },
    {
      key: 'action',
      header: 'Action',
      className: '!px-1',
      width: '8%',
      cell: (row) => {
        const [entity, action] = actionLabel(row).split(' ');
        return (
          <Badge variant={actionVariant(row.action)} className="text-justify leading-tight">
            <span className="flex flex-col">
              <span>{entity}</span>
              <span>{action}</span>
            </span>
          </Badge>
        );
      },
    },
    {
      key: 'target',
      header: 'Target',
      className: '!px-1',
      width: '13%',
      cell: (row) => (
        <div className="min-w-0 max-w-56">
          <p className="m-0 font-semibold text-slate-900">{entityLabel(row.entity_type)}</p>
          <p className="m-0 break-words text-xs text-slate-500">{row.target_name}</p>
        </div>
      ),
    },
    {
      key: 'partner',
      header: 'Partner',
      className: '!px-1',
      width: '12%',
      cell: (row) => (
        <div className="min-w-0 max-w-40 break-words text-slate-700">
          {row.partner_name || '—'}
        </div>
      ),
    },
    {
      key: 'message',
      header: 'Message',
      width: '33%',
      cell: (row) => {
        const s = describeLog(row);
        return (
          <p className="m-0 min-w-0 max-w-[32rem] whitespace-normal break-words text-slate-700">
            <span className="font-semibold text-slate-900">{s.actor}</span>{' '}
            {s.verb ? <><span className="text-brand">{s.verb}</span>{' '}</> : null}
            <span className="font-semibold text-slate-900">{s.object}</span>
            {s.detail ? (
              <span>{s.detail.startsWith('from ') ? ' ' : ' — '}{s.detail}</span>
            ) : null}
            {row.entity_type === 'course' && row.university_name ? (
              <span className="text-slate-400"> (at the university “{row.university_name}”)</span>
            ) : null}
            .
          </p>
        );
      },
    },
    {
      key: 'time',
      header: 'Time',
      className: 'whitespace-nowrap tabular-nums',
      width: '14%',
      cell: (row) => (
        <time dateTime={row.changed_at} className="block whitespace-nowrap text-slate-700">
          {formatDate(row.changed_at)}
          <span className="block text-xs text-slate-500">at {formatClock(row.changed_at)}</span>
        </time>
      ),
    },
  ];

  return (
    <main className="flex min-h-0 flex-1 flex-col overflow-hidden bg-slate-50 px-3 py-3 sm:px-6 sm:py-5">
      <div className="mx-auto flex min-h-0 w-full max-w-7xl flex-1 flex-col gap-3">
        <PageHeader
          title="Activity logs"
          description="Every change made to universities and courses. Select a row to see what changed."
          actions={
            <div className="flex items-center gap-2">
              {logsQuery.isError || logsQuery.isPending ? null : <RecordCount total={total} />}
              <Button
                variant="outline"
                size="sm"
                onClick={() => void logsQuery.refetch()}
                disabled={logsQuery.isFetching}
                leftIcon={<RefreshCw className={`h-3.5 w-3.5 ${logsQuery.isFetching ? 'animate-spin' : ''}`} />}
              >
                Refresh
              </Button>
            </div>
          }
        />

        <DirectoryToolbar
          ariaLabel="Activity search and filters"
          query={enterprise}
          onQueryChange={changeFilter(setEnterprise)}
          searchLabel="Search activity"
          searchPlaceholder="Search name, email, enterprise…"
          activeFilterCount={[entityType, action, startDate, endDate].filter(Boolean).length}
          hasActiveFilters={hasFilters}
          onClearAll={clearFilters}
        >
          <ToolbarField label="Section" htmlFor="activity-section">
            <select
              id="activity-section"
              value={entityType}
              onChange={(event) => changeFilter(setEntityType)(event.target.value)}
              className={controlClass}
            >
              <option value="">All sections</option>
              <option value="university">Universities</option>
              <option value="course">Courses</option>
            </select>
          </ToolbarField>
          <ToolbarField label="Action" htmlFor="activity-action">
            <select
              id="activity-action"
              value={action}
              onChange={(event) => changeFilter(setAction)(event.target.value)}
              className={controlClass}
            >
              <option value="">All actions</option>
              <option value="CREATE">Created</option>
              <option value="UPDATE">Updated</option>
              <option value="DELETE">Deleted</option>
              <option value="IMPORT">Imported</option>
              <option value="COPY">Copied</option>
            </select>
          </ToolbarField>
          <ToolbarField label="From" htmlFor="activity-from" className="lg:w-40">
            <input
              id="activity-from"
              type="date"
              value={startDate}
              max={endDate || undefined}
              onChange={(event) => changeFilter(setStartDate)(event.target.value)}
              className={controlClass}
            />
          </ToolbarField>
          <ToolbarField label="To" htmlFor="activity-to" className="lg:w-40">
            <input
              id="activity-to"
              type="date"
              value={endDate}
              min={startDate || undefined}
              onChange={(event) => changeFilter(setEndDate)(event.target.value)}
              className={controlClass}
            />
          </ToolbarField>
        </DirectoryToolbar>

        {logsQuery.isPending ? (
          <TableSkeleton />
        ) : logsQuery.isError ? (
          <ErrorState
            title="Unable to load activity"
            message={logsQuery.error.message}
            onRetry={() => void logsQuery.refetch()}
          />
        ) : items.length === 0 ? (
          <EmptyState
            title="No activity found"
            body={
              hasFilters
                ? "No entries match the selected filters."
                : "Changes to universities and courses will appear here."
            }
            action={
              hasFilters ? (
                <Button variant="outline" size="sm" onClick={clearFilters}>
                  Clear filters
                </Button>
              ) : undefined
            }
          />
        ) : (
          <DataTable
            ariaLabel="Activity log"
            columns={columns}
            rows={items}
            getRowKey={(row) => String(row.id)}
            minWidth={0}
            justifyText
            page={page}
            pageCount={pageCount}
            pageSize={PAGE_SIZE}
            total={total}
            onPageChange={onPageChange}
            onRowClick={setSelected}
            activeRowKey={selected ? String(selected.id) : null}
            isRefreshing={logsQuery.isPlaceholderData}
          />
        )}
      </div>

      <ActivityLogDetails
        log={selected}
        onClose={() => setSelected(null)}
        onPrevious={newer ? () => setSelected(newer) : undefined}
        onNext={older ? () => setSelected(older) : undefined}
      />
    </main>
  );
}