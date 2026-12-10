import type { FilterUniversitiesData } from '@/client/university';

type UniversityFilters = {
  search?: string;
  q?: string;
  partner?: string;
  countryISO?: string;
  isAsterconsult?: boolean;
};

export function toUniversityFilterQuery(
  filters: UniversityFilters,
  page: number,
  pageSize: number,
): NonNullable<FilterUniversitiesData['query']> {
  return {
    page,
    page_size: pageSize,
    search: filters.search?.trim() || undefined,
    q: filters.q?.trim() || undefined,
    partner: filters.partner?.trim() || undefined,
    country_iso: filters.countryISO?.trim() || undefined,
    is_asterconsult: filters.isAsterconsult === undefined
      ? undefined
      : filters.isAsterconsult ? 'true' : 'false',
  };
}