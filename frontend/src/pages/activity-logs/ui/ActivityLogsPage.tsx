import { useState } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Activity, ChevronRight, RefreshCw, SearchX } from 'lucide-react';
import { fetchActivityLogs, type ActivityLog } from '@/shared/api';
import { Avatar, Badge, Button, DataTable, SearchBar, type DataTableColumn } from '@/shared/ui';
import { useDebouncedValue } from '@/shared/lib';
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
  'h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-800 outline-none transition focus:border-indigo-400 focus:ring-2 focus:ring-indigo-100';

export function ActivityLogsPage() {
  const [page, setPage] = useState(1);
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
  const hasFilters = Boolean(entityType || action || enterprise || startDate || endDate);

  const selectedIndex = selected ? items.findIndex((item) => item.id === selected.id) : -1;
  const newer = selectedIndex > 0 ? items[selectedIndex - 1] : undefined;
  const older = selectedIndex >= 0 && selectedIndex < items.length - 1 ? items[selectedIndex + 1] : undefined;

  const changeFilter = (setter: (value: string) => void) => (value: string) => {
    setter(value);
    setPage(1);
  };

  const clearFilters = () => {
    setEntityType('');
    setAction('');
    setEnterprise('');
    setStartDate('');
    setEndDate('');
    setPage(1);
  };

  const columns: DataTableColumn<ActivityLog>[] = [
    {
      key: 'user',
      header: 'Executor',
      cell: (row) => {
        const name = row.actor_name || 'Unknown user';
        return (
          <div className="flex min-w-44 items-center gap-3">
            <Avatar name={name} src={row.actor_avatar} />
            <div className="min-w-0">
              <p className="m-0 truncate font-semibold text-slate-900">{name}</p>
              {row.actor_email ? <p className="m-0 max-w-56 truncate text-xs text-slate-500">{row.actor_email}</p> : null}
            </div>
          </div>
        );
      },
    },
    {
      key: 'action',
      header: 'Action',
      cell: (row) => (
        <Badge variant={actionVariant(row.action)} className="whitespace-nowrap">
          {actionLabel(row)}
        </Badge>
      ),
    },
    {
      key: 'target',
      header: 'Target',
      cell: (row) => (
        <div className="min-w-40 max-w-56">
          <p className="m-0 font-semibold text-slate-900">{entityLabel(row.entity_type)}</p>
          <p className="m-0 truncate text-xs text-slate-500">{row.target_name}</p>
        </div>
      ),
    },
    {
      key: 'partner',
      header: 'Partner',
      cell: (row) => (
        <div className="min-w-32 text-slate-700">{row.partner_name || '—'}</div>
      ),
    },
    {
      key: 'message',
      header: 'Message',
      cell: (row) => {
        const s = describeLog(row);
        return (
          <p className="m-0 min-w-64 max-w-[32rem] text-slate-700">
            <span className="font-semibold text-slate-900">{s.actor}</span>{' '}
            <span className="text-[#4F39F6]">{s.verb}</span>{' '}
            <span className="font-semibold text-slate-900">{s.object}</span>
            {s.detail ? (
              <span>
                {row.entity_type === 'course' && row.action === 'UPDATE' ? ' ' : ' — '}
                {s.detail}
              </span>
            ) : null}
            {row.entity_type === 'course' && row.university_name ? (
              <span className="text-slate-400"> · {row.university_name}</span>
            ) : null}
          </p>
        );
      },
    },
    {
      key: 'time',
      header: 'Time',
      cell: (row) => (
        <time dateTime={row.changed_at} className="block whitespace-nowrap text-slate-700">
          {formatDate(row.changed_at)}
          <span className="block text-xs text-slate-500">at {formatClock(row.changed_at)}</span>
        </time>
      ),
    },
    {
      key: 'open',
      header: '',
      className: 'w-8',
      cell: () => <ChevronRight className="h-4 w-4 text-slate-400" aria-hidden="true" />,
    },
  ];

  return (
    <main className="min-h-[calc(100vh-7rem)] bg-slate-50 px-4 py-8 sm:px-6 lg:py-10">
      <div className="mx-auto max-w-7xl space-y-6">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <p className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.16em] text-indigo-600">
              <Activity className="h-4 w-4" aria-hidden="true" /> Directory management
            </p>
            <h1 className="m-0 text-2xl font-semibold tracking-tight text-slate-950 sm:text-3xl">
              Activity logs
            </h1>
            <p className="mb-0 mt-2 max-w-2xl text-sm text-slate-500">
              Every change made to universities and courses. Select a row to see exactly what changed.
            </p>
          </div>
          <Badge variant="outline" size="md">
            {total.toLocaleString()} {hasFilters ? 'matching' : total === 1 ? 'entry' : 'entries'}
          </Badge>
        </div>

        <SearchBar
          query={enterprise}
          onQueryChange={changeFilter(setEnterprise)}
          label="Search activity by name, email, enterprise name or ID"
          placeholder="Search by name, email, or enterprise"
          clearLabel="Clear enterprise search"
        />

        <section
          className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5"
          aria-label="Activity filters"
        >
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-[repeat(4,minmax(0,1fr))_auto] lg:items-end">
            <label className="block text-xs font-medium text-slate-600">
              Section
              <select
                value={entityType}
                onChange={(event) => changeFilter(setEntityType)(event.target.value)}
                className={`${controlClass} mt-1.5 w-full`}
              >
                <option value="">All sections</option>
                <option value="university">Universities</option>
                <option value="course">Courses</option>
              </select>
            </label>
            <label className="block text-xs font-medium text-slate-600">
              Action
              <select
                value={action}
                onChange={(event) => changeFilter(setAction)(event.target.value)}
                className={`${controlClass} mt-1.5 w-full`}
              >
                <option value="">All actions</option>
                <option value="CREATE">Created</option>
                <option value="UPDATE">Updated</option>
                <option value="DELETE">Deleted</option>
              </select>
            </label>
            <label className="block text-xs font-medium text-slate-600">
              From date
              <input
                type="date"
                value={startDate}
                max={endDate || undefined}
                onChange={(event) => changeFilter(setStartDate)(event.target.value)}
                className={`${controlClass} mt-1.5 w-full`}
              />
            </label>
            <label className="block text-xs font-medium text-slate-600">
              To date
              <input
                type="date"
                value={endDate}
                min={startDate || undefined}
                onChange={(event) => changeFilter(setEndDate)(event.target.value)}
                className={`${controlClass} mt-1.5 w-full`}
              />
            </label>
            <div className="flex gap-2">
              <Button variant="secondary" size="sm" disabled={!hasFilters} onClick={clearFilters}>
                Clear filters
              </Button>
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
          </div>
        </section>

        {logsQuery.isPending ? (
          <div
            className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center text-sm text-slate-500"
            role="status"
          >
            Loading activity…
          </div>
        ) : logsQuery.isError ? (
          <div className="rounded-xl border border-rose-200 bg-white px-6 py-12 text-center" role="alert">
            <p className="m-0 text-sm font-semibold text-rose-700">Unable to load activity</p>
            <p className="mb-4 mt-2 text-sm text-slate-500">{logsQuery.error.message}</p>
            <Button variant="secondary" onClick={() => void logsQuery.refetch()}>
              Try again
            </Button>
          </div>
        ) : items.length === 0 ? (
          <div className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center">
            <SearchX className="mx-auto h-8 w-8 text-slate-300" aria-hidden="true" />
            <h2 className="mb-1 mt-3 text-base font-semibold text-slate-800">No activity found</h2>
            <p className="m-0 text-sm text-slate-500">
              {hasFilters
                ? 'No entries match the selected filters.'
                : 'Changes to universities and courses will appear here.'}
            </p>
          </div>
        ) : (
          <div className={logsQuery.isPlaceholderData ? 'opacity-60 transition-opacity' : 'transition-opacity'}>
            <DataTable
              ariaLabel="Activity log"
              columns={columns}
              rows={items}
              getRowKey={(row) => String(row.id)}
              minWidth={1120}
              summary={
                <>
                  <span className="font-semibold text-slate-900">{total.toLocaleString()}</span>{' '}
                  {total === 1 ? 'entry' : 'entries'}
                </>
              }
              hint="Select a row for details"
              page={page}
              pageCount={pageCount}
              onPageChange={setPage}
              onRowClick={setSelected}
              activeRowKey={selected ? String(selected.id) : null}
            />
          </div>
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