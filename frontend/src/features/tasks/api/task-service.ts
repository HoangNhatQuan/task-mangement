import type { Priority, Status, Task } from '@/domain/task';
import type { ApiError, Result } from '@/lib/result';

const BASE_URL = '/api';

interface Envelope<T> {
  data: T;
}

async function request<T>(path: string, init?: RequestInit): Promise<Result<T>> {
  try {
    const response = await fetch(`${BASE_URL}${path}`, {
      headers: { 'Content-Type': 'application/json' },
      ...init,
    });

    const raw = await response.text();
    const body = raw ? JSON.parse(raw) : null;

    if (!response.ok) {
      const error: ApiError = body?.error ?? {
        code: 'internal',
        message: `Request failed (${response.status}).`,
      };
      return { ok: false, error };
    }

    return { ok: true, data: (body as Envelope<T>).data };
  } catch {
    return {
      ok: false,
      error: {
        code: 'network',
        message: 'Could not reach the server. Check your connection and try again.',
      },
    };
  }
}

export interface TaskQuery {
  status?: Status | '';
  priority?: Priority | '';
  q?: string;
}

export interface CreateTaskPayload {
  title: string;
  description: string;
  priority: Priority;
}

export interface UpdateTaskPayload {
  title?: string;
  description?: string;
  priority?: Priority;
}

export const taskService = {
  list(query: TaskQuery): Promise<Result<Task[]>> {
    const params = new URLSearchParams();
    if (query.status) params.set('status', query.status);
    if (query.priority) params.set('priority', query.priority);
    if (query.q && query.q.trim()) params.set('q', query.q.trim());
    const qs = params.toString();
    return request<Task[]>(`/tasks${qs ? `?${qs}` : ''}`);
  },

  get(id: string): Promise<Result<Task>> {
    return request<Task>(`/tasks/${id}`);
  },

  create(payload: CreateTaskPayload): Promise<Result<Task>> {
    return request<Task>('/tasks', { method: 'POST', body: JSON.stringify(payload) });
  },

  update(id: string, payload: UpdateTaskPayload): Promise<Result<Task>> {
    return request<Task>(`/tasks/${id}`, { method: 'PATCH', body: JSON.stringify(payload) });
  },

  changeStatus(id: string, status: Status): Promise<Result<Task>> {
    return request<Task>(`/tasks/${id}/status`, {
      method: 'POST',
      body: JSON.stringify({ status }),
    });
  },
};
