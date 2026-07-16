import { Button } from '@/shared/ui';
import { allowedNextStatuses, isTerminal, STATUS_LABELS, type Status } from '@/domain/task';
import styles from './status-control.module.css';

interface Props {
  status: Status;
  pending: boolean;
  onChange: (next: Status) => void;
}

export function StatusControl({ status, pending, onChange }: Props) {
  if (isTerminal(status)) {
    return (
      <p className={styles.terminal}>
        This task is complete. Completed tasks can’t move back to an earlier status.
      </p>
    );
  }

  return (
    <div className={styles.row}>
      {allowedNextStatuses(status).map((next) => (
        <Button
          key={next}
          variant="primary"
          size="sm"
          loading={pending}
          onClick={() => onChange(next)}
        >
          Move to {STATUS_LABELS[next]}
        </Button>
      ))}
    </div>
  );
}
