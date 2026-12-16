import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { ApiEnvelope, Chart, Page, PageMeta, Patient, PatientSummary, Readiness, Summary, Visit } from './models';

/**
 * Read-only client for the Workbench API. All URLs are relative: in Docker,
 * nginx proxies /api and /ready to the Go service (same origin, no CORS).
 */
@Injectable({ providedIn: 'root' })
export class ApiService {
  private readonly http = inject(HttpClient);
  private readonly base = '/api/v1';

  readiness(): Observable<Readiness> {
    return this.http.get<ApiEnvelope<Readiness>>('/ready').pipe(map((r) => r.data));
  }

  summary(): Observable<Summary> {
    return this.http.get<ApiEnvelope<Summary>>(`${this.base}/summary`).pipe(map((r) => r.data));
  }

  listPatients(page: number, pageSize: number): Observable<Page<PatientSummary>> {
    const params = new HttpParams().set('page', page).set('page_size', pageSize);
    return this.http
      .get<ApiEnvelope<PatientSummary[], PageMeta>>(`${this.base}/patients`, { params })
      .pipe(map((r) => ({ items: r.data, meta: r.meta as PageMeta })));
  }

  getPatient(id: number): Observable<Patient> {
    return this.http.get<ApiEnvelope<Patient>>(`${this.base}/patients/${encodeURIComponent(id)}`).pipe(map((r) => r.data));
  }

  getCharts(id: number): Observable<Chart[]> {
    return this.http.get<ApiEnvelope<Chart[]>>(`${this.base}/patients/${encodeURIComponent(id)}/charts`).pipe(map((r) => r.data));
  }

  getVisits(id: number): Observable<Visit[]> {
    return this.http.get<ApiEnvelope<Visit[]>>(`${this.base}/patients/${encodeURIComponent(id)}/visits`).pipe(map((r) => r.data));
  }
}
