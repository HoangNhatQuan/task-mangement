import { Button, EmptyState, ErrorState, LoadingState } from '@/shared/ui';
import type { Task } from '@/domain/task';
import type { AsyncState } from '@/lib/async-hooks';
import { TaskCard } from './task-card';
import styles from './task-list.module.css';

interface Props {
  state: AsyncState<Task[]>;
  filtersActive: boolean;
  onOpen: (id: string) => void;
  onRetry: () => void;
  onCreate: () => void;
}

export function TaskList({ state, filtersActive, onOpen, onRetry, onCreate }: Props) {
  if (state.status === 'loading') {
    return <LoadingState label="Loading tasks…" />;
  }

  if (state.status === 'error') {
    return (
      <ErrorState
        description={state.error.message}
        action={
          <Button variant="secondary" onClick={onRetry}>
            Try again
          </Button>
        }
      />
    );
  }

  const tasks = state.data;

  if (tasks.length === 0) {
    return filtersActive ? (
      <EmptyState
        title="No matching tasks"
        description="Try adjusting the filters or search term."
      />
    ) : (
      <EmptyState
        title="No tasks yet"
        description="Create your first task to get started."
        action={
          <Button variant="primary" onClick={onCreate}>
            New task
          </Button>
        }
      />
    );
  }

  return (
    <ul className={styles.grid}>
      {tasks.map((task) => (
        <li key={task.id}>
          <TaskCard task={task} onOpen={onOpen} />
        </li>
      ))}
    </ul>
  );
}
