// TypeScript mirrors of the Go API's JSON (backend/internal/domain).
// Dates are "YYYY-MM-DD" strings; timestamps are RFC 3339 strings.

export interface ApiEnvelope<T, M = undefined> {
  data: T;
  meta?: M;
}

export interface PageMeta {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
}

export interface Page<T> {
  items: T[];
  meta: PageMeta;
}

export type PatientStatus = 'active' | 'inactive' | 'deceased' | 'needs_review';

export interface PatientSummary {
  id: number;
  legacy_patient_id: string;
  first_name: string;
  last_name: string;
  sex: 'female' | 'male' | 'unknown';
  date_of_birth: string | null;
  status: PatientStatus;
  registration_date: string;
  active_chart_number: string | null;
}

export interface HistoricalIdentifier {
  type: 'legacy_patient_id' | 'legacy_chart_number';
  value: string;
  valid_from: string | null;
  valid_to: string | null;
  note: string | null;
}

export interface Patient extends PatientSummary {
  phone_number: string | null;
  national_id_ref: string | null;
  review_reason: string | null;
  last_visit_date: string | null;
  created_at: string;
  updated_at: string;
  historical_identifiers: HistoricalIdentifier[];
}

export interface ChartLocation {
  id: number;
  records_room: string;
  cabinet: number;
  unit_type: 'shelf' | 'drawer';
  unit_number: number;
  file_position: number;
  description: string | null;
  display_path: string;
}

export interface ChartVolume {
  id: number;
  volume_number: number;
  status: 'on_shelf' | 'checked_out' | 'archived' | 'missing';
  location: ChartLocation;
}

export interface Chart {
  id: number;
  legacy_chart_number: string;
  status: 'active' | 'archived' | 'merged' | 'missing';
  created_at: string;
  volumes: ChartVolume[];
}

export interface Visit {
  id: number;
  visit_date: string;
  status: 'scheduled' | 'checked_in' | 'completed' | 'cancelled' | 'no_show';
  provider: { id: number; display_name: string; provider_type: string; specialty: string | null } | null;
}

export interface Summary {
  total_patients: number;
  total_charts: number;
  total_chart_volumes: number;
  patients_needing_review: number;
}

export interface Readiness {
  status: string;
  checks: Record<string, string>;
}
