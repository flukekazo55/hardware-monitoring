import { createReducer, on } from '@ngrx/store';
import {
  hardwareSnapshotReceived,
  hardwareStreamFailure,
  loadHardwareInfo,
  loadHardwareInfoFailure,
  loadHardwareInfoSuccess,
  startHardwareStream,
  stopHardwareStream,
} from './hardware.action';
import { HardwareState } from './hardware.model';

export const initialState: HardwareState = {
  info: null,
  usage: null,
  temperatures: [],
  loading: false,
  connected: false,
  error: null,
  lastUpdated: null,
};

export const hardwareReducer = createReducer(
  initialState,
  on(loadHardwareInfo, (state) => ({
    ...state,
    loading: true,
    error: null,
  })),
  on(loadHardwareInfoSuccess, (state, { info }) => ({
    ...state,
    info,
    loading: false,
  })),
  on(loadHardwareInfoFailure, (state, { error }) => ({
    ...state,
    loading: false,
    error,
  })),
  on(startHardwareStream, (state) => ({
    ...state,
    error: null,
  })),
  on(hardwareSnapshotReceived, (state, { snapshot }) => ({
    ...state,
    connected: true,
    error: null,
    info: snapshot.info,
    usage: snapshot.usage,
    temperatures: snapshot.temperatures,
    lastUpdated: snapshot.timestamp,
  })),
  on(hardwareStreamFailure, (state, { error }) => ({
    ...state,
    connected: false,
    error,
  })),
  on(stopHardwareStream, (state) => ({
    ...state,
    connected: false,
  })),
);
