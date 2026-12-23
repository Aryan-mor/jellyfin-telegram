package version

import (
	"context"
	"log/slog"
	"time"
)

const (
	autoEvery = 6 * time.Hour
	autoWait  = 2 * time.Minute
)

// Auto is one background auto-update pass.
type Auto struct {
	Enabled func() bool
	Playing func() bool
	Apply   func(context.Context) error
	Log     *slog.Logger
}

// TryAuto applies a waiting update when auto-update is on and nothing is playing.
// It reports whether an update was installed.
func TryAuto(ctx context.Context, o Auto) (bool, error) {
	if o.Enabled == nil || !o.Enabled() {
		return false, nil
	}
	if o.Playing != nil && o.Playing() {
		return false, nil
	}
	info := Check(ctx)
	if !info.Available {
		return false, nil
	}
	if o.Apply == nil {
		return false, nil
	}
	if err := o.Apply(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// RunAuto checks for a release after a short wait, then every 6 hours, until ctx ends.
func RunAuto(ctx context.Context, o Auto) {
	timer := time.NewTimer(autoWait)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			applied, err := TryAuto(ctx, o)
			if err != nil && o.Log != nil {
				o.Log.Warn("automatic update failed", "err", err)
			}
			if applied && o.Log != nil {
				o.Log.Info("automatic update installed")
			}
			timer.Reset(autoEvery)
		}
	}
}
