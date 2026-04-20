//go:build !windows

package hardware

import (
	"context"
	"fmt"

	"github.com/fluke/check-hardware-windows/backend/internal/model"
)

func readWindowsThermalZones(ctx context.Context) ([]model.HardwareTemperature, error) {
	_ = ctx
	return nil, fmt.Errorf("windows thermal zones are not available on this OS")
}
