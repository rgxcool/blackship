import type { ErrorModel } from '@/client/course';
import { countryClient } from '@/shared/api/hey-api-client';

export interface Country {
  id: number;
  name: string;
  iso2: string;
  iso3: string;
  currency: string;
  currency_name: string;
  currency_symbol: string;
}

interface CountriesResponse {
  success: boolean;
  data: Country[];
  pagination: {
    page: number;
    limit: number;
    total: number;
    totalPages: number;
    hasNext: boolean;
    hasPrev: boolean;
  };
}

type CountriesResponses = { 200: CountriesResponse };
type CountriesErrors = { default: ErrorModel };

async function getCountries(query: {
  page: number;
  limit: number;
  q?: string;
  iso2?: string;
  iso3?: string;
}, signal?: AbortSignal): Promise<CountriesResponse> {
  const { data } = await countryClient.get<CountriesResponses, CountriesErrors, true>({
    url: '/countries',
    query,
    signal,
    throwOnError: true,
  });
  return data;
}

export async function searchCountriesPage(
  search: string,
  page: number,
  limit = 10,
  signal?: AbortSignal,
): Promise<{ items: Country[]; hasNext: boolean; page: number }> {
  const searchTerm = search.trim();
  const query = {
    page,
    limit,
    ...(searchTerm ? { q: searchTerm } : {}),
    ...(/^[A-Za-z]{2}$/.test(searchTerm) ? { iso2: searchTerm.toUpperCase() } : {}),
    ...(/^[A-Za-z]{3}$/.test(searchTerm) ? { iso3: searchTerm.toUpperCase() } : {}),
  };
  const json = await getCountries(query, signal);
  if (!json.success || !Array.isArray(json.data)) {
    throw new Error('Invalid country response');
  }

  const items = json.data.filter((country) => country.name && country.iso3);
  return { items, hasNext: json.pagination?.hasNext ?? false, page };
}

export async function searchCountries(
  search: string,
  page = 1,
  limit = 10,
  signal?: AbortSignal,
): Promise<{ items: Country[]; hasNext: boolean }> {
  const { items, hasNext } = await searchCountriesPage(search, page, limit, signal);
  return { items, hasNext };
}

export async function fetchCountries(signal?: AbortSignal): Promise<Country[]> {
  const all: Country[] = [];
  let page = 1;
  const limit = 100;
  while (true) {
    const { items, hasNext } = await searchCountriesPage('', page, limit, signal);
    all.push(...items);
    if (!hasNext || items.length === 0) break;
    page += 1;
  }
  return all;
}

export async function getCountryByIso3(
  iso3: string,
  signal?: AbortSignal,
): Promise<Country | null> {
  const code = iso3.trim().toUpperCase();
  if (!/^[A-Z]{3}$/.test(code)) return null;

  const json = await getCountries({ iso3: code, page: 1, limit: 1 }, signal);
  const country = json.data.find((item) => item.iso3.toUpperCase() === code);
  return country?.name ? country : null;
}


