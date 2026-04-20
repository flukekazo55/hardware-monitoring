import { Component, OnDestroy, OnInit, inject } from '@angular/core';
import { Store } from '@ngrx/store';
import { Observable } from 'rxjs';
import {
  loadHardwareInfo,
  startHardwareStream,
  stopHardwareStream,
} from '../../shared/stores/hardware/hardware.action';
import { HardwareState } from '../../shared/stores/hardware/hardware.model';
import { selectHardwareVm } from '../../shared/stores/hardware/hardware.selector';

@Component({
  selector: 'app-hardware-monitor',
  templateUrl: './hardware-monitor.component.html',
  styleUrls: ['./hardware-monitor.component.scss'],
})
export class HardwareMonitorComponent implements OnInit, OnDestroy {
  private readonly store = inject(Store);

  vm$: Observable<HardwareState> = this.store.select(selectHardwareVm);

  ngOnInit(): void {
    this.store.dispatch(loadHardwareInfo());
    this.store.dispatch(startHardwareStream());
  }

  ngOnDestroy(): void {
    this.store.dispatch(stopHardwareStream());
  }
}
