import { useQuery } from '@tanstack/react-query';
import { getCountryByIso3 } from '@/shared/api/countries';

type CountryFlagStatus = 'loading' | 'unavailable' | 'ready';

type CountryFlagResult = {
  status: CountryFlagStatus;
  src: string | null;
  srcSet: string | null;
};

const countryDirectoryStaleTime = 24 * 60 * 60 * 1000;

export function useCountryFlag(code: string | null | undefined): CountryFlagResult {
  const normalizedCode = code?.trim().toUpperCase() ?? '';
  const isIso2 = /^[A-Z]{2}$/.test(normalizedCode);
  const isIso3 = /^[A-Z]{3}$/.test(normalizedCode);

  const countriesQuery = useQuery({
    queryKey: ['country-directory', normalizedCode],
    queryFn: ({ signal }) => getCountryByIso3(normalizedCode, signal),
    staleTime: countryDirectoryStaleTime,
    enabled: isIso3,
  });

  const iso2 = isIso2
    ? normalizedCode
    : isIso3
      ? countriesQuery.data?.iso2
      : undefined;
  const normalizedIso2 = iso2?.trim().toLowerCase();

  if (normalizedIso2 && /^[a-z]{2}$/.test(normalizedIso2)) {
    return {
      status: 'ready',
      src: `https://flagcdn.com/w40/${normalizedIso2}.png`,
      srcSet: `https://flagcdn.com/w80/${normalizedIso2}.png 2x`,
    };
  }

  if (isIso3 && countriesQuery.isPending) {
    return { status: 'loading', src: null, srcSet: null };
  }

  return { status: 'unavailable', src: null, srcSet: null };
}