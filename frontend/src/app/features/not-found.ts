import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';

@Component({
  selector: 'cw-not-found',
  imports: [RouterLink],
  template: `
    <div class="state state--empty">
      <h1>Page not found</h1>
      <p>The page you requested does not exist.</p>
      <a class="button" routerLink="/">Go to dashboard</a>
    </div>
  `,
})
export class NotFound {}
