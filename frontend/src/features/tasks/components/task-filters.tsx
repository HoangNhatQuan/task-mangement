import { Select, TextInput } from '@/shared/ui';
import {
  PRIORITIES,
  PRIORITY_LABELS,
  STATUSES,
  STATUS_LABELS,
  type Priority,
  type Status,
} from '@/domain/task';
import styles from './task-filters.module.css';

interface Props {
  status: Status | '';
  priority: Priority | '';
  search: string;
  onStatusChange: (value: Status | '') => void;
  onPriorityChange: (value: Priority | '') => void;
  onSearchChange: (value: string) => void;
}

export function TaskFilters({
  status,
  priority,
  search,
  onStatusChange,
  onPriorityChange,
  onSearchChange,
}: Props) {
  return (
    <div className={styles.filters}>
      <div className={`${styles.field} ${styles.searchField}`}>
        <label className={styles.label} htmlFor="filter-search">
          Search
        </label>
        <TextInput
          id="filter-search"
          type="search"
          placeholder="Search by title…"
          value={search}
          onChange={(event) => onSearchChange(event.target.value)}
        />
      </div>

      <div className={styles.field}>
        <label className={styles.label} htmlFor="filter-status">
          Status
        </label>
        <Select
          id="filter-status"
          value={status}
          onChange={(event) => onStatusChange(event.target.value as Status | '')}
        >
          <option value="">All statuses</option>
          {STATUSES.map((value) => (
            <option key={value} value={value}>
              {STATUS_LABELS[value]}
            </option>
          ))}
        </Select>
      </div>

      <div className={styles.field}>
        <label className={styles.label} htmlFor="filter-priority">
          Priority
        </label>
        <Select
          id="filter-priority"
          value={priority}
          onChange={(event) => onPriorityChange(event.target.value as Priority | '')}
        >
          <option value="">All priorities</option>
          {PRIORITIES.map((value) => (
            <option key={value} value={value}>
              {PRIORITY_LABELS[value]}
            </option>
          ))}
        </Select>
      </div>
    </div>
  );
}
