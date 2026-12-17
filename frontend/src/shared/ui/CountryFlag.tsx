import { useState } from 'react';
import { Globe } from 'lucide-react';
import { useCountryFlag } from '@/shared/api/country-flags';

export function CountryFlag({ code }: { code: string | null | undefined }) {
  const { status, src, srcSet } = useCountryFlag(code);
  const [failedSrc, setFailedSrc] = useState<string | null>(null);

  if (status === 'loading') {
    return <span aria-hidden="true" className="skeleton h-4 w-6 shrink-0 rounded" />;
  }

  if (status !== 'ready' || !src || !srcSet || failedSrc === src) {
    return (
      <span
        aria-hidden="true"
        className="grid h-4 w-6 shrink-0 place-items-center rounded bg-slate-100 text-slate-400"
      >
        <Globe className="h-3.5 w-3.5" />
      </span>
    );
  }

  return (
    <img
      src={src}
      srcSet={srcSet}
      alt=""
      width={24}
      height={16}
      loading="lazy"
      referrerPolicy="no-referrer"
      onError={() => setFailedSrc(src)}
      className="h-4 w-6 shrink-0 rounded object-cover"
    />
  );
}