// Client mirror of the backend domain. The server is authoritative — this
// exists for instant UX (client-side validation, showing only legal status
// transitions). Keep the rules here in sync with backend/internal/domain.

export const STATUSES = ['todo', 'in_progress', 'done'] as const;
export type Status = (typeof STATUSES)[number];

export const PRIORITIES = ['low', 'medium', 'high'] as const;
export type Priority = (typeof PRIORITIES)[number];

export interface Task {
  id: string;
  title: string;
  description: string;
  status: Status;
  priority: Priority;
  createdAt: string;
  updatedAt: string;
}

export const STATUS_LABELS: Record<Status, string> = {
  todo: 'Todo',
  in_progress: 'In Progress',
  done: 'Done',
};

export const PRIORITY_LABELS: Record<Priority, string> = {
  low: 'Low',
  medium: 'Medium',
  high: 'High',
};

// Single source of truth for the lifecycle: forward-only, one step at a time.
const FORWARD_FLOW: Record<Status, Status[]> = {
  todo: ['in_progress'],
  in_progress: ['done'],
  done: [],
};

export function allowedNextStatuses(current: Status): Status[] {
  return FORWARD_FLOW[current];
}

export function canTransition(from: Status, to: Status): boolean {
  return FORWARD_FLOW[from].includes(to);
}

export function isTerminal(status: Status): boolean {
  return FORWARD_FLOW[status].length === 0;
}

export const TITLE_MAX_LENGTH = 200;
export const DESCRIPTION_MAX_LENGTH = 2000;

export interface TaskFormValues {
  title: string;
  description: string;
  priority: Priority;
}

export type TaskFormErrors = Partial<Record<keyof TaskFormValues, string>>;

export function validateTaskForm(values: TaskFormValues): TaskFormErrors {
  const errors: TaskFormErrors = {};

  const title = values.title.trim();
  if (!title) {
    errors.title = 'Title is required.';
  } else if (title.length > TITLE_MAX_LENGTH) {
    errors.title = `Title must be at most ${TITLE_MAX_LENGTH} characters.`;
  }

  if (values.description.trim().length > DESCRIPTION_MAX_LENGTH) {
    errors.description = `Description must be at most ${DESCRIPTION_MAX_LENGTH} characters.`;
  }

  if (!PRIORITIES.includes(values.priority)) {
    errors.priority = 'Choose a valid priority.';
  }

  return errors;
}

export function hasErrors(errors: TaskFormErrors): boolean {
  return Object.keys(errors).length > 0;
}
