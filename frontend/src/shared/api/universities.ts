import { filterUniversities, getUniversityById } from '@/client/university';
import type {
  FilterUniversitiesData,
  FilterUniversityResponse,
  UniversityResponse,
  UniversitySummaryResponse,
} from '@/client/university';
import { universityClient } from '@/shared/api/hey-api-client';
import { toUniversityFilterQuery } from '@/shared/api/university-mappers';

export type UniversitySummary = UniversitySummaryResponse & { updated_at?: string };
export type UniversityRecord = UniversityResponse;
export type UniversityListResponse = FilterUniversityResponse;

function universityHeaders(): FilterUniversitiesData['headers'] {
  const enterpriseId = import.meta.env.VITE_ENTERPRISE_ID?.trim() ?? '';
  if (enterpriseId.length > 16) {
    throw new Error('VITE_ENTERPRISE_ID must be 16 characters or fewer.');
  }
  return { 'X-Enterprise-ID': enterpriseId };
}

export async function fetchUniversities(
  signal?: AbortSignal,
  filters: { search?: string; countryISO?: string; isAsterconsult?: boolean } = {},
): Promise<UniversitySummary[]> {
  const pageSize = 100;
  const items: UniversitySummary[] = [];
  let page = 1;

  while (true) {
    const { data } = await filterUniversities({
      client: universityClient,
      headers: universityHeaders(),
      query: toUniversityFilterQuery(filters, page, pageSize),
      signal,
      throwOnError: true,
    });
    const pageItems = data.items ?? [];
    items.push(...pageItems);
    if (items.length >= data.total || pageItems.length < pageSize) break;
    page += 1;
  }

  return items;
}

export async function fetchUniversityById(
  id: string,
  signal?: AbortSignal,
): Promise<UniversityRecord> {
  const { data } = await getUniversityById({
    client: universityClient,
    headers: universityHeaders(),
    query: { id },
    signal,
    throwOnError: true,
  });
  return data;
}