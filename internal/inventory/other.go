//go:build !windows && !linux

package inventory

import (
	"context"
	"errors"
	"quelefalta/internal/model"
	"time"
)

func scanPlatform(ctx context.Context, inv *model.Inventory) {
	status(inv, "sistema", time.Now(), errors.New("sistema no compatible"))
}
func peakMemory() float64 { return 0 }
