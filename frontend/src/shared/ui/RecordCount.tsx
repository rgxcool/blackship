import { Badge } from '@/shared/ui/Badge';

/** Record total shown at the top right of a list page. */
export function RecordCount({ total }: { total: number }) {
  return (
    <Badge variant="outline">
      {total.toLocaleString()} {total === 1 ? 'record' : 'records'}
    </Badge>
  );
}