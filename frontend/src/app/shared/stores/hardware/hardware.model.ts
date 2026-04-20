export interface ApiResponse<T> {
  message?: string;
  data?: T;
  error?: string;
}

export interface CpuInfo {
  modelName: string;
  physicalCores: number;
  logicalCores: number;
  mhz: number;
}

export interface MemoryInfo {
  totalBytes: number;
}

export interface DiskInfo {
  device: string;
  mountPoint: string;
  fileSystem: string;
  totalBytes: number;
}

export interface HardwareInfo {
  hostname: string;
  os: string;
  platform: string;
  platformVersion: string;
  kernelVersion: string;
  uptimeSeconds: number;
  cpu: CpuInfo;
  memory: MemoryInfo;
  disks: DiskInfo[];
}

export interface DiskUsage {
  mountPoint: string;
  usedBytes: number;
  totalBytes: number;
  usedPercent: number;
}

export interface HardwareUsage {
  cpuPercent: number;
  memoryUsedBytes: number;
  memoryTotalBytes: number;
  memoryUsedPercent: number;
  disk: DiskUsage[];
  networkBytesSent: number;
  networkBytesRecv: number;
}

export interface HardwareTemperature {
  sensor: string;
  temperatureC: number;
}

export interface HardwareSnapshot {
  timestamp: string;
  info: HardwareInfo;
  usage: HardwareUsage;
  temperatures: HardwareTemperature[];
}

export interface HardwareState {
  info: HardwareInfo | null;
  usage: HardwareUsage | null;
  temperatures: HardwareTemperature[];
  loading: boolean;
  connected: boolean;
  error: string | null;
  lastUpdated: string | null;
}
