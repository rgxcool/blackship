import { Link, useNavigate } from '@tanstack/react-router';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeft, ArrowUpRight, BookOpen, SearchX } from 'lucide-react';
import {
  fetchCoursesByUniversity,
  fetchUniversityById,
  formatDateTime,
  getPartnerName,
  statusVariant,
  updateCourse,
  type UniversityRecord,
} from '@/shared/api';
import { Badge, RecordViewer, StatusSelect } from '@/shared/ui';
import { UniversityDelete, UniversityUpdate } from '@/pages/universities/ui/UniversityEditors';

type UniversityDetailPageProps = { id: string };

function universityPartner(university: UniversityRecord): string {
  const record = university as UniversityRecord & Record<string, unknown>;
  const details = university.details ?? {};
  return getPartnerName(details) || getPartnerName(record) || (university.is_asterconsult && !university.created_by_enterprise_id ? 'Asterconsult' : '');
}

function versionFor(record: unknown): string {
  if (!record || typeof record !== 'object') return '';
  const value = record as Record<string, unknown>;
  const version = value.updated_version ?? value.updatedVersion;
  return version === undefined || version === null || version === '' ? '' : String(version);
}

function universityErrorMessage(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (!error || typeof error !== 'object') return 'The API returned no university record.';

  const apiError = error as { code?: unknown; message?: unknown };
  if (apiError.code === 'UNIVERSITY_NOT_FOUND') {
    return 'University not found or no longer available in the directory.';
  }
  return typeof apiError.message === 'string' ? apiError.message : 'The API returned no university record.';
}

export function UniversityDetailPage({ id }: UniversityDetailPageProps) {
  const universityQuery = useQuery({
    queryKey: ['management-university', id],
    queryFn: ({ signal }) => fetchUniversityById(id, signal),
    enabled: Boolean(id),
  });
  const university = universityQuery.data;
  const navigate = useNavigate();
  const coursesQuery = useQuery({
    queryKey: ['management-university-courses', id, university?.name],
    queryFn: ({ signal }) => fetchCoursesByUniversity(university?.name ?? '', id, signal),
    enabled: Boolean(university?.name && id),
  });

  const countryLabel = university?.country_name || university?.country_iso;
  const partner = university ? universityPartner(university) : '';
  const universityVersion = versionFor(university);

  return (
    <main className="min-h-[calc(100vh-7rem)] bg-slate-50 px-4 py-8 sm:px-6 lg:py-10">
      <div className="mx-auto max-w-7xl space-y-6">
        <Link to="/universities" className="inline-flex items-center gap-2 text-sm font-medium text-slate-600 no-underline hover:text-indigo-700">
          <ArrowLeft className="h-4 w-4" aria-hidden="true" /> Back to universities
        </Link>

        {universityQuery.isPending ? (
          <div className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center text-sm text-slate-500" role="status">Loading university details…</div>
        ) : universityQuery.isError || !university ? (
          <div className="rounded-xl border border-red-200 bg-white px-6 py-12 text-center" role="alert">
            <h1 className="m-0 text-lg font-semibold text-slate-900">Unable to load university</h1>
            <p className="mb-0 mt-2 text-sm text-slate-500">{universityErrorMessage(universityQuery.error)}</p>
          </div>
        ) : (
          <>
            <header className="flex flex-wrap items-start justify-between gap-4">
              <div>
                <p className="mb-2 text-xs font-semibold tracking-wide text-indigo-600">University details</p>
                <h1 className="m-0 text-2xl font-semibold tracking-tight text-slate-900 sm:text-3xl">{university.name}</h1>
                <p className="mb-0 mt-2 text-sm text-slate-500">{university.slug} · {countryLabel}</p>
              </div>
              <div className="flex flex-wrap gap-2">
                <Badge variant={statusVariant(university.status)}>{university.status || 'Unknown'}</Badge>
                {partner ? <Badge variant="primary" dotColor="#6d28d9">{partner}</Badge> : null}
                {universityVersion ? <Badge variant="outline">v{universityVersion}</Badge> : null}
                <Badge variant="outline">Updated {formatDateTime(university.updated_at)}</Badge>
              </div>
            </header>

            <RecordViewer
              record={university}
              simpleContent={(
                <section className="rounded-lg border border-indigo-100 bg-indigo-50/50 p-4" aria-label="Directory highlights">
                  <h3 className="m-0 text-xs font-semibold tracking-wide text-indigo-800">Directory highlights</h3>
                  <dl className="mb-0 mt-3 grid gap-3 sm:grid-cols-4">
                    <div><dt className="text-xs text-slate-500">Country</dt><dd className="m-0 mt-1 text-sm font-medium text-slate-800">{countryLabel || '—'}</dd></div>
                    <div><dt className="text-xs text-slate-500">Partner</dt><dd className="m-0 mt-1 text-sm font-medium text-slate-800">{partner || '—'}</dd></div>
                    <div><dt className="text-xs text-slate-500">Version</dt><dd className="m-0 mt-1 text-sm font-medium text-slate-800">{universityVersion ? `v${universityVersion}` : '—'}</dd></div>
                    <div><dt className="text-xs text-slate-500">Updated at</dt><dd className="m-0 mt-1 text-sm font-medium text-slate-800">{formatDateTime(university.updated_at)}</dd></div>
                  </dl>
                </section>
              )}
            />

            <section className="grid items-start gap-6 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5 lg:grid-cols-2" aria-label="Manage university">
              <div className="min-w-0">
                <h2 className="m-0 mb-3 text-sm font-semibold text-slate-900">Update university</h2>
                <UniversityUpdate university={university} />
              </div>
              <div className="min-w-0">
                <h2 className="m-0 mb-3 text-sm font-semibold text-slate-900">Delete university</h2>
                <UniversityDelete university={university} onDeleted={() => void navigate({ to: '/universities' })} />
              </div>
            </section>

            <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm" aria-label="Associated courses">
              <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 px-4 py-4 sm:px-5">
                <div className="flex items-center gap-3">
                  <span className="grid h-9 w-9 place-items-center rounded-lg bg-indigo-50 text-indigo-600"><BookOpen className="h-4 w-4" aria-hidden="true" /></span>
                  <div>
                    <h2 className="m-0 text-sm font-semibold text-slate-900">Associated courses</h2>
                    <p className="m-0 mt-1 text-xs text-slate-500">Courses connected to this university record.</p>
                  </div>
                </div>
                {!coursesQuery.isLoading && <Badge variant="outline">{coursesQuery.data?.length ?? 0} courses</Badge>}
              </div>

              {coursesQuery.isLoading ? (
                <div className="px-5 py-10 text-center text-sm text-slate-500" role="status">Loading associated courses…</div>
              ) : coursesQuery.isError ? (
                <div className="px-5 py-10 text-center text-sm text-red-700" role="alert">{coursesQuery.error instanceof Error ? coursesQuery.error.message : 'Associated courses could not be loaded.'}</div>
              ) : coursesQuery.data?.length ? (
                <div className="max-h-[70vh] overflow-auto">
                  <table className="w-full min-w-[900px] border-collapse text-left text-sm">
                    <thead className="bg-slate-50 text-xs font-semibold tracking-wide text-slate-600">
                      <tr>
                        <th className="sticky top-0 z-10 bg-slate-50 px-5 py-3">Course</th>
                        <th className="sticky top-0 z-10 bg-slate-50 px-4 py-3">Course ID</th>
                        <th className="sticky top-0 z-10 bg-slate-50 px-4 py-3">Type / category</th>
                        <th className="sticky top-0 z-10 bg-slate-50 px-4 py-3">Partner</th>
                        <th className="sticky top-0 z-10 bg-slate-50 px-4 py-3">Version</th>
                        <th className="sticky top-0 z-10 bg-slate-50 px-4 py-3">Updated at</th>
                        <th className="sticky top-0 z-10 bg-slate-50 px-4 py-3">Status</th>
                        <th className="sticky top-0 z-10 bg-slate-50 px-5 py-3 text-right">Action</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                      {coursesQuery.data.map((course) => {
                        const partnerName = getPartnerName(course.course_metadata);
                        const version = versionFor(course);
                        return (
                          <tr className="hover:bg-slate-50/80" key={course.id}>
                            <td className="px-5 py-2 align-middle font-semibold text-slate-900">{course.title || 'Untitled course'}</td>
                            <td className="px-4 py-2 align-middle text-xs text-slate-500">{course.id}</td>
                            <td className="px-4 py-2 align-middle text-slate-600">{course.level || course.degree || course.stream || '—'}</td>
                            <td className="px-4 py-2 align-middle">{partnerName ? <Badge variant="primary" dotColor="#6d28d9">{partnerName}</Badge> : <span className="text-slate-400">—</span>}</td>
                            <td className="px-4 py-2 align-middle">{version ? <Badge variant="outline">v{version}</Badge> : <span className="text-slate-400">—</span>}</td>
                            <td className="whitespace-nowrap px-4 py-2 align-middle tabular-nums text-slate-600">{formatDateTime(course.updated_at)}</td>
                            <td className="px-4 py-2 align-middle"><StatusSelect status={course.status} recordName={course.title || 'course'} onSave={(status) => updateCourse(course.id, { status }, course.created_by_enterprise_id)} /></td>
                            <td className="px-5 py-2 text-right align-middle">
                              <Link to="/courses/$id" params={{ id: course.id }} className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 px-3 py-2 text-xs font-semibold text-slate-700 no-underline hover:border-indigo-200 hover:bg-indigo-50 hover:text-indigo-700">
                                View details <ArrowUpRight className="h-3.5 w-3.5" aria-hidden="true" />
                              </Link>
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              ) : (
                <div className="px-5 py-12 text-center">
                  <SearchX className="mx-auto h-7 w-7 text-slate-300" aria-hidden="true" />
                  <p className="mb-0 mt-3 text-sm font-medium text-slate-700">No associated courses found</p>
                  <p className="m-0 mt-1 text-xs text-slate-500">The Courses API returned no records for this university.</p>
                </div>
              )}
            </section>
          </>
        )}
      </div>
    </main>
  );
}
