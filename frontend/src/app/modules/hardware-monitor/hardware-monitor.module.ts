import { CommonModule } from '@angular/common';
import { NgModule } from '@angular/core';
import { RouterModule, Routes } from '@angular/router';
import { EffectsModule } from '@ngrx/effects';
import { StoreModule } from '@ngrx/store';
import { HardwareEffects } from '../../shared/stores/hardware/hardware.effect';
import { hardwareReducer } from '../../shared/stores/hardware/hardware.reducer';
import { HardwareMonitorComponent } from './hardware-monitor.component';
import { DashboardComponent } from './views/dashboard/dashboard.component';
import { MemoryComponent } from './views/memory/memory.component';
import { ProcessorComponent } from './views/processor/processor.component';

const routes: Routes = [
  {
    path: '',
    component: HardwareMonitorComponent,
    children: [
      { path: '', redirectTo: 'dashboard', pathMatch: 'full' },
      { path: 'dashboard', component: DashboardComponent },
      { path: 'processor', component: ProcessorComponent },
      { path: 'memory', component: MemoryComponent },
      { path: 'storage', redirectTo: 'memory', pathMatch: 'full' },
    ],
  },
];

@NgModule({
  declarations: [
    HardwareMonitorComponent,
    DashboardComponent,
    ProcessorComponent,
    MemoryComponent,
  ],
  imports: [
    CommonModule,
    RouterModule.forChild(routes),
    StoreModule.forFeature('hardware', hardwareReducer),
    EffectsModule.forFeature([HardwareEffects]),
  ],
})
export class HardwareMonitorModule {}
