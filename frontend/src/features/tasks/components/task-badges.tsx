import { Badge, type Tone } from '@/shared/ui';
import { PRIORITY_LABELS, STATUS_LABELS, type Priority, type Status } from '@/domain/task';

const STATUS_TONE: Record<Status, Tone> = {
  todo: 'neutral',
  in_progress: 'info',
  done: 'success',
};

const PRIORITY_TONE: Record<Priority, Tone> = {
  low: 'neutral',
  medium: 'warn',
  high: 'danger',
};

export function StatusBadge({ status }: { status: Status }) {
  return <Badge tone={STATUS_TONE[status]}>{STATUS_LABELS[status]}</Badge>;
}

export function PriorityBadge({ priority }: { priority: Priority }) {
  return (
    <Badge tone={PRIORITY_TONE[priority]} dot>
      {PRIORITY_LABELS[priority]}
    </Badge>
  );
}
