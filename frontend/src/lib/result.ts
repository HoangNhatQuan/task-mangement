// Result mirrors the backend error envelope. 'network' is client-only (the
// fetch itself failed); the rest map 1:1 to backend error codes.
export type ApiErrorCode =
  | 'validation'
  | 'not_found'
  | 'invalid_transition'
  | 'bad_request'
  | 'internal'
  | 'network';

export interface ApiError {
  code: ApiErrorCode;
  message: string;
  fields?: Record<string, string>;
}

export type Result<T> = { ok: true; data: T } | { ok: false; error: ApiError };
