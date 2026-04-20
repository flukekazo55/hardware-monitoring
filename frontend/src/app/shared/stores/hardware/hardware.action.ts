import { createAction, props } from '@ngrx/store';
import { HardwareInfo, HardwareSnapshot } from './hardware.model';

export const loadHardwareInfo = createAction('[Hardware] Load Hardware Info');
export const loadHardwareInfoSuccess = createAction(
  '[Hardware] Load Hardware Info Success',
  props<{ info: HardwareInfo }>(),
);
export const loadHardwareInfoFailure = createAction(
  '[Hardware] Load Hardware Info Failure',
  props<{ error: string }>(),
);

export const startHardwareStream = createAction('[Hardware] Start Hardware Stream');
export const stopHardwareStream = createAction('[Hardware] Stop Hardware Stream');
export const hardwareSnapshotReceived = createAction(
  '[Hardware] Hardware Snapshot Received',
  props<{ snapshot: HardwareSnapshot }>(),
);
export const hardwareStreamFailure = createAction(
  '[Hardware] Hardware Stream Failure',
  props<{ error: string }>(),
);
