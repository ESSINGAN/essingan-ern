package ern

import (
	"fmt"
	"log/slog"
	"os"
	"sync/atomic"
)

// PartitionEnv is the environment variable that holds the partition of the Hub
// a service runs on. The deploy is to render it into every service's container
// from the Hub's global.partition, the single source of truth for that Hub
// (proposed; a service calls FromEnv only once its deploy provides it).
const PartitionEnv = "ESSINGAN_PARTITION"

var (
	// configured is the partition set by Configure or FromEnv, nil until then.
	configured atomic.Pointer[string]
	// fallbackWarned makes Partition warn once per process about the fallback.
	fallbackWarned atomic.Bool
)

// Configure sets the partition the builders use for the whole process. It
// refuses an empty or invalid partition and then keeps the value configured
// before. It is safe for concurrent use and may be called again, which tests
// do; a service calls it, or FromEnv, once at startup.
func Configure(partition string) error {
	if partition == "" {
		return invalid("empty partition")
	}
	if !partitionRe.MatchString(partition) {
		return invalid("bad partition %q", partition)
	}
	configured.Store(&partition)
	return nil
}

// FromEnv configures the partition from ESSINGAN_PARTITION. It fails when the
// variable is unset, empty or invalid, and names the variable in the error.
func FromEnv() error {
	value, ok := os.LookupEnv(PartitionEnv)
	if !ok || value == "" {
		return fmt.Errorf("ern: %s is not set", PartitionEnv)
	}
	if err := Configure(value); err != nil {
		return fmt.Errorf("ern: %s: %w", PartitionEnv, err)
	}
	return nil
}

// Partition returns the configured partition. Until Configure or FromEnv has
// run, it returns DefaultPartition and logs one warning per process: that
// fallback is transitional and will be removed, after which an unconfigured
// process fails.
func Partition() string {
	if p := configured.Load(); p != nil {
		return *p
	}
	if fallbackWarned.CompareAndSwap(false, true) {
		slog.Warn("ern: no partition configured, falling back to "+DefaultPartition+
			"; call ern.FromEnv() at startup with "+PartitionEnv+" set: this fallback will be removed",
			"variable", PartitionEnv, "fallback", DefaultPartition)
	}
	return DefaultPartition
}
