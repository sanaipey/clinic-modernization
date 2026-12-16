import { HttpErrorResponse } from '@angular/common/http';
import { Observable, catchError, map, of, startWith } from 'rxjs';

/** A user-presentable API error. Never contains stack traces or raw server internals. */
export interface ApiError {
  status: number;
  code: string;
  message: string;
}

/** The three UI states every data panel must handle: loading, loaded, error. */
export type Loadable<T> =
  | { state: 'loading' }
  | { state: 'loaded'; data: T }
  | { state: 'error'; error: ApiError };

export const LOADING: Loadable<never> = { state: 'loading' };

export function toApiError(err: unknown): ApiError {
  if (err instanceof HttpErrorResponse) {
    if (err.status === 0) {
      return { status: 0, code: 'network', message: 'The Workbench API could not be reached. Check that the stack is running.' };
    }
    const body = err.error?.error;
    if (err.status === 404) {
      return { status: 404, code: body?.code ?? 'not_found', message: 'The requested record was not found.' };
    }
    return {
      status: err.status,
      code: body?.code ?? 'http_error',
      message: body?.message ?? `The server responded with status ${err.status}.`,
    };
  }
  return { status: -1, code: 'unknown', message: 'An unexpected error occurred.' };
}

/** Wraps an HTTP observable so it emits loading -> loaded | error, and never errors itself. */
export function loadable<T>(source: Observable<T>): Observable<Loadable<T>> {
  return source.pipe(
    map((data): Loadable<T> => ({ state: 'loaded', data })),
    startWith(LOADING as Loadable<T>),
    catchError((err) => of<Loadable<T>>({ state: 'error', error: toApiError(err) })),
  );
}
