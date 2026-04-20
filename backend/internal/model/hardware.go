package model

import "time"

// CPUInfo represents CPU characteristics.
type CPUInfo struct {
	ModelName     string  `json:"modelName"`
	PhysicalCores int     `json:"physicalCores"`
	LogicalCores  int     `json:"logicalCores"`
	Mhz           float64 `json:"mhz"`
}

// MemoryInfo represents RAM capacity.
type MemoryInfo struct {
	TotalBytes uint64 `json:"totalBytes"`
}

// DiskInfo represents disk hardware details.
type DiskInfo struct {
	Device     string `json:"device"`
	MountPoint string `json:"mountPoint"`
	FileSystem string `json:"fileSystem"`
	TotalBytes uint64 `json:"totalBytes"`
}

// HardwareInfo is mostly static machine information.
type HardwareInfo struct {
	Hostname        string     `json:"hostname"`
	OS              string     `json:"os"`
	Platform        string     `json:"platform"`
	PlatformVersion string     `json:"platformVersion"`
	KernelVersion   string     `json:"kernelVersion"`
	UptimeSeconds   uint64     `json:"uptimeSeconds"`
	CPU             CPUInfo    `json:"cpu"`
	Memory          MemoryInfo `json:"memory"`
	Disks           []DiskInfo `json:"disks"`
}

// DiskUsage represents runtime usage for a mounted disk.
type DiskUsage struct {
	MountPoint  string  `json:"mountPoint"`
	UsedBytes   uint64  `json:"usedBytes"`
	TotalBytes  uint64  `json:"totalBytes"`
	UsedPercent float64 `json:"usedPercent"`
}

// HardwareUsage represents dynamic utilization data.
type HardwareUsage struct {
	CPUPercent        float64     `json:"cpuPercent"`
	MemoryUsedBytes   uint64      `json:"memoryUsedBytes"`
	MemoryTotalBytes  uint64      `json:"memoryTotalBytes"`
	MemoryUsedPercent float64     `json:"memoryUsedPercent"`
	Disk              []DiskUsage `json:"disk"`
	NetworkBytesSent  uint64      `json:"networkBytesSent"`
	NetworkBytesRecv  uint64      `json:"networkBytesRecv"`
}

// HardwareTemperature represents current temperature for one sensor.
type HardwareTemperature struct {
	Sensor       string  `json:"sensor"`
	TemperatureC float64 `json:"temperatureC"`
}

// HardwareSnapshot combines static and dynamic telemetry for realtime streaming.
type HardwareSnapshot struct {
	Timestamp    time.Time             `json:"timestamp"`
	Info         HardwareInfo          `json:"info"`
	Usage        HardwareUsage         `json:"usage"`
	Temperatures []HardwareTemperature `json:"temperatures"`
}
