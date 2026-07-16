import { useEffect, useState } from 'react';

// Debounce a rapidly-changing value (e.g. a search box) so downstream effects
// like network fetches fire once the input settles rather than per keystroke.
export function useDebouncedValue<T>(value: T, delayMs: number): T {
  const [debounced, setDebounced] = useState(value);

  useEffect(() => {
    const id = setTimeout(() => setDebounced(value), delayMs);
    return () => clearTimeout(id);
  }, [value, delayMs]);

  return debounced;
}
