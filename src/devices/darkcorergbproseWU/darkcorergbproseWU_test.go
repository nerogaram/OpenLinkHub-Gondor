package darkcorergbproseWU

import (
	"OpenLinkHub/src/rgb"
	"testing"
	"time"
)

func TestStopAndStopDirtyDoNotPanicOnDoubleClose(t *testing.T) {
	d := &Device{
		Serial:          "TEST-MOUSE-SE-WU",
		Product:         "DARK CORE PRO SE USB",
		activeRgb:       rgb.Exit(),
		timerKeepAlive:  time.NewTicker(time.Hour),
		timer:           time.NewTicker(time.Hour),
		keepAliveChan:   make(chan struct{}),
		autoRefreshChan: make(chan struct{}),
	}

	d.StopDirty()
	d.StopDirty()
}
