import { Component, computed, input } from '@angular/core';

import { humanize } from './format';

const TONES: Record<string, string> = {
  active: 'ok',
  on_shelf: 'ok',
  completed: 'ok',
  inactive: 'neutral',
  archived: 'neutral',
  merged: 'neutral',
  cancelled: 'neutral',
  deceased: 'neutral',
  checked_out: 'info',
  scheduled: 'info',
  checked_in: 'info',
  needs_review: 'warn',
  no_show: 'warn',
  missing: 'danger',
};

/** Text label plus colour; the text alone carries the meaning (not colour only). */
@Component({
  selector: 'cw-status-badge',
  template: `<span [class]="'badge badge--' + tone()">{{ label() }}</span>`,
})
export class StatusBadge {
  readonly status = input.required<string>();
  protected readonly label = computed(() => humanize(this.status()));
  protected readonly tone = computed(() => TONES[this.status()] ?? 'neutral');
}
