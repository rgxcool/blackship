import { useState } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Activity, RefreshCw, SearchX } from 'lucide-react';
import { fetchActivityLogs, type ActivityLog } from '@/shared/api';
import { Badge, Button, DataTable, SearchBar, type DataTableColumn } from '@/shared/ui';
import {
  actionLabel,
  actionVariant,
  changedFields,
  fieldLabel,
  formatClock,
  formatDate,
  initials,
  pastTense,
} from '@/pages/activity-logs/model/format';
import { ActivityLogDetails } from '@/pages/activity-logs/ui/ActivityLogDetails';

const PAGE_SIZE = 20;
const MAX_FIELDS_SHOWN = 3;

const controlClass =
  'h-10 rounded-lg border border-slate-200 bg-white px-3 text-sm text-slate-800 outline-none transition focus:border-indigo-400 focus:ring-2 focus:ring-indigo-100';

function stop(event: { stopPropagation: () => void }) {
  event.stopPropagation();
}

function PageLink({ row }: { row: ActivityLog }) {
  if (row.action === 'DELETE') return <span className="text-xs text-slate-400">Page removed</span>;
  const className = 'text-xs font-medium text-slate-500 underline-offset-2 hover:text-[#4F39F6] hover:underline';
  return row.entity_type === 'course' ? (
    <Link to="/courses/$id" params={{ id: row.entity_id }} onClick={stop} className={className}>
      View page
    </Link>
  ) : (
    <Link to="/universities/$id" params={{ id: row.entity_id }} onClick={stop} className={className}>
      View page
    </Link>
  );
}

function Description({ row, onOpen }: { row: ActivityLog; onOpen: (row: ActivityLog) => void }) {
  const fields = changedFields(row);
  const shown = fields.slice(0, MAX_FIELDS_SHOWN).map(fieldLabel);
  const extra = fields.length - shown.length;

  return (
    <div className="min-w-64 max-w-[30rem]">
      <p className="m-0 text-slate-600">
        <span className="font-semibold text-slate-900">{row.target_name}</span> was {pastTense(row.action)}
        {row.action === 'UPDATE' && shown.length > 0 ? (
          <>
            {' '}
            — changed {shown.join(', ')}
            {extra > 0 ? ` and ${extra} more` : ''}
          </>
        ) : null}
        {row.entity_type === 'course' && row.university_name ? (
          <span className="text-slate-400"> · {row.university_name}</span>
        ) : null}
      </p>
      <p className="m-0 mt-1 flex items-center gap-3">
        <PageLink row={row} />
        <button
          type="button"
          onClick={(event) => {
            stop(event);
            onOpen(row);
          }}
          aria-label={`View details of log ${row.id}`}
          className="cursor-pointer rounded text-xs font-medium text-[#4F39F6] underline-offset-2 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#4F39F6]/40"
        >
          View details
        </button>
      </p>
    </div>
  );
}

export function ActivityLogsPage() {
  const [page, setPage] = useState(1);
  const [entityType, setEntityType] = useState('');
  const [action, setAction] = useState('');
  const [enterprise, setEnterprise] = useState('');
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [selected, setSelected] = useState<ActivityLog | null>(null);

  const logsQuery = useQuery({
    queryKey: ['activity-logs', page, entityType, action, enterprise, startDate, endDate],
    queryFn: ({ signal }) =>
      fetchActivityLogs({ page, limit: PAGE_SIZE, entityType, action, enterprise, startDate, endDate }, signal),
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
      key: 'id',
      header: 'ID',
      className: 'w-20 tabular-nums text-slate-500',
      cell: (row) => row.id,
    },
    {
      key: 'user',
      header: 'User',
      cell: (row) => {
        const name = row.actor_name || 'Unknown user';
        return (
          <div className="flex min-w-44 items-center gap-3">
            <span
              aria-hidden="true"
              className="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-slate-900 text-xs font-semibold text-white"
            >
              {initials(name)}
            </span>
            <div className="min-w-0">
              <p className="m-0 truncate font-semibold text-slate-900">{name}</p>
              <Badge variant="primary" className="mt-0.5 max-w-40 truncate">
                {row.actor_enterprise_id || (row.actor_is_platform ? 'Platform' : 'No account')}
              </Badge>
            </div>
          </div>
        );
      },
    },
    {
      key: 'date',
      header: 'Date',
      cell: (row) => <span className="whitespace-nowrap text-slate-700">{formatDate(row.changed_at)}</span>,
    },
    {
      key: 'time',
      header: 'Time',
      cell: (row) => (
        <time dateTime={row.changed_at} className="whitespace-nowrap text-slate-700">
          {formatClock(row.changed_at)}
        </time>
      ),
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
      key: 'description',
      header: 'Description',
      cell: (row) => <Description row={row} onOpen={setSelected} />,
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
          label="Search activity by enterprise name or ID"
          placeholder="Search by enterprise name or ID"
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
