package voidV2W

import (
	"OpenLinkHub/src/rgb"
	"testing"
	"time"
)

func TestSetConnectedFalseFastAndNonBlocking(t *testing.T) {
	d := &Device{
		Serial:    "TEST-VOID-V2",
		Product:   "VOID WIRELESS V2",
		Connected: true,
		activeRgb: rgb.Exit(),
	}

	start := time.Now()
	d.SetConnected(false)
	elapsed := time.Since(start)

	if d.IsConnected() {
		t.Fatal("expected headset to be marked disconnected")
	}
	if elapsed > 200*time.Millisecond {
		t.Fatalf("SetConnected(false) took %v; expected immediate return without 1s sleep", elapsed)
	}
}
