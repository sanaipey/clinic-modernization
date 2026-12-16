import { HttpErrorResponse } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of, throwError } from 'rxjs';

import { ApiService } from '../../core/api.service';
import { Dashboard } from './dashboard';

async function render(api: object) {
  await TestBed.configureTestingModule({
    imports: [Dashboard],
    providers: [provideRouter([]), { provide: ApiService, useValue: api }],
  }).compileComponents();
  const fixture = TestBed.createComponent(Dashboard);
  await fixture.whenStable();
  return fixture.nativeElement as HTMLElement;
}

describe('Dashboard', () => {
  it('shows totals and a healthy status', async () => {
    const el = await render({
      summary: () => of({ total_patients: 1000, total_charts: 1011, total_chart_volumes: 1465, patients_needing_review: 41 }),
      readiness: () => of({ status: 'ready', checks: { database: 'ok' } }),
    });
    expect(el.querySelector('[data-testid="total-patients"]')?.textContent).toBe('1,000');
    expect(el.querySelector('[data-testid="total-charts"]')?.textContent).toBe('1,011');
    expect(el.querySelector('[data-testid="total-volumes"]')?.textContent).toBe('1,465');
    expect(el.querySelector('.status-list')?.textContent).toContain('Connected');
  });

  it('shows an error state and an unreachable status when the API is down', async () => {
    const down = () => throwError(() => new HttpErrorResponse({ status: 0 }));
    const el = await render({ summary: down, readiness: down });
    expect(el.querySelector('[role="alert"]')?.textContent).toContain('Totals could not be loaded');
    expect(el.querySelector('.status-list')?.textContent).toContain('Unreachable');
  });
});
