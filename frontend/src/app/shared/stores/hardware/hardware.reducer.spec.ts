import {
  hardwareSnapshotReceived,
  loadHardwareInfo,
  loadHardwareInfoFailure,
  loadHardwareInfoSuccess,
} from './hardware.action';
import { hardwareReducer, initialState } from './hardware.reducer';

describe('hardwareReducer', () => {
  it('sets loading true when loading starts', () => {
    const nextState = hardwareReducer(initialState, loadHardwareInfo());
    expect(nextState.loading).toBeTrue();
  });

  it('stores info when loading succeeds', () => {
    const nextState = hardwareReducer(
      initialState,
      loadHardwareInfoSuccess({
        info: {
          hostname: 'pc-1',
          os: 'windows',
          platform: 'windows',
          platformVersion: '11',
          kernelVersion: '10.0',
          uptimeSeconds: 42,
          cpu: {
            modelName: 'Intel',
            physicalCores: 6,
            logicalCores: 12,
            mhz: 2200,
          },
          memory: {
            totalBytes: 1024,
          },
          disks: [],
        },
      }),
    );

    expect(nextState.loading).toBeFalse();
    expect(nextState.info?.hostname).toBe('pc-1');
  });

  it('stores stream payload when snapshot is received', () => {
    const nextState = hardwareReducer(
      initialState,
      hardwareSnapshotReceived({
        snapshot: {
          timestamp: '2026-04-20T10:00:00Z',
          info: {
            hostname: 'pc-2',
            os: 'windows',
            platform: 'windows',
            platformVersion: '11',
            kernelVersion: '10.0',
            uptimeSeconds: 10,
            cpu: {
              modelName: 'AMD',
              physicalCores: 8,
              logicalCores: 16,
              mhz: 2800,
            },
            memory: {
              totalBytes: 2048,
            },
            disks: [],
          },
          usage: {
            cpuPercent: 24.2,
            memoryUsedBytes: 500,
            memoryTotalBytes: 2048,
            memoryUsedPercent: 25,
            disk: [],
            networkBytesSent: 1000,
            networkBytesRecv: 2000,
          },
          temperatures: [
            {
              sensor: 'cpu',
              temperatureC: 57.1,
            },
          ],
        },
      }),
    );

    expect(nextState.connected).toBeTrue();
    expect(nextState.usage?.cpuPercent).toBe(24.2);
    expect(nextState.temperatures.length).toBe(1);
  });

  it('stores errors when loading fails', () => {
    const nextState = hardwareReducer(
      initialState,
      loadHardwareInfoFailure({ error: 'boom' }),
    );

    expect(nextState.loading).toBeFalse();
    expect(nextState.error).toBe('boom');
  });
});
