package rgb

import (
	"testing"
	"time"
)

func TestActiveRGBStopDoesNotDeadlockWithoutReader(t *testing.T) {
	r := Exit()
	done := make(chan struct{})
	go func() {
		r.Stop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(250 * time.Millisecond):
		t.Fatal("ActiveRGB.Stop() deadlocked with no reader on Exit channel")
	}
}

func TestActiveRGBStopIsIdempotentAndNilSafe(t *testing.T) {
	var nilRGB *ActiveRGB
	nilRGB.Stop()

	empty := &ActiveRGB{}
	empty.Stop()

	r := Exit()
	r.Stop()
	r.Stop()
}
