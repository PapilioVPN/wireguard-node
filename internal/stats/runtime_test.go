package stats

import (
	"runtime"
	"testing"
	"time"
)

func TestRuntimeSampleMatchesGoCounterSemantics(t *testing.T) {
	var sampler RuntimeSampler
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := sampler.Read(time.Now().Add(-2 * time.Second))
	runtime.ReadMemStats(&after)
	if got.Goroutines == 0 || got.AllocBytes == 0 || got.SysBytes < got.AllocBytes || got.UptimeSeconds != 2 {
		t.Fatalf("invalid runtime sample: %+v", got)
	}
	if got.LiveObjects != got.Mallocs-got.Frees {
		t.Fatalf("inconsistent heap object counts: %+v", got)
	}
	for _, v := range []struct {
		name          string
		min, got, max uint64
	}{
		{"GC cycles", uint64(before.NumGC), got.GCCycles, uint64(after.NumGC)},
		{"total alloc", before.TotalAlloc, got.TotalAllocBytes, after.TotalAlloc},
		{"mallocs", before.Mallocs, got.Mallocs, after.Mallocs},
		{"frees", before.Frees, got.Frees, after.Frees},
		{"pause total", before.PauseTotalNs, got.PauseTotalNS, after.PauseTotalNs},
	} {
		if v.got < v.min || v.got > v.max {
			t.Errorf("%s = %d, want sample within [%d, %d]", v.name, v.got, v.min, v.max)
		}
	}
}
