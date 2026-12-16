import { TestBed } from '@angular/core/testing';

import { ChartLocation } from '../core/models';
import { ageInYears, formatDate, humanize } from './format';
import { LocationPath } from './location-path';
import { StatusBadge } from './status-badge';

const location: ChartLocation = {
  id: 18, records_room: 'Records Room A', cabinet: 2, unit_type: 'shelf', unit_number: 4, file_position: 18,
  description: null, display_path: 'Records Room A → Cabinet 2 → Shelf 4 → File 18',
};

describe('LocationPath', () => {
  it('renders the physical retrieval path in order', async () => {
    const fixture = TestBed.createComponent(LocationPath);
    fixture.componentRef.setInput('location', location);
    await fixture.whenStable();
    const el = fixture.nativeElement as HTMLElement;
    const steps = Array.from(el.querySelectorAll('.location-path__step')).map((s) => s.textContent);
    expect(steps).toEqual(['Records Room A', 'Cabinet 2', 'Shelf 4', 'File 18']);
    expect(el.textContent?.trim()).toBe('Records Room A → Cabinet 2 → Shelf 4 → File 18');
    expect(el.querySelector('ol')?.getAttribute('aria-label')).toBe('Chart location: Records Room A → Cabinet 2 → Shelf 4 → File 18');
  });

  it('labels drawers in archive rooms', async () => {
    const fixture = TestBed.createComponent(LocationPath);
    fixture.componentRef.setInput('location', { ...location, records_room: 'Records Room C (Archive)', unit_type: 'drawer', unit_number: 1 });
    await fixture.whenStable();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Drawer 1');
  });
});

describe('StatusBadge', () => {
  it('shows a text label (not colour alone) and a tone class', async () => {
    const fixture = TestBed.createComponent(StatusBadge);
    fixture.componentRef.setInput('status', 'needs_review');
    await fixture.whenStable();
    const span = (fixture.nativeElement as HTMLElement).querySelector('span');
    expect(span?.textContent).toBe('Needs review');
    expect(span?.className).toContain('badge--warn');
  });
});

describe('format helpers', () => {
  it('computes age around birthdays', () => {
    const today = new Date(2026, 11, 1); // 1 Dec 2026
    expect(ageInYears('1990-12-01', today)).toBe(36);
    expect(ageInYears('1990-12-02', today)).toBe(35);
    expect(ageInYears(null, today)).toBeNull();
  });

  it('formats dates and labels without timezone shifts', () => {
    expect(formatDate('2015-03-02')).toBe('2 Mar 2015');
    expect(formatDate(null)).toBe('—');
    expect(humanize('on_shelf')).toBe('On shelf');
  });
});
