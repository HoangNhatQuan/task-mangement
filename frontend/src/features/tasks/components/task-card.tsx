import { formatDate } from '@/lib/format';
import type { Task } from '@/domain/task';
import { PriorityBadge, StatusBadge } from './task-badges';
import styles from './task-card.module.css';

interface Props {
  task: Task;
  onOpen: (id: string) => void;
}

export function TaskCard({ task, onOpen }: Props) {
  return (
    <button type="button" className={styles.card} onClick={() => onOpen(task.id)}>
      <div className={styles.header}>
        <h3 className={styles.title}>{task.title}</h3>
        <PriorityBadge priority={task.priority} />
      </div>
      {task.description && <p className={styles.description}>{task.description}</p>}
      <div className={styles.footer}>
        <StatusBadge status={task.status} />
        <time className={styles.time} dateTime={task.updatedAt}>
          {formatDate(task.updatedAt)}
        </time>
      </div>
    </button>
  );
}
