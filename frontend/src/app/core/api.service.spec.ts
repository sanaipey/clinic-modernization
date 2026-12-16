import { HttpErrorResponse, provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { firstValueFrom } from 'rxjs';

import { ApiService } from './api.service';
import { loadable, toApiError } from './loadable';

describe('ApiService', () => {
  let api: ApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] });
    api = TestBed.inject(ApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('requests a page of patients and unwraps the envelope', async () => {
    const result = firstValueFrom(api.listPatients(2, 10));
    const req = http.expectOne((r) => r.url === '/api/v1/patients');
    expect(req.request.method).toBe('GET');
    expect(req.request.params.get('page')).toBe('2');
    expect(req.request.params.get('page_size')).toBe('10');
    req.flush({ data: [{ id: 11 }], meta: { page: 2, page_size: 10, total_items: 30, total_pages: 3 } });
    const page = await result;
    expect(page.items.length).toBe(1);
    expect(page.meta.total_pages).toBe(3);
  });

  it('uses the correct URLs for patient, charts and visits', async () => {
    const p = firstValueFrom(api.getPatient(5));
    const c = firstValueFrom(api.getCharts(5));
    const v = firstValueFrom(api.getVisits(5));
    http.expectOne('/api/v1/patients/5').flush({ data: { id: 5 } });
    http.expectOne('/api/v1/patients/5/charts').flush({ data: [] });
    http.expectOne('/api/v1/patients/5/visits').flush({ data: [] });
    expect((await p).id).toBe(5);
    expect(await c).toEqual([]);
    expect(await v).toEqual([]);
  });

  it('calls summary and readiness endpoints', async () => {
    const s = firstValueFrom(api.summary());
    const r = firstValueFrom(api.readiness());
    http.expectOne('/api/v1/summary').flush({ data: { total_patients: 1000 } });
    http.expectOne('/ready').flush({ data: { status: 'ready', checks: { database: 'ok' } } });
    expect((await s).total_patients).toBe(1000);
    expect((await r).status).toBe('ready');
  });

  it('surfaces HTTP errors through loadable() as an error state', async () => {
    const states: string[] = [];
    const done = new Promise<void>((resolve) =>
      loadable(api.getPatient(99)).subscribe({ next: (s) => states.push(s.state), complete: resolve }),
    );
    http.expectOne('/api/v1/patients/99').flush(
      { error: { code: 'not_found', message: 'the requested record was not found' } },
      { status: 404, statusText: 'Not Found' },
    );
    await done;
    expect(states).toEqual(['loading', 'error']);
  });
});

describe('toApiError', () => {
  it('maps network failures, 404s and server errors to friendly messages', () => {
    expect(toApiError(new HttpErrorResponse({ status: 0 })).code).toBe('network');
    expect(toApiError(new HttpErrorResponse({ status: 404 })).message).toContain('not found');
    const e = toApiError(new HttpErrorResponse({ status: 500, error: { error: { code: 'internal_error', message: 'an internal error occurred' } } }));
    expect(e).toEqual({ status: 500, code: 'internal_error', message: 'an internal error occurred' });
    expect(toApiError(new Error('x')).code).toBe('unknown');
  });
});
