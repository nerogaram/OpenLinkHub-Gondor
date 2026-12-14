package slipstream

import (
	"sync"
	"testing"
	"time"
)

type fakeConnectedDevice struct {
	connected bool
}

func (f *fakeConnectedDevice) IsConnected() bool {
	return f.connected
}

func TestWakeGenerationCancelsStaleEvents(t *testing.T) {
	d := &Device{}
	const pid uint16 = 0x1b80

	gen1 := d.nextWakeGen(pid)
	if !d.isCurrentWakeGen(pid, gen1) {
		t.Fatalf("expected gen1 (%d) to be current", gen1)
	}

	gen2 := d.nextWakeGen(pid)
	if d.isCurrentWakeGen(pid, gen1) {
		t.Fatalf("expected gen1 (%d) to be superseded by gen2 (%d)", gen1, gen2)
	}
	if !d.isCurrentWakeGen(pid, gen2) {
		t.Fatalf("expected gen2 (%d) to be current", gen2)
	}

	// Concurrent stress under -race
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g := d.nextWakeGen(pid)
			_ = d.isCurrentWakeGen(pid, g)
		}()
	}
	wg.Wait()
}

func TestIsDeviceConnected(t *testing.T) {
	if isDeviceConnected(nil) {
		t.Fatal("expected nil device to report disconnected")
	}
	if isDeviceConnected(&fakeConnectedDevice{connected: false}) {
		t.Fatal("expected disconnected fake device to report false")
	}
	if !isDeviceConnected(&fakeConnectedDevice{connected: true}) {
		t.Fatal("expected connected fake device to report true")
	}
	if !isDeviceConnected(struct{}{}) {
		t.Fatal("expected device without IsConnected method to default to true")
	}
}

func TestStopAndStopDirtyIdempotent(t *testing.T) {
	d := &Device{
		Serial:         "TEST-SLIPSTREAM",
		Product:        "SLIPSTREAM",
		timerSleep:     time.NewTicker(time.Hour),
		timerKeepAlive: time.NewTicker(time.Hour),
		keepAliveChan:  make(chan struct{}),
		sleepChan:      make(chan struct{}),
	}

	// Calling StopDirty followed by StopDirty again must not panic with close of closed channel
	d.StopDirty()
	d.StopDirty()
}
