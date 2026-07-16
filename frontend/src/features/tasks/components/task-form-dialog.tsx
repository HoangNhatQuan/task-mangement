import { useEffect, useState, type FormEvent } from 'react';
import { Button, Dialog, Field, Select, Textarea, TextInput } from '@/shared/ui';
import {
  hasErrors,
  PRIORITIES,
  PRIORITY_LABELS,
  validateTaskForm,
  type Priority,
  type Task,
  type TaskFormErrors,
  type TaskFormValues,
} from '@/domain/task';
import type { ApiError, Result } from '@/lib/result';
import styles from './task-dialogs.module.css';

interface Props {
  open: boolean;
  mode: 'create' | 'edit';
  initial?: Task;
  pending: boolean;
  serverError: ApiError | null;
  onClose: () => void;
  onSubmit: (values: TaskFormValues) => Promise<Result<Task>>;
}

const EMPTY_VALUES: TaskFormValues = { title: '', description: '', priority: 'medium' };

export function TaskFormDialog({
  open,
  mode,
  initial,
  pending,
  serverError,
  onClose,
  onSubmit,
}: Props) {
  const [values, setValues] = useState<TaskFormValues>(EMPTY_VALUES);
  const [errors, setErrors] = useState<TaskFormErrors>({});

  useEffect(() => {
    if (!open) return;
    setValues(
      initial
        ? { title: initial.title, description: initial.description, priority: initial.priority }
        : EMPTY_VALUES,
    );
    setErrors({});
  }, [open, initial]);

  // Surface server-side field errors (e.g. a 422) on the matching inputs.
  useEffect(() => {
    if (serverError?.fields) setErrors(serverError.fields);
  }, [serverError]);

  const update = <K extends keyof TaskFormValues>(key: K, value: TaskFormValues[K]) =>
    setValues((prev) => ({ ...prev, [key]: value }));

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    const normalized: TaskFormValues = {
      title: values.title.trim(),
      description: values.description.trim(),
      priority: values.priority,
    };
    const clientErrors = validateTaskForm(normalized);
    if (hasErrors(clientErrors)) {
      setErrors(clientErrors);
      return;
    }
    await onSubmit(normalized);
  };

  const generalError = serverError && !serverError.fields ? serverError.message : null;

  return (
    <Dialog open={open} onClose={onClose} title={mode === 'create' ? 'New task' : 'Edit task'}>
      <form className={styles.form} onSubmit={handleSubmit} noValidate>
        {generalError && (
          <p className={styles.formError} role="alert">
            {generalError}
          </p>
        )}

        <Field label="Title" htmlFor="task-title" error={errors.title} required>
          <TextInput
            id="task-title"
            value={values.title}
            onChange={(event) => update('title', event.target.value)}
            invalid={Boolean(errors.title)}
            placeholder="e.g. Prepare release notes"
            autoFocus
          />
        </Field>

        <Field label="Description" htmlFor="task-description" error={errors.description} hint="Optional">
          <Textarea
            id="task-description"
            rows={4}
            value={values.description}
            onChange={(event) => update('description', event.target.value)}
            invalid={Boolean(errors.description)}
            placeholder="Add more detail…"
          />
        </Field>

        <Field label="Priority" htmlFor="task-priority" error={errors.priority}>
          <Select
            id="task-priority"
            value={values.priority}
            onChange={(event) => update('priority', event.target.value as Priority)}
          >
            {PRIORITIES.map((value) => (
              <option key={value} value={value}>
                {PRIORITY_LABELS[value]}
              </option>
            ))}
          </Select>
        </Field>

        <div className={styles.actions}>
          <Button type="button" variant="ghost" onClick={onClose} disabled={pending}>
            Cancel
          </Button>
          <Button type="submit" variant="primary" loading={pending}>
            {mode === 'create' ? 'Create task' : 'Save changes'}
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
