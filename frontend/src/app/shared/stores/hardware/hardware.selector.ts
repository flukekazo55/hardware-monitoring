import { createFeatureSelector, createSelector } from '@ngrx/store';
import { HardwareState } from './hardware.model';

export const selectHardwareState =
  createFeatureSelector<HardwareState>('hardware');

export const selectHardwareVm = createSelector(
  selectHardwareState,
  (state) => state,
);
