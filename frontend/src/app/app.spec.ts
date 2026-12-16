import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { App } from './app';

describe('App shell', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({ imports: [App], providers: [provideRouter([])] }).compileComponents();
  });

  it('always shows the synthetic-data banner', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();
    const banner = (fixture.nativeElement as HTMLElement).querySelector('[data-testid="synthetic-banner"]');
    expect(banner?.textContent).toContain('Synthetic Data Demonstration — Not for Clinical Use');
    expect(banner?.getAttribute('role')).toBe('note');
  });

  it('provides labelled main navigation and a skip link', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();
    const el = fixture.nativeElement as HTMLElement;
    const links = Array.from(el.querySelectorAll('nav[aria-label="Main"] a')).map((a) => a.textContent?.trim());
    expect(links).toEqual(['Dashboard', 'Patients']);
    expect(el.querySelector('a.skip-link')?.getAttribute('href')).toBe('#main');
  });
});
