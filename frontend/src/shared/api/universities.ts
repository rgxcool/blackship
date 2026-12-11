import { filterUniversities, getUniversityById } from '@/client/university';
import type {
  FilterUniversityResponse,
  UniversityResponse,
  UniversitySummaryResponse,
} from '@/client/university';
import { apiFetch } from '@/shared/api/client';
import { universityClient } from '@/shared/api/hey-api-client';
import { toUniversityFilterQuery } from '@/shared/api/university-mappers';

export type UniversitySummary = UniversitySummaryResponse;
export type UniversityRecord = UniversityResponse;
export type UniversityListResponse = FilterUniversityResponse;

function universityRequestHeaders() {
  const enterpriseID = import.meta.env.VITE_ENTERPRISE_ID?.trim() ?? '';
  if (enterpriseID.length > 16) {
    throw new Error('VITE_ENTERPRISE_ID must be 16 characters or fewer.');
  }
  return { 'X-Enterprise-ID': enterpriseID };
}

export interface UniversityPage {
  items: UniversitySummary[];
  total: number;
  page: number;
  pageSize: number;
}

/** One server-side page of universities. Search and partner filters run in the API. */
export async function fetchUniversityPage(
  options: { page: number; pageSize: number; q?: string; search?: string; partner?: string; isAsterconsult?: boolean },
  signal?: AbortSignal,
): Promise<UniversityPage> {
  const { data } = await filterUniversities({
    client: universityClient,
    headers: universityRequestHeaders(),
    query: toUniversityFilterQuery(
      {
        q: options.q,
        search: options.search,
        partner: options.partner,
        isAsterconsult: options.isAsterconsult,
      },
      options.page,
      options.pageSize,
    ),
    signal,
    throwOnError: true,
  });
  return {
    items: data.items ?? [],
    total: data.total,
    page: data.page,
    pageSize: data.page_size,
  };
}

/** Partner names for filter suggestions (small list, cached). */
export async function fetchUniversityPartners(signal?: AbortSignal): Promise<string[]> {
  const data = await apiFetch<{ items: string[] | null }>('/get-university-partners', { signal });
  return data.items ?? [];
}

export const universityPartnersQueryOptions = {
  queryKey: ['management-university-partners'] as const,
  queryFn: ({ signal }: { signal?: AbortSignal }) => fetchUniversityPartners(signal),
  staleTime: 10 * 60_000,
};

export async function fetchUniversityById(
  id: string,
  signal?: AbortSignal,
): Promise<UniversityRecord> {
  const { data } = await getUniversityById({
    client: universityClient,
    headers: universityRequestHeaders(),
    query: { id },
    signal,
    throwOnError: true,
  });
  return data;
}