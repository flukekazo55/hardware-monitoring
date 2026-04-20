package hardware

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fluke/check-hardware-windows/backend/internal/model"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// Collector reads machine hardware information and usage metrics.
type Collector struct {
	mu   sync.RWMutex
	info model.HardwareInfo
}

// NewCollector initializes a Collector with static hardware info.
func NewCollector(ctx context.Context) (*Collector, error) {
	info, err := collectHardwareInfo(ctx)
	if err != nil {
		return nil, fmt.Errorf("collect hardware info: %w", err)
	}

	return &Collector{info: info}, nil
}

// Info returns static hardware information.
func (c *Collector) Info(ctx context.Context) (model.HardwareInfo, error) {
	c.mu.RLock()
	info := c.info
	c.mu.RUnlock()

	if info.Hostname != "" {
		return info, nil
	}

	reloaded, err := collectHardwareInfo(ctx)
	if err != nil {
		return model.HardwareInfo{}, fmt.Errorf("reload hardware info: %w", err)
	}

	c.mu.Lock()
	c.info = reloaded
	c.mu.Unlock()

	return reloaded, nil
}

// Snapshot returns a realtime hardware payload for WebSocket clients.
func (c *Collector) Snapshot(ctx context.Context) (model.HardwareSnapshot, error) {
	info, err := c.Info(ctx)
	if err != nil {
		return model.HardwareSnapshot{}, fmt.Errorf("get info: %w", err)
	}

	usage, err := collectHardwareUsage(ctx, info.Disks)
	if err != nil {
		return model.HardwareSnapshot{}, fmt.Errorf("collect usage: %w", err)
	}

	temperatures, tempErr := collectTemperatures(ctx)
	if tempErr != nil {
		temperatures = []model.HardwareTemperature{}
	}

	return model.HardwareSnapshot{
		Timestamp:    time.Now().UTC(),
		Info:         info,
		Usage:        usage,
		Temperatures: temperatures,
	}, nil
}

func collectHardwareInfo(ctx context.Context) (model.HardwareInfo, error) {
	hostInfo, err := host.InfoWithContext(ctx)
	if err != nil {
		return model.HardwareInfo{}, fmt.Errorf("host info: %w", err)
	}

	cpuStats, err := cpu.InfoWithContext(ctx)
	if err != nil {
		return model.HardwareInfo{}, fmt.Errorf("cpu info: %w", err)
	}

	physicalCores, err := cpu.CountsWithContext(ctx, false)
	if err != nil {
		return model.HardwareInfo{}, fmt.Errorf("cpu physical core count: %w", err)
	}

	logicalCores, err := cpu.CountsWithContext(ctx, true)
	if err != nil {
		return model.HardwareInfo{}, fmt.Errorf("cpu logical core count: %w", err)
	}

	memoryInfo, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return model.HardwareInfo{}, fmt.Errorf("memory info: %w", err)
	}

	disks, err := collectDiskInfo(ctx)
	if err != nil {
		return model.HardwareInfo{}, fmt.Errorf("disk info: %w", err)
	}

	cpuInfo := model.CPUInfo{
		PhysicalCores: physicalCores,
		LogicalCores:  logicalCores,
	}

	if len(cpuStats) > 0 {
		cpuInfo.ModelName = cpuStats[0].ModelName
		cpuInfo.Mhz = round2(cpuStats[0].Mhz)
	}

	return model.HardwareInfo{
		Hostname:        hostInfo.Hostname,
		OS:              hostInfo.OS,
		Platform:        hostInfo.Platform,
		PlatformVersion: hostInfo.PlatformVersion,
		KernelVersion:   hostInfo.KernelVersion,
		UptimeSeconds:   hostInfo.Uptime,
		CPU:             cpuInfo,
		Memory:          model.MemoryInfo{TotalBytes: memoryInfo.Total},
		Disks:           disks,
	}, nil
}

func collectDiskInfo(ctx context.Context) ([]model.DiskInfo, error) {
	partitions, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("disk partitions: %w", err)
	}

	seenMounts := make(map[string]struct{})
	disks := make([]model.DiskInfo, 0, len(partitions))

	for _, partition := range partitions {
		mount := strings.TrimSpace(partition.Mountpoint)
		if mount == "" {
			continue
		}

		if _, alreadyAdded := seenMounts[mount]; alreadyAdded {
			continue
		}

		usage, usageErr := disk.UsageWithContext(ctx, mount)
		if usageErr != nil || usage.Total == 0 {
			continue
		}

		seenMounts[mount] = struct{}{}
		disks = append(disks, model.DiskInfo{
			Device:     partition.Device,
			MountPoint: mount,
			FileSystem: partition.Fstype,
			TotalBytes: usage.Total,
		})
	}

	if len(disks) == 0 {
		if usage, usageErr := disk.UsageWithContext(ctx, "C:"); usageErr == nil && usage.Total > 0 {
			disks = append(disks, model.DiskInfo{
				Device:     "C:",
				MountPoint: "C:",
				FileSystem: "NTFS",
				TotalBytes: usage.Total,
			})
		}
	}

	slices.SortFunc(disks, func(a model.DiskInfo, b model.DiskInfo) int {
		return strings.Compare(a.MountPoint, b.MountPoint)
	})

	return disks, nil
}

func collectHardwareUsage(ctx context.Context, disks []model.DiskInfo) (model.HardwareUsage, error) {
	cpuPercentages, err := cpu.PercentWithContext(ctx, 500*time.Millisecond, false)
	if err != nil {
		return model.HardwareUsage{}, fmt.Errorf("cpu percent: %w", err)
	}

	memoryStats, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return model.HardwareUsage{}, fmt.Errorf("memory usage: %w", err)
	}

	diskUsage := make([]model.DiskUsage, 0, len(disks))
	for _, diskInfo := range disks {
		usage, usageErr := disk.UsageWithContext(ctx, diskInfo.MountPoint)
		if usageErr != nil || usage.Total == 0 {
			continue
		}

		diskUsage = append(diskUsage, model.DiskUsage{
			MountPoint:  diskInfo.MountPoint,
			UsedBytes:   usage.Used,
			TotalBytes:  usage.Total,
			UsedPercent: round2(usage.UsedPercent),
		})
	}

	netStats, err := net.IOCountersWithContext(ctx, false)
	if err != nil {
		return model.HardwareUsage{}, fmt.Errorf("network usage: %w", err)
	}

	var cpuPercent float64
	if len(cpuPercentages) > 0 {
		cpuPercent = round2(cpuPercentages[0])
	}

	usage := model.HardwareUsage{
		CPUPercent:        cpuPercent,
		MemoryUsedBytes:   memoryStats.Used,
		MemoryTotalBytes:  memoryStats.Total,
		MemoryUsedPercent: round2(memoryStats.UsedPercent),
		Disk:              diskUsage,
	}

	if len(netStats) > 0 {
		usage.NetworkBytesSent = netStats[0].BytesSent
		usage.NetworkBytesRecv = netStats[0].BytesRecv
	}

	return usage, nil
}

func collectTemperatures(ctx context.Context) ([]model.HardwareTemperature, error) {
	sensorStats, err := host.SensorsTemperaturesWithContext(ctx)
	if err == nil && len(sensorStats) > 0 {
		normalized := normalizeTemperatures(sensorStats)
		if len(normalized) > 0 {
			return normalized, nil
		}
	}

	fallback, fallbackErr := readWindowsThermalZones(ctx)
	if fallbackErr == nil && len(fallback) > 0 {
		return fallback, nil
	}

	if fallbackErr != nil {
		return nil, fmt.Errorf("no readable temperature sensors from gopsutil and windows sources: %w", fallbackErr)
	}

	return nil, fmt.Errorf("no readable temperature sensors found")
}

func normalizeTemperatures(sensorStats []host.TemperatureStat) []model.HardwareTemperature {
	candidates := make([]temperatureCandidate, 0, len(sensorStats))
	for _, sensor := range sensorStats {
		name := strings.TrimSpace(sensor.SensorKey)
		candidates = append(candidates, temperatureCandidate{
			Sensor:  name,
			Celsius: sensor.Temperature,
		})
	}

	return normalizeTemperatureCandidates(candidates)
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}
