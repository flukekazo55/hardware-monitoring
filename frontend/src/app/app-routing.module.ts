import { NgModule } from '@angular/core';
import { RouterModule, Routes } from '@angular/router';

const routes: Routes = [
  {
    path: '',
    pathMatch: 'full',
    redirectTo: 'hardware-monitor',
  },
  {
    path: 'hardware-monitor',
    loadChildren: () =>
      import('./modules/hardware-monitor/hardware-monitor.module').then(
        (module) => module.HardwareMonitorModule,
      ),
  },
  {
    path: '**',
    redirectTo: 'hardware-monitor',
  },
];

@NgModule({
  imports: [RouterModule.forRoot(routes)],
  exports: [RouterModule],
})
export class AppRoutingModule {}
