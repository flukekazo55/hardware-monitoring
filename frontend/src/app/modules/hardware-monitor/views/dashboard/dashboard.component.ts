import { Component, inject } from '@angular/core';
import { Store } from '@ngrx/store';
import { Observable } from 'rxjs';
import { HardwareState, HardwareTemperature } from '../../../../shared/stores/hardware/hardware.model';
import { selectHardwareVm } from '../../../../shared/stores/hardware/hardware.selector';

@Component({
  selector: 'app-dashboard',
  templateUrl: './dashboard.component.html',
  styleUrls: ['./dashboard.component.scss'],
})
export class DashboardComponent {
  private readonly store = inject(Store);

  vm$: Observable<HardwareState> = this.store.select(selectHardwareVm);

  toGiB(value: number | undefined): number {
    if (!value) return 0;
    return Number((value / 1024 ** 3).toFixed(1));
  }

  toMiB(value: number | undefined): number {
    if (!value) return 0;
    return Number((value / 1024 ** 2).toFixed(1));
  }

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

  getTopTemperatures(temperatures: HardwareTemperature[]): HardwareTemperature[] {
    return [...temperatures].sort((a, b) => b.temperatureC - a.temperatureC).slice(0, 4);
  }

  getTempClass(tempC: number): string {
    if (tempC >= 90) return 'critical';
    if (tempC >= 75) return 'warning';
    return 'normal';
  }

  getCpuClass(cpuPercent: number | undefined): string {
    const v = this.clampPercent(cpuPercent);
    if (v >= 90) return 'critical';
    if (v >= 80) return 'warning';
    return 'normal';
  }

  getMemClass(memPercent: number | undefined): string {
    const v = this.clampPercent(memPercent);
    if (v >= 90) return 'critical';
    if (v >= 80) return 'warning';
    return 'normal';
  }

  getPrimaryDisk(disks: { mountPoint: string; usedBytes: number; totalBytes: number; usedPercent: number }[] | undefined): { mountPoint: string; usedBytes: number; totalBytes: number; usedPercent: number } | null {
    if (!disks?.length) return null;
    return disks[0];
  }

  formatBytes(bytes: number): string {
    const gb = bytes / 1024 ** 3;
    if (gb >= 1) return `${gb.toFixed(1)} GB`;
    return `${this.toMiB(bytes)} MB`;
  }

  formatNetSpeed(bytes: number | undefined): string {
    if (!bytes) return '0 B/s';
    const mb = bytes / 1024 ** 2;
    if (mb >= 1) return `${mb.toFixed(1)} MB/s`;
    const kb = bytes / 1024;
    return `${kb.toFixed(0)} KB/s`;
  }

  trackBySensor(index: number, t: HardwareTemperature): string {
    return `${t.sensor}-${index}`;
  }
}
