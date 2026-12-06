package main

import "testing"

// TestCpuAtStaysInPercentRange guards the regression where a hand-rolled
// sine approximation diverged and produced CPU values of several hundred
// percent, making the auto-scaled chart rescale (jitter) on every tick.
func TestCpuAtStaysInPercentRange(t *testing.T) {
	for tick := 0; tick < 10000; tick++ {
		v := cpuAt(tick)
		if v < 0 || v > 100 {
			t.Fatalf("cpuAt(%d) = %v, want within 0..100", tick, v)
		}
	}
}

// TestPushSampleScrolls checks the history keeps the newest historyLen
// samples in order.
func TestPushSampleScrolls(t *testing.T) {
	var hist []float32
	for i := 0; i < historyLen+10; i++ {
		hist = pushSample(hist, float32(i))
	}
	if len(hist) != historyLen {
		t.Fatalf("len = %d, want %d", len(hist), historyLen)
	}
	if hist[0] != 10 || hist[len(hist)-1] != float32(historyLen+9) {
		t.Fatalf("window = [%v ... %v], want [10 ... %d]", hist[0], hist[len(hist)-1], historyLen+9)
	}
}
