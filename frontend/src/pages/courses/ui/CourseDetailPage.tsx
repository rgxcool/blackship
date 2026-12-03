import { Link } from '@tanstack/react-router';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeft, ArrowUpRight } from 'lucide-react';
import {
  fetchCountries,
  fetchCourseById,
  fetchUniversityById,
  formatDateTime,
  getPartnerName,
  statusVariant,
} from '@/shared/api';
import { Badge, RecordViewer } from '@/shared/ui';

type CourseDetailPageProps = { id: string };

function versionFor(record: unknown): string {
  if (!record || typeof record !== 'object') return '';
  const value = record as Record<string, unknown>;
  const version = value.updated_version ?? value.updatedVersion;
  return version === undefined || version === null || version === '' ? '' : String(version);
}

export function CourseDetailPage({ id }: CourseDetailPageProps) {
  const courseQuery = useQuery({
    queryKey: ['management-course', id],
    queryFn: ({ signal }) => fetchCourseById(id, signal),
    enabled: Boolean(id),
  });
  const course = courseQuery.data;
  const universityId = course?.university?.id ?? course?.university_id;
  const universityQuery = useQuery({
    queryKey: ['management-course-university', universityId],
    queryFn: ({ signal }) => fetchUniversityById(universityId ?? '', signal),
    enabled: Boolean(universityId),
  });
  const countriesQuery = useQuery({
    queryKey: ['management-country-names'],
    queryFn: async () => {
      try {
        return await fetchCountries();
      } catch {
        return [];
      }
    },
    staleTime: 60 * 60_000,
  });

  const university = universityQuery.data;
  const country = countriesQuery.data?.find(
    (item) => item.iso3.toUpperCase() === university?.country_iso?.toUpperCase(),
  );
  const partner = course
    ? (course.is_asterconsult
      ? 'Asterconsult'
      : (university && university.created_by_enterprise_id === course.created_by_enterprise_id
        ? university.created_by_enterprise_name ?? ''
        : getPartnerName(course.course_metadata)))
    : '';
  const version = versionFor(course);

  return (
    <main className="min-h-[calc(100vh-7rem)] bg-slate-50 px-4 py-8 sm:px-6 lg:py-10">
      <div className="mx-auto max-w-7xl space-y-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <button type="button" onClick={() => window.history.back()} className="inline-flex items-center gap-2 border-0 bg-transparent p-0 text-sm font-medium text-slate-600 hover:text-indigo-700">
            <ArrowLeft className="h-4 w-4" aria-hidden="true" /> Back
          </button>
          <Link to="/courses" className="text-xs font-medium text-slate-500 underline decoration-slate-300 underline-offset-4 hover:text-indigo-700">Courses list</Link>
        </div>

        {courseQuery.isPending ? (
          <div className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center text-sm text-slate-500" role="status">Loading course details…</div>
        ) : courseQuery.isError || !course ? (
          <div className="rounded-xl border border-rose-200 bg-white px-6 py-12 text-center" role="alert">
            <h1 className="m-0 text-lg font-semibold text-slate-900">Unable to load course</h1>
            <p className="mb-0 mt-2 text-sm text-slate-500">{courseQuery.error instanceof Error ? courseQuery.error.message : 'The API returned no course record.'}</p>
          </div>
        ) : (
          <>
            <header className="flex flex-wrap items-start justify-between gap-4">
              <div>
                <p className="mb-2 text-xs font-semibold uppercase tracking-[0.16em] text-indigo-600">Course details</p>
                <h1 className="m-0 text-2xl font-semibold tracking-tight text-slate-950 sm:text-3xl">{course.title}</h1>
                <p className="mb-0 mt-2 text-sm text-slate-500">{course.code || course.id}{university ? ` · ${university.name}` : ''}</p>
              </div>
              <div className="flex flex-wrap gap-2">
                <Badge variant={statusVariant(course.status)}>{course.status || 'Unknown'}</Badge>
                {partner ? <Badge variant="primary" dotColor="#6366f1">{partner}</Badge> : null}
                {version ? <Badge variant="outline">v{version}</Badge> : null}
                <Badge variant="outline">Updated {formatDateTime(course.updated_at)}</Badge>
                {universityId ? (
                  <Link to="/universities/$id" params={{ id: universityId }} className="inline-flex items-center gap-1.5 rounded-lg border border-indigo-200 bg-white px-3 py-1.5 text-xs font-semibold text-indigo-700 no-underline hover:bg-indigo-50">
                    View university <ArrowUpRight className="h-3.5 w-3.5" aria-hidden="true" />
                  </Link>
                ) : null}
              </div>
            </header>

            <RecordViewer
              record={course}
              simpleContent={(
                <section className="rounded-lg border border-indigo-100 bg-indigo-50/50 p-4" aria-label="Associated university">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3 className="m-0 text-xs font-semibold uppercase tracking-wide text-indigo-800">Associated university</h3>
                    {universityId ? (
                      <Link to="/universities/$id" params={{ id: universityId }} className="inline-flex items-center gap-1 text-xs font-semibold text-indigo-700 no-underline hover:text-indigo-900">
                        Visit university <ArrowUpRight className="h-3.5 w-3.5" aria-hidden="true" />
                      </Link>
                    ) : null}
                  </div>
                  {universityQuery.isPending ? (
                    <p className="mb-0 mt-2 text-sm text-slate-500" role="status">Loading university relationship…</p>
                  ) : university ? (
                    <dl className="mb-0 mt-3 grid gap-3 sm:grid-cols-4">
                      <div><dt className="text-xs text-slate-500">University</dt><dd className="m-0 mt-1 text-sm font-medium text-slate-800">{university.name}</dd></div>
                      <div><dt className="text-xs text-slate-500">Country</dt><dd className="m-0 mt-1 text-sm font-medium text-slate-800">{country?.name ?? university.country_iso ?? '—'}</dd></div>
                      <div><dt className="text-xs text-slate-500">Partner</dt><dd className="m-0 mt-1 text-sm font-medium text-slate-800">{university.created_by_enterprise_name || (university.is_asterconsult ? 'Asterconsult' : partner) || '—'}</dd></div>
                      <div><dt className="text-xs text-slate-500">Enterprise ID</dt><dd className="m-0 mt-1 break-all font-mono text-xs text-slate-700">{university.created_by_enterprise_id || '—'}</dd></div>
                    </dl>
                  ) : (
                    <p className="mb-0 mt-2 text-sm text-slate-500">{universityQuery.isError ? 'University details are unavailable.' : `University ID: ${universityId || '—'}`}</p>
                  )}
                </section>
              )}
            />
          </>
        )}
      </div>
    </main>
  );
}