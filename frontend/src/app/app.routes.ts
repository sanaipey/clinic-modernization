import { Routes } from '@angular/router';

import { Dashboard } from './features/dashboard/dashboard';
import { NotFound } from './features/not-found';
import { PatientDetail } from './features/patients/patient-detail';
import { PatientList } from './features/patients/patient-list';

export const routes: Routes = [
  { path: '', component: Dashboard, title: 'Dashboard · Clinic Workbench' },
  { path: 'patients', component: PatientList, title: 'Patients · Clinic Workbench' },
  { path: 'patients/:id', component: PatientDetail, title: 'Patient record · Clinic Workbench' },
  { path: '**', component: NotFound, title: 'Not found · Clinic Workbench' },
];
