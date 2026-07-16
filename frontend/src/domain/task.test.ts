import { describe, expect, it } from 'vitest';
import {
  allowedNextStatuses,
  canTransition,
  hasErrors,
  isTerminal,
  validateTaskForm,
} from './task';

describe('status transitions (client mirror)', () => {
  it('allows only single-step forward moves', () => {
    expect(canTransition('todo', 'in_progress')).toBe(true);
    expect(canTransition('in_progress', 'done')).toBe(true);
  });

  it('forbids skipping and regressing', () => {
    expect(canTransition('todo', 'done')).toBe(false);
    expect(canTransition('in_progress', 'todo')).toBe(false);
    expect(canTransition('done', 'in_progress')).toBe(false);
    expect(canTransition('todo', 'todo')).toBe(false);
  });

  it('reports done as terminal with no next options', () => {
    expect(isTerminal('done')).toBe(true);
    expect(allowedNextStatuses('done')).toHaveLength(0);
    expect(allowedNextStatuses('todo')).toEqual(['in_progress']);
  });
});

describe('validateTaskForm', () => {
  it('requires a non-blank title', () => {
    const errors = validateTaskForm({ title: '   ', description: '', priority: 'medium' });
    expect(errors.title).toBeTruthy();
    expect(hasErrors(errors)).toBe(true);
  });

  it('passes a valid form', () => {
    const errors = validateTaskForm({ title: 'Ship it', description: '', priority: 'high' });
    expect(hasErrors(errors)).toBe(false);
  });

  it('rejects an overlong title', () => {
    const errors = validateTaskForm({ title: 'a'.repeat(201), description: '', priority: 'low' });
    expect(errors.title).toBeTruthy();
  });
});
