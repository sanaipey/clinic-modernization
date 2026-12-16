import { Component, computed, input } from '@angular/core';

import { ChartLocation } from '../core/models';

/**
 * Physical retrieval path rendered as an ordered breadcrumb:
 *   Records Room A → Cabinet 2 → Shelf 4 → File 18
 * Screen readers get the full path as one label.
 */
@Component({
  selector: 'cw-location-path',
  template: `
    <ol class="location-path" [attr.aria-label]="'Chart location: ' + location().display_path">
      @for (step of steps(); track $index; let last = $last) {
        <li>
          <span class="location-path__step">{{ step }}</span>
          @if (!last) {
            <span class="location-path__sep" aria-hidden="true">{{ ' → ' }}</span>
          }
        </li>
      }
    </ol>
  `,
})
export class LocationPath {
  readonly location = input.required<ChartLocation>();

  protected readonly steps = computed(() => {
    const l = this.location();
    const unit = l.unit_type.charAt(0).toUpperCase() + l.unit_type.slice(1);
    return [l.records_room, `Cabinet ${l.cabinet}`, `${unit} ${l.unit_number}`, `File ${l.file_position}`];
  });
}
