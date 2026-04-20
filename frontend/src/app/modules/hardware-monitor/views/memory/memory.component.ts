import { Component, inject } from '@angular/core';
import { Store } from '@ngrx/store';
import { Observable } from 'rxjs';
import { DiskUsage, HardwareState } from '../../../../shared/stores/hardware/hardware.model';
import { selectHardwareVm } from '../../../../shared/stores/hardware/hardware.selector';

@Component({
  selector: 'app-memory',
  templateUrl: './memory.component.html',
  styleUrls: ['./memory.component.scss'],
})
export class MemoryComponent {
  private readonly store = inject(Store);

  vm$: Observable<HardwareState> = this.store.select(selectHardwareVm);

  toGiB(value: number | undefined): number {
    if (!value) return 0;
    return Number((value / 1024 ** 3).toFixed(2));
  }

  formatBytes(bytes: number | undefined): string {
    if (!bytes) return '0 B';
    const gb = bytes / 1024 ** 3;
    if (gb >= 1) return `${gb.toFixed(1)} GB`;
    const mb = bytes / 1024 ** 2;
    if (mb >= 1) return `${mb.toFixed(1)} MB`;
    return `${(bytes / 1024).toFixed(0)} KB`;
  }

  clampPercent(value: number | undefined): number {
    if (!value || Number.isNaN(value)) return 0;
    return Math.max(0, Math.min(100, Number(value.toFixed(1))));
  }

  formatNetSpeed(bytes: number | undefined): string {
    if (!bytes) return '0 B/s';
    const mb = bytes / 1024 ** 2;
    if (mb >= 1) return `${mb.toFixed(1)} MB/s`;
    const kb = bytes / 1024;
    return `${kb.toFixed(0)} KB/s`;
  }

  getMemUsagePercent(usedBytes: number | undefined, totalBytes: number | undefined): number {
    if (!usedBytes || !totalBytes || totalBytes === 0) return 0;
    return this.clampPercent((usedBytes / totalBytes) * 100);
  }

  getDiskStatusClass(disk: DiskUsage): string {
    if (disk.usedPercent >= 90) return 'critical';
    if (disk.usedPercent >= 75) return 'warning';
    return 'normal';
  }

  getDiskIcon(disk: DiskUsage): string {
    if (disk.usedPercent >= 90) return 'error';
    if (disk.mountPoint === '/' || disk.mountPoint.toLowerCase().startsWith('c')) return 'developer_board';
    return 'database';
  }

  trackByMount(index: number, disk: DiskUsage): string {
    return disk.mountPoint;
  }
}
