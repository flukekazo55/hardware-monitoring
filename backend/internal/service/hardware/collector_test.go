package hardware

import (
	"math"
	"testing"

	"github.com/shirou/gopsutil/v3/host"
)

func TestThermalZoneKelvinTenthsToCelsius(t *testing.T) {
	testCases := []struct {
		name     string
		input    uint32
		expected float64
	}{
		{
			name:     "zero celsius",
			input:    2731,
			expected: -0.05,
		},
		{
			name:     "room temperature",
			input:    2981,
			expected: 24.95,
		},
		{
			name:     "high temperature",
			input:    3431,
			expected: 69.95,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := thermalZoneKelvinTenthsToCelsius(testCase.input)
			if math.Abs(result-testCase.expected) > 0.0001 {
				t.Fatalf("thermalZoneKelvinTenthsToCelsius(%d)=%f, want %f", testCase.input, result, testCase.expected)
			}
		})
	}
}

func TestNormalizeTemperatures(t *testing.T) {
	testCases := []struct {
		name         string
		input        []host.TemperatureStat
		expectedSize int
	}{
		{
			name: "filters empty values",
			input: []host.TemperatureStat{
				{SensorKey: "cpu", Temperature: 55.129},
				{SensorKey: "gpu", Temperature: 0},
			},
			expectedSize: 1,
		},
		{
			name: "sets fallback sensor name",
			input: []host.TemperatureStat{
				{SensorKey: "", Temperature: 40.5},
			},
			expectedSize: 1,
		},
		{
			name:         "empty collection",
			input:        []host.TemperatureStat{},
			expectedSize: 0,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := normalizeTemperatures(testCase.input)
			if len(result) != testCase.expectedSize {
				t.Fatalf("normalizeTemperatures() size=%d, want=%d", len(result), testCase.expectedSize)
			}
		})
	}
}

func TestNormalizeTemperatureCandidates(t *testing.T) {
	input := []temperatureCandidate{
		{Sensor: "CPU Package", Celsius: 55.129},
		{Sensor: "cpu package", Celsius: 56.000},
		{Sensor: "GPU", Celsius: 72.88},
		{Sensor: "bad", Celsius: 250.0},
		{Sensor: "", Celsius: 44.0},
	}

	result := normalizeTemperatureCandidates(input)

	if len(result) != 3 {
		t.Fatalf("normalizeTemperatureCandidates() size=%d, want=3", len(result))
	}

	if result[0].Sensor != "CPU Package" {
		t.Fatalf("unexpected first sensor: %s", result[0].Sensor)
	}

	if result[0].TemperatureC != 55.13 {
		t.Fatalf("unexpected cpu temperature: %f", result[0].TemperatureC)
	}

	if result[2].Sensor != "temperature-sensor" {
		t.Fatalf("expected fallback sensor name, got %s", result[2].Sensor)
	}
}

func TestNormalizeTemperatureProbeReading(t *testing.T) {
	testCases := []struct {
		name          string
		input         uint32
		expected      float64
		expectSuccess bool
	}{
		{
			name:          "zero value",
			input:         0,
			expectSuccess: false,
		},
		{
			name:          "kelvin-tenths format",
			input:         3050,
			expected:      31.85,
			expectSuccess: true,
		},
		{
			name:          "tenths celsius format",
			input:         650,
			expected:      65,
			expectSuccess: true,
		},
		{
			name:          "perf counter tenths celsius format",
			input:         348,
			expected:      34.8,
			expectSuccess: true,
		},
		{
			name:          "direct celsius format",
			input:         95,
			expected:      95,
			expectSuccess: true,
		},
		{
			name:          "invalid high value",
			input:         5000,
			expectSuccess: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			value, ok := normalizeTemperatureProbeReading(testCase.input)
			if ok != testCase.expectSuccess {
				t.Fatalf("normalizeTemperatureProbeReading(%d) success=%t, want=%t", testCase.input, ok, testCase.expectSuccess)
			}

			if !ok {
				return
			}

			if math.Abs(value-testCase.expected) > 0.001 {
				t.Fatalf("normalizeTemperatureProbeReading(%d)=%f, want=%f", testCase.input, value, testCase.expected)
			}
		})
	}
}

func TestNormalizeHighPrecisionPerformanceTemperature(t *testing.T) {
	testCases := []struct {
		name          string
		input         uint64
		expected      float64
		expectSuccess bool
	}{
		{
			name:          "zero value",
			input:         0,
			expectSuccess: false,
		},
		{
			name:          "hundredths celsius",
			input:         3492,
			expected:      34.92,
			expectSuccess: true,
		},
		{
			name:          "unreadable high value",
			input:         99999999,
			expectSuccess: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			value, ok := normalizeHighPrecisionPerformanceTemperature(testCase.input)
			if ok != testCase.expectSuccess {
				t.Fatalf("normalizeHighPrecisionPerformanceTemperature(%d) success=%t, want=%t", testCase.input, ok, testCase.expectSuccess)
			}

			if !ok {
				return
			}

			if math.Abs(value-testCase.expected) > 0.001 {
				t.Fatalf("normalizeHighPrecisionPerformanceTemperature(%d)=%f, want=%f", testCase.input, value, testCase.expected)
			}
		})
	}
}
