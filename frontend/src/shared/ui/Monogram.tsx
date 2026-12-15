const FILLER = new Set(['university', 'of', 'the', 'college', 'institute', 'and', 'for', 'de', 'la', 'in']);

/** Initials that skip filler words, so "University of Edinburgh" reads "ED", not "UO". */
export function monogramFor(name: string): string {
  const words = name.split(/\s+/).filter(Boolean);
  const meaningful = words.filter((w) => !FILLER.has(w.toLowerCase()));
  const source = meaningful.length > 0 ? meaningful : words;
  const letters = source.slice(0, 2).map((w) => w[0]?.toUpperCase() ?? '');
  return letters.join('') || '?';
}

export function Monogram({ name }: { name: string }) {
  return (
    <span
      aria-hidden="true"
      className="grid h-9 w-9 shrink-0 place-items-center rounded-lg bg-brand-tint text-xs font-semibold text-brand"
    >
      {monogramFor(name)}
    </span>
  );
}