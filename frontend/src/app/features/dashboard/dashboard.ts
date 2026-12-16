import { DecimalPipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';
import { toObservable, toSignal } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { switchMap } from 'rxjs';

import { ApiService } from '../../core/api.service';
import { LOADING, Loadable, loadable } from '../../core/loadable';
import { Readiness, Summary } from '../../core/models';

@Component({
  selector: 'cw-dashboard',
  imports: [RouterLink, DecimalPipe],
  template: `
    <header class="page-header">
      <h1>Dashboard</h1>
      <p class="page-header__lead">Overview of the synthetic legacy registration and physical chart records.</p>
    </header>

    <section aria-labelledby="totals-heading">
      <h2 id="totals-heading" class="section-title">Record totals</h2>
      @switch (summary().state) {
        @case ('loading') {
          <p class="state state--loading" role="status">Loading totals…</p>
        }
        @case ('error') {
          <div class="state state--error" role="alert">
            <p>Totals could not be loaded. {{ summaryError() }}</p>
            <button type="button" class="button" (click)="retry()">Retry</button>
          </div>
        }
        @case ('loaded') {
          @if (summaryData(); as s) {
            <div class="stat-grid">
              <div class="stat-card">
                <span class="stat-card__label">Synthetic patients</span>
                <span class="stat-card__value" data-testid="total-patients">{{ s.total_patients | number }}</span>
              </div>
              <div class="stat-card">
                <span class="stat-card__label">Patient charts</span>
                <span class="stat-card__value" data-testid="total-charts">{{ s.total_charts | number }}</span>
              </div>
              <div class="stat-card">
                <span class="stat-card__label">Chart volumes</span>
                <span class="stat-card__value" data-testid="total-volumes">{{ s.total_chart_volumes | number }}</span>
              </div>
              <div class="stat-card">
                <span class="stat-card__label">Records needing review</span>
                <span class="stat-card__value">{{ s.patients_needing_review | number }}</span>
              </div>
            </div>
          }
        }
      }
    </section>

    <section aria-labelledby="status-heading" class="panel">
      <h2 id="status-heading" class="section-title">Application status</h2>
      <dl class="status-list">
        <div><dt>Workbench API</dt><dd>{{ apiStatus() }}</dd></div>
        <div><dt>Legacy database (synthetic)</dt><dd>{{ dbStatus() }}</dd></div>
        <div><dt>Mode</dt><dd>Read-only demonstration</dd></div>
      </dl>
    </section>

    <section class="panel">
      <h2 class="section-title">Patient records</h2>
      <p>Browse synthetic patients, their legacy identifiers and physical chart locations.</p>
      <a class="button" routerLink="/patients">Open patient directory</a>
    </section>
  `,
})
export class Dashboard {
  private readonly api = inject(ApiService);
  private readonly reload = signal(0);

  protected readonly summary = toSignal(
    toObservable(this.reload).pipe(switchMap(() => loadable(this.api.summary()))),
    { initialValue: LOADING as Loadable<Summary> },
  );
  protected readonly readiness = toSignal(
    toObservable(this.reload).pipe(switchMap(() => loadable(this.api.readiness()))),
    { initialValue: LOADING as Loadable<Readiness> },
  );

  protected summaryData(): Summary | null {
    const s = this.summary();
    return s.state === 'loaded' ? s.data : null;
  }

  protected summaryError(): string {
    const s = this.summary();
    return s.state === 'error' ? s.error.message : '';
  }

  protected apiStatus(): string {
    const r = this.readiness();
    if (r.state === 'loading') return 'Checking…';
    if (r.state === 'error' && r.error.status === 0) return 'Unreachable';
    return 'Online';
  }

  protected dbStatus(): string {
    const r = this.readiness();
    if (r.state === 'loading') return 'Checking…';
    if (r.state === 'loaded') return 'Connected';
    return r.error.status === 0 ? 'Unknown' : 'Not reachable';
  }

  protected retry(): void {
    this.reload.update((n) => n + 1);
  }
}
