package waste

import (
	"sync"
	"testing"
	"time"
)

func TestControlClamps(t *testing.T) {
	m := &machine{runtimePeriod: time.Second, maxControlValue: 100000}
	m.Control(200000)
	if m.busyTime.Load() != int64(time.Second) || m.idleTime.Load() != 0 {
		t.Fatal("upper clamp")
	}
	m.Control(-300000)
	if m.busyTime.Load() != 0 || m.idleTime.Load() != int64(time.Second) {
		t.Fatal("lower clamp")
	}
}
func TestWorkerControlAtomic(t *testing.T) {
	m := &machine{runtimePeriod: time.Second, maxControlValue: 100000}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 10000; i++ {
			m.busyTime.Load()
			m.idleTime.Load()
		}
	}()
	for i := 0; i < 10000; i++ {
		m.Control(1)
	}
	wg.Wait()
}
