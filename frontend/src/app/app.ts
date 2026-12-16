import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

@Component({
  selector: 'cw-root',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  template: `
    <a class="skip-link" href="#main">Skip to main content</a>

    <div class="synthetic-banner" role="note" data-testid="synthetic-banner">
      <strong>Synthetic Data Demonstration — Not for Clinical Use</strong>
      <span class="synthetic-banner__detail">All patients and identifiers are artificially generated.</span>
    </div>

    <header class="app-header">
      <div class="app-header__inner">
        <a class="brand" routerLink="/">
          <span class="brand__mark" aria-hidden="true">CW</span>
          <span class="brand__text">Clinic Modernization Workbench</span>
        </a>
        <nav aria-label="Main">
          <ul class="nav">
            <li>
              <a routerLink="/" routerLinkActive="nav__link--active" ariaCurrentWhenActive="page"
                 [routerLinkActiveOptions]="{ exact: true }" class="nav__link">Dashboard</a>
            </li>
            <li>
              <a routerLink="/patients" routerLinkActive="nav__link--active" ariaCurrentWhenActive="page"
                 class="nav__link">Patients</a>
            </li>
          </ul>
        </nav>
      </div>
    </header>

    <main id="main" class="app-main" tabindex="-1">
      <router-outlet />
    </main>

    <footer class="app-footer">
      Read-only demonstration · Synthetic legacy MySQL source · Bahmni/OpenMRS integration is planned, not implemented
    </footer>
  `,
})
export class App {}
