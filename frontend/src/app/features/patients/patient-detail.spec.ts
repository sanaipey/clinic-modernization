import { HttpErrorResponse } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Observable, of, throwError } from 'rxjs';

import { ApiService } from '../../core/api.service';
import { Chart, Patient, Visit } from '../../core/models';
import { PatientDetail } from './patient-detail';

const patient: Patient = {
  id: 2, legacy_patient_id: 'LEG-P-000202', first_name: 'Baraka', last_name: 'Fixturedata', sex: 'male',
  date_of_birth: '1961-11-02', status: 'active', registration_date: '2015-03-02', active_chart_number: 'CH-000202',
  phone_number: null, national_id_ref: 'SYN-NID-0000002', review_reason: null, last_visit_date: '2026-10-01',
  created_at: '2015-03-02T09:30:00Z', updated_at: '2015-03-02T09:30:00Z',
  historical_identifiers: [{ type: 'legacy_patient_id', value: 'OLD-P-00202', valid_from: null, valid_to: '2015-03-02', note: 'Re-registered' }],
};

const loc = (room: string, cabinet: number, unit: 'shelf' | 'drawer', n: number, file: number) => ({
  id: file, records_room: room, cabinet, unit_type: unit, unit_number: n, file_position: file, description: null,
  display_path: `${room} → Cabinet ${cabinet} → ${unit === 'shelf' ? 'Shelf' : 'Drawer'} ${n} → File ${file}`,
});

const charts: Chart[] = [{
  id: 2, legacy_chart_number: 'CH-000202', status: 'active', created_at: '2015-03-02T09:30:00Z',
  volumes: [
    { id: 2, volume_number: 1, status: 'archived', location: loc('Records Room C (Archive)', 1, 'drawer', 1, 1) },
    { id: 3, volume_number: 2, status: 'on_shelf', location: loc('Records Room A', 2, 'shelf', 4, 18) },
  ],
}];

const visits: Visit[] = [
  { id: 9, visit_date: '2026-10-01', status: 'completed', provider: { id: 1, display_name: 'Dr. Test Provider', provider_type: 'doctor', specialty: null } },
];

interface FakeApi {
  getPatient: (id: number) => Observable<Patient>;
  getCharts: (id: number) => Observable<Chart[]>;
  getVisits: (id: number) => Observable<Visit[]>;
}

async function render(api: Partial<FakeApi>, id: unknown = 2) {
  const full: FakeApi = { getPatient: () => of(patient), getCharts: () => of(charts), getVisits: () => of(visits), ...api };
  await TestBed.configureTestingModule({
    imports: [PatientDetail],
    providers: [provideRouter([]), { provide: ApiService, useValue: full }],
  }).compileComponents();
  const fixture = TestBed.createComponent(PatientDetail);
  fixture.componentRef.setInput('id', id);
  await fixture.whenStable();
  return fixture.nativeElement as HTMLElement;
}

describe('PatientDetail', () => {
  it('renders demographics, legacy identifier, chart number and history', async () => {
    const el = await render({});
    expect(el.querySelector('h1')?.textContent).toBe('Baraka Fixturedata');
    expect(el.querySelector('[data-testid="legacy-id"]')?.textContent).toBe('LEG-P-000202');
    expect(el.querySelector('[data-testid="chart-number"]')?.textContent).toBe('CH-000202');
    expect(el.querySelector('[data-testid="last-visit"]')?.textContent).toBe('1 Oct 2026');
    expect(el.textContent).toContain('Not recorded'); // phone is null
    expect(el.textContent).toContain('OLD-P-00202');
  });

  it('renders every chart volume with its physical storage location', async () => {
    const el = await render({});
    const volumes = el.querySelectorAll('.volume');
    expect(volumes.length).toBe(2);
    const text = (i: number) => volumes[i].textContent?.replace(/\s+/g, ' ').trim();
    const path = (i: number) => volumes[i].querySelector('cw-location-path')?.textContent?.trim();
    expect(text(0)).toContain('Volume 1');
    expect(path(0)).toBe('Records Room C (Archive) → Cabinet 1 → Drawer 1 → File 1');
    expect(text(0)).toContain('Archived');
    expect(path(1)).toBe('Records Room A → Cabinet 2 → Shelf 4 → File 18');
    expect(el.textContent).toContain('2 volumes');
  });

  it('renders visit history and an empty state when there are no visits', async () => {
    let el = await render({});
    expect(el.querySelectorAll('tbody tr').length).toBe(1);
    expect(el.textContent).toContain('Dr. Test Provider');
    TestBed.resetTestingModule();
    el = await render({ getVisits: () => of([]) });
    expect(el.querySelector('[data-testid="no-visits"]')?.textContent).toContain('No visits recorded');
  });

  it('shows a review notice for records needing review', async () => {
    const el = await render({ getPatient: () => of({ ...patient, status: 'needs_review', review_reason: 'Possible duplicate registration' }) });
    expect(el.querySelector('.notice--warn')?.textContent).toContain('Possible duplicate registration');
  });

  it('shows "Patient not found" for a 404', async () => {
    const notFound = () => throwError(() => new HttpErrorResponse({ status: 404 }));
    const el = await render({ getPatient: notFound, getCharts: notFound, getVisits: notFound }, 999999);
    expect(el.querySelector('[role="alert"] h1')?.textContent).toBe('Patient not found');
    expect(el.querySelector('.volume')).toBeNull();
  });

  it('rejects a non-numeric id without calling the API', async () => {
    const getPatient = vi.fn(() => of(patient));
    const el = await render({ getPatient }, 'abc');
    expect(getPatient).not.toHaveBeenCalled();
    expect(el.querySelector('[role="alert"]')?.textContent).toContain('not valid');
  });

  it('keeps the record visible when only the chart panel fails', async () => {
    const el = await render({ getCharts: () => throwError(() => new HttpErrorResponse({ status: 500 })) });
    expect(el.querySelector('h1')?.textContent).toBe('Baraka Fixturedata');
    expect(el.textContent).toContain('Chart locations could not be loaded');
  });
});
