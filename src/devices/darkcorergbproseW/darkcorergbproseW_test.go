package darkcorergbproseW

import (
	"OpenLinkHub/src/rgb"
	"testing"
	"time"
)

func TestSetConnectedFalseFastAndNonBlocking(t *testing.T) {
	d := &Device{
		Serial:    "TEST-MOUSE-SE",
		Product:   "DARK CORE PRO SE",
		Connected: true,
		activeRgb: rgb.Exit(),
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
		Serial:          "TEST-MOUSE-SE",
		Product:         "DARK CORE PRO SE",
		Connected:       false,
		activeRgb:       rgb.Exit(),
		timer:           time.NewTicker(time.Hour),
		autoRefreshChan: make(chan struct{}),
	}

	d.StopInternal()
	d.StopDirty()
	d.StopInternal()
}
