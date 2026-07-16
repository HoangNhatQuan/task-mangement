import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Task } from '@/domain/task';
import { TaskList } from './task-list';

function makeTask(overrides: Partial<Task> = {}): Task {
  return {
    id: '1',
    title: 'Write report',
    description: '',
    status: 'todo',
    priority: 'high',
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    ...overrides,
  };
}

const noop = () => {};

describe('TaskList', () => {
  it('renders the loading state', () => {
    render(
      <TaskList
        state={{ status: 'loading' }}
        filtersActive={false}
        onOpen={noop}
        onRetry={noop}
        onCreate={noop}
      />,
    );
    expect(screen.getByText(/loading tasks/i)).toBeInTheDocument();
  });

  it('renders the error state and retries on click', async () => {
    const onRetry = vi.fn();
    render(
      <TaskList
        state={{ status: 'error', error: { code: 'network', message: 'Could not reach the server.' } }}
        filtersActive={false}
        onOpen={noop}
        onRetry={onRetry}
        onCreate={noop}
      />,
    );
    expect(screen.getByText(/could not reach the server/i)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /try again/i }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it('renders the first-run empty state with a create action', async () => {
    const onCreate = vi.fn();
    render(
      <TaskList
        state={{ status: 'success', data: [] }}
        filtersActive={false}
        onOpen={noop}
        onRetry={noop}
        onCreate={onCreate}
      />,
    );
    expect(screen.getByText(/no tasks yet/i)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /new task/i }));
    expect(onCreate).toHaveBeenCalledTimes(1);
  });

  it('renders the filtered empty state', () => {
    render(
      <TaskList
        state={{ status: 'success', data: [] }}
        filtersActive
        onOpen={noop}
        onRetry={noop}
        onCreate={noop}
      />,
    );
    expect(screen.getByText(/no matching tasks/i)).toBeInTheDocument();
  });

  it('renders tasks on success', () => {
    render(
      <TaskList
        state={{ status: 'success', data: [makeTask(), makeTask({ id: '2', title: 'Review PR' })] }}
        filtersActive={false}
        onOpen={noop}
        onRetry={noop}
        onCreate={noop}
      />,
    );
    expect(screen.getByText('Write report')).toBeInTheDocument();
    expect(screen.getByText('Review PR')).toBeInTheDocument();
  });
});
