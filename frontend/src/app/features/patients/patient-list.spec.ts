import { HttpErrorResponse } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Observable, Subject, of, throwError } from 'rxjs';

import { ApiService } from '../../core/api.service';
import { Page, PatientSummary } from '../../core/models';
import { PatientList } from './patient-list';

function patient(id: number, overrides: Partial<PatientSummary> = {}): PatientSummary {
  return {
    id, legacy_patient_id: `LEG-P-${String(id).padStart(6, '0')}`, first_name: 'Test', last_name: `Patient${id}`,
    sex: 'female', date_of_birth: '1990-01-01', status: 'active', registration_date: '2015-03-02',
    active_chart_number: `CH-${String(id).padStart(6, '0')}`, ...overrides,
  };
}

function page(items: PatientSummary[], p = 1, total = items.length): Page<PatientSummary> {
  return { items, meta: { page: p, page_size: 25, total_items: total, total_pages: Math.max(1, Math.ceil(total / 25)) } };
}

describe('PatientList', () => {
  let listPatients: ReturnType<typeof vi.fn<(p: number, s: number) => Observable<Page<PatientSummary>>>>;

  async function render() {
    await TestBed.configureTestingModule({
      imports: [PatientList],
      providers: [provideRouter([]), { provide: ApiService, useValue: { listPatients } }],
    }).compileComponents();
    const fixture = TestBed.createComponent(PatientList);
    await fixture.whenStable();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  beforeEach(() => {
    listPatients = vi.fn();
  });

  it('shows a loading state until data arrives', async () => {
    const pending = new Subject<Page<PatientSummary>>();
    listPatients.mockReturnValue(pending);
    const { fixture, el } = await render();
    expect(el.querySelector('[role="status"]')?.textContent).toContain('Loading patients');
    pending.next(page([patient(1)]));
    pending.complete();
    await fixture.whenStable();
    expect(el.querySelector('[role="status"]')).toBeNull();
    expect(el.querySelectorAll('tbody tr').length).toBe(1);
  });

  it('renders identifiers, names, chart numbers and links to the record', async () => {
    listPatients.mockReturnValue(
      of(page([patient(1), patient(2, { status: 'needs_review', active_chart_number: null, date_of_birth: null })], 1, 30)),
    );
    const { el } = await render();
    expect(listPatients).toHaveBeenCalledWith(1, 25);
    const rows = el.querySelectorAll('tbody tr');
    expect(rows.length).toBe(2);
    const first = rows[0].querySelectorAll('td');
    expect(first[0].textContent).toBe('LEG-P-000001');
    expect(first[1].querySelector('a')?.getAttribute('href')).toBe('/patients/1');
    expect(first[3].textContent).toBe('CH-000001');
    const second = rows[1].querySelectorAll('td');
    expect(second[2].textContent).toContain('age unknown');
    expect(second[3].textContent).toBe('—');
    expect(second[4].textContent).toContain('Needs review');
    expect(el.querySelector('.pagination__info')?.textContent).toContain('Page 1 of 2');
  });

  it('shows an error state with a working retry', async () => {
    listPatients.mockReturnValueOnce(throwError(() => new HttpErrorResponse({ status: 0 })));
    const { fixture, el } = await render();
    const alert = el.querySelector('[role="alert"]');
    expect(alert?.textContent).toContain('could not be reached');
    listPatients.mockReturnValue(of(page([patient(1)])));
    (alert?.querySelector('button') as HTMLButtonElement).click();
    await fixture.whenStable();
    expect(listPatients).toHaveBeenCalledTimes(2);
    expect(el.querySelectorAll('tbody tr').length).toBe(1);
  });

  it('shows an empty state for a page past the end', async () => {
    listPatients.mockReturnValue(of({ items: [], meta: { page: 99, page_size: 25, total_items: 30, total_pages: 2 } }));
    const { el } = await render();
    expect(el.querySelector('.state--empty')?.textContent).toContain('No patients on this page');
    expect(el.querySelector('table')).toBeNull();
  });

  it('disables Previous on the first page', async () => {
    listPatients.mockReturnValue(of(page([patient(1)], 1, 30)));
    const { el } = await render();
    const [prev, next] = Array.from(el.querySelectorAll<HTMLButtonElement>('.pagination button'));
    expect(prev.disabled).toBe(true);
    expect(next.disabled).toBe(false);
  });
});
