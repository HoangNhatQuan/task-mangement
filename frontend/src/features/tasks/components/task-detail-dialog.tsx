import { Button, Dialog, ErrorState, LoadingState, useToast } from '@/shared/ui';
import { STATUS_LABELS, type Status, type Task } from '@/domain/task';
import { formatDate } from '@/lib/format';
import { useMutation } from '@/lib/async-hooks';
import { taskService } from '../api/task-service';
import { useTask } from '../hooks/use-task-queries';
import { PriorityBadge, StatusBadge } from './task-badges';
import { StatusControl } from './status-control';
import styles from './task-dialogs.module.css';

interface Props {
  taskId: string;
  onClose: () => void;
  onEdit: (task: Task) => void;
  onChanged: () => void;
}

export function TaskDetailDialog({ taskId, onClose, onEdit, onChanged }: Props) {
  const { state, reload } = useTask(taskId);
  const statusMutation = useMutation(taskService.changeStatus);
  const { notify } = useToast();

  const task = state.status === 'success' ? state.data : null;

  const handleStatusChange = async (next: Status) => {
    const result = await statusMutation.mutate(taskId, next);
    if (result.ok) {
      notify({ tone: 'success', message: `Moved to ${STATUS_LABELS[next]}` });
      await reload({ background: true });
      onChanged();
    } else {
      notify({ tone: 'danger', message: result.error.message });
    }
  };

  return (
    <Dialog
      open
      onClose={onClose}
      title={task ? task.title : 'Task details'}
      footer={
        task ? (
          <>
            <Button variant="ghost" onClick={onClose}>
              Close
            </Button>
            <Button variant="secondary" onClick={() => onEdit(task)}>
              Edit
            </Button>
          </>
        ) : undefined
      }
    >
      {state.status === 'loading' && <LoadingState label="Loading task…" />}

      {state.status === 'error' && (
        <ErrorState
          description={state.error.message}
          action={
            <Button variant="secondary" onClick={() => reload()}>
              Try again
            </Button>
          }
        />
      )}

      {task && (
        <div className={styles.detail}>
          <div className={styles.meta}>
            <StatusBadge status={task.status} />
            <PriorityBadge priority={task.priority} />
          </div>

          <section className={styles.section}>
            <h3 className={styles.sectionLabel}>Description</h3>
            {task.description ? (
              <p className={styles.description}>{task.description}</p>
            ) : (
              <p className={styles.muted}>No description.</p>
            )}
          </section>

          <section className={styles.section}>
            <h3 className={styles.sectionLabel}>Status</h3>
            <StatusControl
              status={task.status}
              pending={statusMutation.pending}
              onChange={handleStatusChange}
            />
          </section>

          <div className={styles.timestamps}>
            <span>Created {formatDate(task.createdAt)}</span>
            <span>Updated {formatDate(task.updatedAt)}</span>
          </div>
        </div>
      )}
    </Dialog>
  );
}
