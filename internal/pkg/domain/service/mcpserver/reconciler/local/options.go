package local

import "time"

// Options are the knobs of the in-process reconciler.
// @Config
type Options struct {
	Resync time.Duration `default:"5m" desc:"interval between full reconciliations when nothing changes"`
}
