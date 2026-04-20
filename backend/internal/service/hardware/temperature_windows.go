//go:build windows

package hardware

import (
	"context"
	"fmt"
	"strings"

	"github.com/StackExchange/wmi"
	"github.com/fluke/check-hardware-windows/backend/internal/model"
)

type thermalZoneMeasurement struct {
	InstanceName       string
	CurrentTemperature uint32
}

type hardwareMonitorSensor struct {
	Name       string
	Identifier string
	SensorType string
	Value      float32
}

type win32TemperatureProbe struct {
	Name           string
	DeviceID       string
	CurrentReading uint32
}

type perfRawThermalZone struct {
	Name                     string
	Temperature              uint32
	HighPrecisionTemperature uint64
}

func readWindowsThermalZones(ctx context.Context) ([]model.HardwareTemperature, error) {
	_ = ctx

	candidates := make([]temperatureCandidate, 0, 24)
	sourceErrors := make([]string, 0, 5)

	libreSensors, libreErr := readHardwareMonitorSensors(`root\LibreHardwareMonitor`, "LibreHardwareMonitor")
	if libreErr != nil {
		sourceErrors = append(sourceErrors, libreErr.Error())
	} else {
		candidates = append(candidates, libreSensors...)
	}

	openSensors, openErr := readHardwareMonitorSensors(`root\OpenHardwareMonitor`, "OpenHardwareMonitor")
	if openErr != nil {
		sourceErrors = append(sourceErrors, openErr.Error())
	} else {
		candidates = append(candidates, openSensors...)
	}

	thermalZones, zoneErr := readACPIThermalZones()
	if zoneErr != nil {
		sourceErrors = append(sourceErrors, zoneErr.Error())
	} else {
		candidates = append(candidates, thermalZones...)
	}

	probeSensors, probeErr := readWin32TemperatureProbes()
	if probeErr != nil {
		sourceErrors = append(sourceErrors, probeErr.Error())
	} else {
		candidates = append(candidates, probeSensors...)
	}

	perfRawSensors, perfRawErr := readPerfRawThermalZones()
	if perfRawErr != nil {
		sourceErrors = append(sourceErrors, perfRawErr.Error())
	} else {
		candidates = append(candidates, perfRawSensors...)
	}

	normalized := normalizeTemperatureCandidates(candidates)
	if len(normalized) > 0 {
		return normalized, nil
	}

	if len(sourceErrors) == 0 {
		return nil, fmt.Errorf("no readable temperature sensors from windows WMI")
	}

	return nil, fmt.Errorf(strings.Join(sourceErrors, "; "))
}

func readHardwareMonitorSensors(namespace string, sourceName string) ([]temperatureCandidate, error) {
	var sensors []hardwareMonitorSensor
	query := "SELECT Name, Identifier, SensorType, Value FROM Sensor WHERE SensorType = 'Temperature'"
	if err := wmi.QueryNamespace(query, &sensors, namespace); err != nil {
		return nil, fmt.Errorf("%s namespace query failed: %w", sourceName, err)
	}

	candidates := make([]temperatureCandidate, 0, len(sensors))
	for _, sensor := range sensors {
		if !strings.EqualFold(strings.TrimSpace(sensor.SensorType), "Temperature") {
			continue
		}

		sensorName := strings.TrimSpace(sensor.Name)
		if sensorName == "" {
			sensorName = strings.TrimSpace(sensor.Identifier)
		}
		if sensorName == "" {
			sensorName = "temperature-sensor"
		}

		candidates = append(candidates, temperatureCandidate{
			Sensor:  sourceName + " - " + sensorName,
			Celsius: float64(sensor.Value),
		})
	}

	return candidates, nil
}

func readACPIThermalZones() ([]temperatureCandidate, error) {
	var measurements []thermalZoneMeasurement
	query := wmi.CreateQuery(&measurements, "")
	if err := wmi.QueryNamespace(query, &measurements, `root\wmi`); err != nil {
		return nil, fmt.Errorf("query root\\wmi MSAcpi_ThermalZoneTemperature: %w", err)
	}

	candidates := make([]temperatureCandidate, 0, len(measurements))
	for _, measurement := range measurements {
		if measurement.CurrentTemperature == 0 {
			continue
		}

		celsius := thermalZoneKelvinTenthsToCelsius(measurement.CurrentTemperature)
		sensorName := strings.TrimSpace(measurement.InstanceName)
		if sensorName == "" {
			sensorName = "thermal-zone"
		}

		candidates = append(candidates, temperatureCandidate{
			Sensor:  "ACPI - " + sensorName,
			Celsius: celsius,
		})
	}

	return candidates, nil
}

func readWin32TemperatureProbes() ([]temperatureCandidate, error) {
	var probes []win32TemperatureProbe
	query := "SELECT Name, DeviceID, CurrentReading FROM Win32_TemperatureProbe"
	if err := wmi.QueryNamespace(query, &probes, `root\cimv2`); err != nil {
		return nil, fmt.Errorf("query root\\cimv2 Win32_TemperatureProbe: %w", err)
	}

	candidates := make([]temperatureCandidate, 0, len(probes))
	for _, probe := range probes {
		celsius, ok := normalizeTemperatureProbeReading(probe.CurrentReading)
		if !ok {
			continue
		}

		sensorName := strings.TrimSpace(probe.Name)
		if sensorName == "" {
			sensorName = strings.TrimSpace(probe.DeviceID)
		}
		if sensorName == "" {
			sensorName = "temperature-probe"
		}

		candidates = append(candidates, temperatureCandidate{
			Sensor:  "Win32Probe - " + sensorName,
			Celsius: celsius,
		})
	}

	return candidates, nil
}

func readPerfRawThermalZones() ([]temperatureCandidate, error) {
	var zones []perfRawThermalZone
	query := "SELECT Name, Temperature, HighPrecisionTemperature FROM Win32_PerfRawData_Counters_ThermalZoneInformation"
	if err := wmi.QueryNamespace(query, &zones, `root\cimv2`); err != nil {
		return nil, fmt.Errorf("query root\\cimv2 Win32_PerfRawData_Counters_ThermalZoneInformation: %w", err)
	}

	candidates := make([]temperatureCandidate, 0, len(zones))
	for _, zone := range zones {
		sensorName := strings.TrimSpace(zone.Name)
		if sensorName == "" {
			sensorName = "thermal-zone"
		}

		if celsius, ok := normalizeTemperatureProbeReading(zone.Temperature); ok {
			candidates = append(candidates, temperatureCandidate{
				Sensor:  "PerfRaw - " + sensorName,
				Celsius: celsius,
			})
			continue
		}

		if celsius, ok := normalizeHighPrecisionPerformanceTemperature(zone.HighPrecisionTemperature); ok {
			candidates = append(candidates, temperatureCandidate{
				Sensor:  "PerfRaw - " + sensorName + " (high-precision)",
				Celsius: celsius,
			})
		}
	}

	return candidates, nil
}
