import { useState } from 'react';
import { Button, useToast } from '@/shared/ui';
import { useDebouncedValue } from '@/lib/use-debounced-value';
import { useMutation } from '@/lib/async-hooks';
import type { Result } from '@/lib/result';
import type { Priority, Status, Task, TaskFormValues } from '@/domain/task';
import { taskService, type TaskQuery } from '../api/task-service';
import { useTasks } from '../hooks/use-task-queries';
import { TaskFilters } from './task-filters';
import { TaskList } from './task-list';
import { TaskFormDialog } from './task-form-dialog';
import { TaskDetailDialog } from './task-detail-dialog';
import styles from './task-board-page.module.css';

type FormState = { mode: 'create' } | { mode: 'edit'; task: Task };

export function TaskBoardPage() {
  const [status, setStatus] = useState<Status | ''>('');
  const [priority, setPriority] = useState<Priority | ''>('');
  const [search, setSearch] = useState('');
  const debouncedSearch = useDebouncedValue(search, 300);

  const query: TaskQuery = { status, priority, q: debouncedSearch };
  const { state, reload } = useTasks(query);

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [form, setForm] = useState<FormState | null>(null);

  const createMutation = useMutation(taskService.create);
  const updateMutation = useMutation(taskService.update);
  const activeMutation = form?.mode === 'edit' ? updateMutation : createMutation;
  const { notify } = useToast();

  const filtersActive = Boolean(status || priority || debouncedSearch.trim());

  const openCreate = () => {
    createMutation.reset();
    setForm({ mode: 'create' });
  };

  const handleFormSubmit = async (values: TaskFormValues): Promise<Result<Task>> => {
    const isEdit = form?.mode === 'edit';
    const payload = {
      title: values.title,
      description: values.description,
      priority: values.priority,
    };
    const result =
      form?.mode === 'edit'
        ? await updateMutation.mutate(form.task.id, payload)
        : await createMutation.mutate(payload);

    if (result.ok) {
      notify({ tone: 'success', message: isEdit ? 'Task updated' : 'Task created' });
      await reload({ background: true });
      setForm(null);
    }
    return result;
  };

  return (
    <div className={styles.page}>
      <div className={styles.container}>
        <header className={styles.header}>
          <div className={styles.headline}>
            <h1 className={styles.title}>Task Manager</h1>
            <p className={styles.subtitle}>
              Create, track, and move tasks through their lifecycle.
            </p>
          </div>
          <Button variant="primary" onClick={openCreate}>
            New task
          </Button>
        </header>

        <TaskFilters
          status={status}
          priority={priority}
          search={search}
          onStatusChange={setStatus}
          onPriorityChange={setPriority}
          onSearchChange={setSearch}
        />

        <TaskList
          state={state}
          filtersActive={filtersActive}
          onOpen={setSelectedId}
          onRetry={() => reload()}
          onCreate={openCreate}
        />
      </div>

      {selectedId && (
        <TaskDetailDialog
          taskId={selectedId}
          onClose={() => setSelectedId(null)}
          onEdit={(task) => {
            setSelectedId(null);
            updateMutation.reset();
            setForm({ mode: 'edit', task });
          }}
          onChanged={() => reload({ background: true })}
        />
      )}

      {form && (
        <TaskFormDialog
          open
          mode={form.mode}
          initial={form.mode === 'edit' ? form.task : undefined}
          pending={activeMutation.pending}
          serverError={activeMutation.error}
          onClose={() => {
            setForm(null);
            createMutation.reset();
            updateMutation.reset();
          }}
          onSubmit={handleFormSubmit}
        />
      )}
    </div>
  );
}
