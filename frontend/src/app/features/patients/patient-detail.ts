import { Component, inject, input, numberAttribute, signal } from '@angular/core';
import { toObservable, toSignal } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { Observable, combineLatest, of, switchMap } from 'rxjs';

import { ApiService } from '../../core/api.service';
import { LOADING, Loadable, loadable } from '../../core/loadable';
import { Chart, Patient, Visit } from '../../core/models';
import { ageInYears, formatDate, humanize } from '../../shared/format';
import { LocationPath } from '../../shared/location-path';
import { StatusBadge } from '../../shared/status-badge';

/**
 * Patient record: demographics, identifiers, physical chart retrieval and
 * visit history. The three panels load independently, so one failing panel
 * does not hide the others.
 */
@Component({
  selector: 'cw-patient-detail',
  imports: [RouterLink, StatusBadge, LocationPath],
  template: `
    <p class="back-link"><a routerLink="/patients">← Patient directory</a></p>

    @switch (patient().state) {
      @case ('loading') {
        <p class="state state--loading" role="status">Loading patient record…</p>
      }
      @case ('error') {
        <div class="state state--error" role="alert">
          <h1>{{ notFound() ? 'Patient not found' : 'Patient record unavailable' }}</h1>
          <p>{{ patientError() }}</p>
          @if (!notFound()) {
            <button type="button" class="button" (click)="retry()">Retry</button>
          }
        </div>
      }
      @case ('loaded') {
        @if (patientData(); as p) {
          <header class="page-header page-header--record">
            <div>
              <h1>{{ p.first_name }} {{ p.last_name }}</h1>
              <p class="page-header__lead">
                Legacy patient ID <strong class="mono" data-testid="legacy-id">{{ p.legacy_patient_id }}</strong>
                · Chart number <strong class="mono" data-testid="chart-number">{{ p.active_chart_number ?? 'none' }}</strong>
              </p>
            </div>
            <cw-status-badge [status]="p.status" />
          </header>

          @if (p.status === 'needs_review') {
            <div class="notice notice--warn" role="note">
              <strong>Record requires review:</strong> {{ p.review_reason }}
            </div>
          }

          <div class="detail-grid">
            <section class="panel" aria-labelledby="demo-heading">
              <h2 id="demo-heading" class="section-title">Demographics (synthetic)</h2>
              <dl class="field-list">
                <div><dt>Sex</dt><dd>{{ human(p.sex) }}</dd></div>
                <div><dt>Date of birth</dt><dd>{{ fmtDate(p.date_of_birth) }} {{ ageLabel(p) }}</dd></div>
                <div><dt>Phone</dt><dd class="mono">{{ p.phone_number ?? 'Not recorded' }}</dd></div>
                <div><dt>National ID reference</dt><dd class="mono">{{ p.national_id_ref ?? 'Not recorded' }}</dd></div>
                <div><dt>Registered</dt><dd>{{ fmtDate(p.registration_date) }}</dd></div>
                <div><dt>Last visit</dt><dd data-testid="last-visit">{{ fmtDate(p.last_visit_date) }}</dd></div>
              </dl>
            </section>

            <section class="panel" aria-labelledby="hist-heading">
              <h2 id="hist-heading" class="section-title">Historical identifiers</h2>
              @if (p.historical_identifiers.length === 0) {
                <p class="muted">No previous identifiers recorded.</p>
              } @else {
                <ul class="plain-list">
                  @for (h of p.historical_identifiers; track h.value) {
                    <li>
                      <span class="mono">{{ h.value }}</span>
                      <span class="muted">({{ human(h.type) }}{{ h.valid_to ? ', until ' + fmtDate(h.valid_to) : '' }})</span>
                      @if (h.note) {
                        <div class="muted small">{{ h.note }}</div>
                      }
                    </li>
                  }
                </ul>
              }
            </section>
          </div>
        }
      }
    }

    @if (patient().state === 'loaded') {
      <section class="panel" aria-labelledby="charts-heading">
        <h2 id="charts-heading" class="section-title">Physical chart retrieval</h2>
        @switch (charts().state) {
          @case ('loading') {
            <p class="state state--loading" role="status">Loading chart locations…</p>
          }
          @case ('error') {
            <p class="state state--error" role="alert">Chart locations could not be loaded. {{ errorOf(charts()) }}</p>
          }
          @case ('loaded') {
            @if (chartsData().length === 0) {
              <p class="state state--empty">No physical chart is recorded for this patient.</p>
            }
            @for (c of chartsData(); track c.id) {
              <div class="chart-block">
                <h3 class="chart-block__title">
                  Chart <span class="mono">{{ c.legacy_chart_number }}</span>
                  <cw-status-badge [status]="c.status" />
                  <span class="muted small">{{ c.volumes.length }} {{ c.volumes.length === 1 ? 'volume' : 'volumes' }}</span>
                </h3>
                <ul class="volume-list">
                  @for (v of c.volumes; track v.id) {
                    <li class="volume">
                      <span class="volume__label">Volume {{ v.volume_number }}</span>
                      <cw-location-path [location]="v.location" />
                      <cw-status-badge [status]="v.status" />
                    </li>
                  }
                </ul>
              </div>
            }
          }
        }
      </section>

      <section class="panel" aria-labelledby="visits-heading">
        <h2 id="visits-heading" class="section-title">Visit history</h2>
        @switch (visits().state) {
          @case ('loading') {
            <p class="state state--loading" role="status">Loading visits…</p>
          }
          @case ('error') {
            <p class="state state--error" role="alert">Visit history could not be loaded. {{ errorOf(visits()) }}</p>
          }
          @case ('loaded') {
            @if (visitsData().length === 0) {
              <p class="state state--empty" data-testid="no-visits">No visits recorded for this patient.</p>
            } @else {
              <div class="table-wrap">
                <table class="data-table">
                  <caption class="visually-hidden">Visits, newest first</caption>
                  <thead>
                    <tr><th scope="col">Date</th><th scope="col">Status</th><th scope="col">Provider</th></tr>
                  </thead>
                  <tbody>
                    @for (v of visitsData(); track v.id) {
                      <tr>
                        <td>{{ fmtDate(v.visit_date) }}</td>
                        <td><cw-status-badge [status]="v.status" /></td>
                        <td>{{ v.provider ? v.provider.display_name + ' · ' + human(v.provider.provider_type) : '—' }}</td>
                      </tr>
                    }
                  </tbody>
                </table>
              </div>
            }
          }
        }
      </section>
    }
  `,
})
export class PatientDetail {
  private readonly api = inject(ApiService);
  private readonly reload = signal(0);

  /** Bound from the :id route parameter. Non-numeric values become NaN and are rejected. */
  readonly id = input.required({ transform: (v: unknown) => numberAttribute(v, NaN) });

  private readonly id$ = combineLatest([toObservable(this.id), toObservable(this.reload)]);

  protected readonly patient = toSignal(
    this.id$.pipe(switchMap(([id]) => this.load(id, (n) => this.api.getPatient(n)))),
    { initialValue: LOADING as Loadable<Patient> },
  );
  protected readonly charts = toSignal(
    this.id$.pipe(switchMap(([id]) => this.load(id, (n) => this.api.getCharts(n)))),
    { initialValue: LOADING as Loadable<Chart[]> },
  );
  protected readonly visits = toSignal(
    this.id$.pipe(switchMap(([id]) => this.load(id, (n) => this.api.getVisits(n)))),
    { initialValue: LOADING as Loadable<Visit[]> },
  );

  private load<T>(id: number, fetch: (id: number) => Observable<T>): Observable<Loadable<T>> {
    if (!Number.isInteger(id) || id < 1) {
      return of({ state: 'error', error: { status: 404, code: 'invalid_id', message: 'The patient link is not valid.' } });
    }
    return loadable(fetch(id));
  }

  protected patientData(): Patient | null {
    const p = this.patient();
    return p.state === 'loaded' ? p.data : null;
  }
  protected chartsData(): Chart[] {
    const c = this.charts();
    return c.state === 'loaded' ? c.data : [];
  }
  protected visitsData(): Visit[] {
    const v = this.visits();
    return v.state === 'loaded' ? v.data : [];
  }
  protected notFound(): boolean {
    const p = this.patient();
    return p.state === 'error' && p.error.status === 404;
  }
  protected patientError(): string {
    return this.errorOf(this.patient());
  }
  protected errorOf(l: Loadable<unknown>): string {
    return l.state === 'error' ? l.error.message : '';
  }
  protected ageLabel(p: Patient): string {
    const age = ageInYears(p.date_of_birth);
    return age === null ? '' : `(${age} years)`;
  }
  protected retry(): void {
    this.reload.update((n) => n + 1);
  }

  protected fmtDate = formatDate;
  protected human = humanize;
}
