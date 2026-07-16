import type { Task } from '@/domain/task';
import { useAsyncQuery } from '@/lib/async-hooks';
import { taskService, type TaskQuery } from '../api/task-service';

export function useTasks(query: TaskQuery) {
  return useAsyncQuery<Task[]>(
    () => taskService.list(query),
    [query.status, query.priority, query.q],
  );
}

export function useTask(id: string) {
  return useAsyncQuery<Task>(() => taskService.get(id), [id]);
}
