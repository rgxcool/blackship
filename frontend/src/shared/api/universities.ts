import { filterUniversities, getUniversityById } from '@/client/university';
import type {
  FilterUniversityResponse,
  UniversityResponse,
  UniversitySummaryResponse,
} from '@/client/university';
import { universityClient } from '@/shared/api/hey-api-client';
import { toUniversityFilterQuery } from '@/shared/api/university-mappers';

export type UniversitySummary = UniversitySummaryResponse & { updated_at?: string };
export type UniversityRecord = UniversityResponse;
export type UniversityListResponse = FilterUniversityResponse;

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
    query: { id },
    signal,
    throwOnError: true,
  });
  return data;
}