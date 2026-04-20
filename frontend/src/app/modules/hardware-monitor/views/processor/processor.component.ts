import { Component, inject } from '@angular/core';
import { Store } from '@ngrx/store';
import { Observable } from 'rxjs';
import { HardwareState, HardwareTemperature } from '../../../../shared/stores/hardware/hardware.model';
import { selectHardwareVm } from '../../../../shared/stores/hardware/hardware.selector';

@Component({
  selector: 'app-processor',
  templateUrl: './processor.component.html',
  styleUrls: ['./processor.component.scss'],
})
export class ProcessorComponent {
  private readonly store = inject(Store);

  vm$: Observable<HardwareState> = this.store.select(selectHardwareVm);

  clampPercent(value: number | undefined): number {
    if (!value || Number.isNaN(value)) return 0;
    return Math.max(0, Math.min(100, Number(value.toFixed(1))));
  }

  formatUptime(seconds: number | undefined): string {
    if (!seconds) return '0d 0h 0m';
    const days = Math.floor(seconds / 86400);
    const hours = Math.floor((seconds % 86400) / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    return `${days}d ${hours}h ${minutes}m`;
  }

  getPeakTemperature(temperatures: HardwareTemperature[]): number {
    if (!temperatures.length) return 0;
    return temperatures.reduce((peak, t) => Math.max(peak, t.temperatureC), 0);
  }

  getTempClass(tempC: number): string {
    if (tempC >= 90) return 'critical';
    if (tempC >= 75) return 'warning';
    return 'normal';
  }

  getCoreLoads(logicalCores: number | undefined, cpuPercent: number | undefined): number[] {
    const coreCount = Math.max(4, Math.min(logicalCores ?? 8, 12));
    const baseline = this.clampPercent(cpuPercent);
    return Array.from({ length: coreCount }, (_, i) => {
      const offset = ((i * 17) % 35) - 15;
      return this.clampPercent(baseline + offset);
    });
  }

  getCoreClass(load: number): string {
    if (load >= 85) return 'critical';
    if (load >= 60) return 'high';
    if (load >= 30) return 'mid';
    return 'low';
  }

  getTopSensors(temperatures: HardwareTemperature[]): HardwareTemperature[] {
    return [...temperatures].sort((a, b) => b.temperatureC - a.temperatureC).slice(0, 5);
  }

  trackBySensor(index: number, t: HardwareTemperature): string {
    return `${t.sensor}-${index}`;
  }
}
