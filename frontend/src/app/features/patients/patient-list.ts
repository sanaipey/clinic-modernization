import { Component, computed, inject, input, numberAttribute, signal } from '@angular/core';
import { toObservable, toSignal } from '@angular/core/rxjs-interop';
import { Router, RouterLink } from '@angular/router';
import { combineLatest, switchMap } from 'rxjs';

import { ApiService } from '../../core/api.service';
import { LOADING, Loadable, loadable } from '../../core/loadable';
import { Page, PatientSummary } from '../../core/models';
import { ageInYears, formatDate, humanize } from '../../shared/format';
import { StatusBadge } from '../../shared/status-badge';

export const PAGE_SIZES = [10, 25, 50, 100];

/**
 * Paginated patient directory. Page and page size live in the URL query
 * string (?page=2&page_size=25) so a view can be bookmarked or shared.
 * Advanced search is intentionally absent (reserved: Future Feature 1).
 */
@Component({
  selector: 'cw-patient-list',
  imports: [RouterLink, StatusBadge],
  template: `
    <header class="page-header">
      <h1>Patient directory</h1>
      <p class="page-header__lead">Synthetic patients with their preserved legacy identifiers and chart numbers.</p>
    </header>

    @switch (result().state) {
      @case ('loading') {
        <p class="state state--loading" role="status">Loading patients…</p>
      }
      @case ('error') {
        <div class="state state--error" role="alert">
          <p>The patient directory could not be loaded. {{ errorMessage() }}</p>
          <button type="button" class="button" (click)="retry()">Retry</button>
        </div>
      }
      @case ('loaded') {
        @if (pageData(); as data) {
          @if (data.items.length === 0) {
            <div class="state state--empty">
              <p>No patients on this page.</p>
              @if (data.meta.total_items > 0) {
                <button type="button" class="button" (click)="goTo(1)">Go to first page</button>
              }
            </div>
          } @else {
            <div class="table-wrap">
              <table class="data-table">
                <caption class="visually-hidden">
                  Patients, page {{ data.meta.page }} of {{ data.meta.total_pages }}
                </caption>
                <thead>
                  <tr>
                    <th scope="col">Legacy patient ID</th>
                    <th scope="col">Name</th>
                    <th scope="col">Sex / age</th>
                    <th scope="col">Chart number</th>
                    <th scope="col">Status</th>
                    <th scope="col">Registered</th>
                  </tr>
                </thead>
                <tbody>
                  @for (p of data.items; track p.id) {
                    <tr>
                      <td class="mono">{{ p.legacy_patient_id }}</td>
                      <td>
                        <a [routerLink]="['/patients', p.id]">{{ p.last_name }}, {{ p.first_name }}</a>
                      </td>
                      <td>{{ demographics(p) }}</td>
                      <td class="mono">{{ p.active_chart_number ?? '—' }}</td>
                      <td><cw-status-badge [status]="p.status" /></td>
                      <td>{{ fmtDate(p.registration_date) }}</td>
                    </tr>
                  }
                </tbody>
              </table>
            </div>

            <nav class="pagination" aria-label="Patient directory pages">
              <button type="button" class="button button--secondary" [disabled]="data.meta.page <= 1" (click)="goTo(data.meta.page - 1)">
                Previous
              </button>
              <span class="pagination__info" aria-live="polite">
                Page {{ data.meta.page }} of {{ data.meta.total_pages }} · {{ data.meta.total_items }} patients
              </span>
              <button
                type="button"
                class="button button--secondary"
                [disabled]="data.meta.page >= data.meta.total_pages"
                (click)="goTo(data.meta.page + 1)"
              >
                Next
              </button>
              <label class="pagination__size">
                Rows per page
                <select [value]="currentPageSize()" (change)="changePageSize($event)">
                  @for (size of pageSizes; track size) {
                    <option [value]="size" [selected]="size === currentPageSize()">{{ size }}</option>
                  }
                </select>
              </label>
            </nav>
          }
        }
      }
    }
  `,
})
export class PatientList {
  private readonly api = inject(ApiService);
  private readonly router = inject(Router);
  private readonly reload = signal(0);

  /** Bound from the ?page= and ?page_size= query parameters. */
  readonly page = input(1, { transform: (v: unknown) => clamp(numberAttribute(v, 1), 1, 100000) });
  readonly pageSize = input(25, { alias: 'page_size', transform: (v: unknown) => clamp(numberAttribute(v, 25), 1, 100) });

  protected readonly pageSizes = PAGE_SIZES;
  protected readonly currentPageSize = computed(() => this.pageSize());

  protected readonly result = toSignal(
    combineLatest([toObservable(this.page), toObservable(this.pageSize), toObservable(this.reload)]).pipe(
      switchMap(([page, size]) => loadable(this.api.listPatients(page, size))),
    ),
    { initialValue: LOADING as Loadable<Page<PatientSummary>> },
  );

  protected pageData(): Page<PatientSummary> | null {
    const r = this.result();
    return r.state === 'loaded' ? r.data : null;
  }

  protected errorMessage(): string {
    const r = this.result();
    return r.state === 'error' ? r.error.message : '';
  }

  protected demographics(p: PatientSummary): string {
    const age = ageInYears(p.date_of_birth);
    return `${humanize(p.sex)} · ${age === null ? 'age unknown' : age + ' y'}`;
  }

  protected fmtDate = formatDate;

  protected goTo(page: number): void {
    void this.router.navigate([], { queryParams: { page, page_size: this.pageSize() }, queryParamsHandling: 'merge' });
  }

  protected retry(): void {
    this.reload.update((n) => n + 1);
  }

  protected changePageSize(event: Event): void {
    const size = Number((event.target as HTMLSelectElement).value);
    void this.router.navigate([], { queryParams: { page: 1, page_size: size }, queryParamsHandling: 'merge' });
  }
}

function clamp(n: number, lo: number, hi: number): number {
  return Math.min(hi, Math.max(lo, Math.trunc(n)));
}
