package darkcorergbproWU

import (
	"OpenLinkHub/src/rgb"
	"testing"
	"time"
)

func TestStopAndStopDirtyDoNotPanicOnDoubleClose(t *testing.T) {
	d := &Device{
		Serial:          "TEST-MOUSE-WU",
		Product:         "DARK CORE PRO USB",
		activeRgb:       rgb.Exit(),
		timerKeepAlive:  time.NewTicker(time.Hour),
		timer:           time.NewTicker(time.Hour),
		keepAliveChan:   make(chan struct{}),
		autoRefreshChan: make(chan struct{}),
	}

	// Regression test for journalctl Oct 29 / Nov 22 panic: close of closed channel
	d.StopDirty()
	d.StopDirty()
}
