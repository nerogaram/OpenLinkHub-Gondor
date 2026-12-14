package darkcorergbproW

import (
	"OpenLinkHub/src/rgb"
	"testing"
	"time"
)

func TestSetConnectedFalseFastAndNonBlocking(t *testing.T) {
	d := &Device{
		Serial:    "TEST-MOUSE",
		Product:   "DARK CORE PRO",
		Connected: true,
		activeRgb: rgb.Exit(), // unconsumed Exit channel
	}

	start := time.Now()
	d.SetConnected(false)
	elapsed := time.Since(start)

	if d.IsConnected() {
		t.Fatal("expected mouse to be marked disconnected")
	}
	if elapsed > 200*time.Millisecond {
		t.Fatalf("SetConnected(false) took %v; expected immediate return without 1s sleep", elapsed)
	}
}

func TestStopInternalAndStopDirtyIdempotent(t *testing.T) {
	d := &Device{
		Serial:          "TEST-MOUSE",
		Product:         "DARK CORE PRO",
		Connected:       false,
		activeRgb:       rgb.Exit(),
		timer:           time.NewTicker(time.Hour),
		autoRefreshChan: make(chan struct{}),
	}

	d.StopInternal()
	d.StopDirty()
	d.StopInternal()
}
