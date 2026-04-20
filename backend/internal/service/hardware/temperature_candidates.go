package hardware

import (
	"math"
	"slices"
	"strings"

	"github.com/fluke/check-hardware-windows/backend/internal/model"
)

type temperatureCandidate struct {
	Sensor  string
	Celsius float64
}

func normalizeTemperatureCandidates(candidates []temperatureCandidate) []model.HardwareTemperature {
	temperatures := make([]model.HardwareTemperature, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))

	for _, candidate := range candidates {
		if !isReadableTemperature(candidate.Celsius) {
			continue
		}

		sensorName := strings.TrimSpace(candidate.Sensor)
		if sensorName == "" {
			sensorName = "temperature-sensor"
		}

		key := strings.ToLower(sensorName)
		if _, duplicated := seen[key]; duplicated {
			continue
		}

		seen[key] = struct{}{}
		temperatures = append(temperatures, model.HardwareTemperature{
			Sensor:       sensorName,
			TemperatureC: round2(candidate.Celsius),
		})
	}

	slices.SortFunc(temperatures, func(a model.HardwareTemperature, b model.HardwareTemperature) int {
		return strings.Compare(a.Sensor, b.Sensor)
	})

	return temperatures
}

func isReadableTemperature(value float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return false
	}

	return value > 0 && value <= 200
}

func normalizeTemperatureProbeReading(raw uint32) (float64, bool) {
	if raw == 0 {
		return 0, false
	}

	if raw >= 1000 {
		celsius := thermalZoneKelvinTenthsToCelsius(raw)
		if isReadableTemperature(celsius) {
			return celsius, true
		}
	}

	if raw >= 200 {
		celsius := float64(raw) / 10.0
		if isReadableTemperature(celsius) {
			return celsius, true
		}
	}

	celsius := float64(raw)
	if !isReadableTemperature(celsius) {
		return 0, false
	}

	return celsius, true
}

func normalizeHighPrecisionPerformanceTemperature(raw uint64) (float64, bool) {
	if raw == 0 {
		return 0, false
	}

	scaledHundredths := float64(raw) / 100.0
	if isReadableTemperature(scaledHundredths) {
		return scaledHundredths, true
	}

	scaledTenths := float64(raw) / 10.0
	if isReadableTemperature(scaledTenths) {
		return scaledTenths, true
	}

	asKelvinTenths := thermalZoneKelvinTenthsToCelsius(uint32(raw))
	if isReadableTemperature(asKelvinTenths) {
		return asKelvinTenths, true
	}

	return 0, false
}
