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
  data: Array<Record<string, unknown>>;
  pagination: {
    page: number;
    limit: number;
    total: number;
    totalPages: number;

    hasNext: boolean;
    hasPrev: boolean;
  };
}

interface CountryByCodeResponse {
  success: boolean;
  data?: Record<string, unknown>;
}

const COUNTRY_API_URL =
  import.meta.env.VITE_COUNTRY_API_URL ?? 'https://country.dev.asterconsult.app';

const toCountry = (country: Record<string, unknown>): Country => ({
  id: Number(country.id),
  name: String(country.name ?? ''),
  iso2: String(country.iso2 ?? ''),
  iso3: String(country.iso3 ?? ''),
  currency: String(country.currency ?? ''),
  currency_name: String(country.currency_name ?? ''),
  currency_symbol: String(country.currency_symbol ?? ''),
});

export async function searchCountriesPage(
  search: string,
  page: number,
  limit = 10,
  signal?: AbortSignal,
): Promise<{ items: Country[]; hasNext: boolean; page: number }> {
  const query = search.trim();
  const isIso2 = /^[A-Za-z]{2}$/.test(query);
  const isIso3 = /^[A-Za-z]{3}$/.test(query);

  const url = new URL(
    query
      ? '/api/country/get-countries'
      : '/api/country/get-all-countries',
    COUNTRY_API_URL,
  );
  url.searchParams.set('limit', String(limit));
  url.searchParams.set('page', String(page));
  if (query) {
    url.searchParams.set('q', query);
    if (isIso2) {
      url.searchParams.set('iso2', query.toUpperCase());
    } else if (isIso3) {
      url.searchParams.set('iso3', query.toUpperCase());
    }
  }

  const res = await fetch(url.toString(), { signal });
  if (!res.ok) throw new Error(`Country request failed: ${res.status}`);
  const json = (await res.json()) as CountriesResponse;
  if (!json.success || !Array.isArray(json.data)) {
    throw new Error('Invalid country response');
  }

  const items = json.data.map(toCountry).filter((c) => c.name && c.iso3);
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

export async function fetchCountries(): Promise<Country[]> {
  const all: Country[] = [];
  let page = 1;
  const limit = 100;
  while (true) {
    const { items, hasNext } = await searchCountriesPage('', page, limit);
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

  const url = new URL('/api/country/get-country-by-code', COUNTRY_API_URL);
  url.searchParams.set('code', code);

  const res = await fetch(url.toString(), { signal });
  if (res.status === 404) return null;
  if (!res.ok) throw new Error(`Country request failed: ${res.status}`);
  const json = (await res.json()) as CountryByCodeResponse;
  if (!json.success || !json.data) return null;
  const country = toCountry(json.data);
  return country.name && country.iso3 ? country : null;
}


