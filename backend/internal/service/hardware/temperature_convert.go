package hardware

func thermalZoneKelvinTenthsToCelsius(raw uint32) float64 {
	return (float64(raw) / 10.0) - 273.15
}
