import { useCallback, useEffect, useRef, useState } from 'react';
import type { ApiError, Result } from '@/lib/result';

// Discriminated union that models the exact states the UI must render. `empty`
// is intentionally NOT a state here — it is derived from `success` + an empty
// collection, keeping the async lifecycle orthogonal to domain shape.
export type AsyncState<T> =
  | { status: 'loading' }
  | { status: 'success'; data: T }
  | { status: 'error'; error: ApiError };

interface ReloadOptions {
  // Keep the last successful view on screen while refetching (used after a
  // mutation) instead of flashing a spinner.
  background?: boolean;
}

export interface AsyncQuery<T> {
  state: AsyncState<T>;
  reload: (options?: ReloadOptions) => Promise<void>;
}

// useAsyncQuery runs `fetcher` on mount and whenever `deps` change. The fetcher
// is held in a ref so `reload` is stable and always invokes the latest closure.
export function useAsyncQuery<T>(
  fetcher: () => Promise<Result<T>>,
  deps: unknown[],
): AsyncQuery<T> {
  const [state, setState] = useState<AsyncState<T>>({ status: 'loading' });
  const fetcherRef = useRef(fetcher);
  fetcherRef.current = fetcher;

  const reload = useCallback(async (options?: ReloadOptions) => {
    if (!options?.background) setState({ status: 'loading' });
    const result = await fetcherRef.current();
    setState(
      result.ok
        ? { status: 'success', data: result.data }
        : { status: 'error', error: result.error },
    );
  }, []);

  useEffect(() => {
    void reload();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);

  return { state, reload };
}

export interface Mutation<Args extends unknown[], T> {
  mutate: (...args: Args) => Promise<Result<T>>;
  pending: boolean;
  error: ApiError | null;
  reset: () => void;
}

// useMutation wraps a service call with pending + error tracking, returning the
// Result so callers can branch on success without try/catch.
export function useMutation<Args extends unknown[], T>(
  mutator: (...args: Args) => Promise<Result<T>>,
): Mutation<Args, T> {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const mutatorRef = useRef(mutator);
  mutatorRef.current = mutator;

  const mutate = useCallback(async (...args: Args): Promise<Result<T>> => {
    setPending(true);
    setError(null);
    const result = await mutatorRef.current(...args);
    if (!result.ok) setError(result.error);
    setPending(false);
    return result;
  }, []);

  const reset = useCallback(() => setError(null), []);

  return { mutate, pending, error, reset };
}
