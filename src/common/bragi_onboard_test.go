package common

import (
	"encoding/binary"
	"testing"
)

func TestPatchBragiOnboardDpiData(t *testing.T) {
	buf := make([]byte, bragiFileSize)
	buf[0], buf[1], buf[2], buf[3] = 0x3d, 0xd4, 0x10, 0x00

	// Populate stage entries: 0x23/0x24=800, 0x25/0x26=1500, 0x27/0x28=3000, 0x2d/0x2e=400
	entries := []struct {
		id  uint16
		val uint32
	}{
		{0x1f, 0x80000007},
		{0x23, 800}, {0x24, 800},
		{0x25, 1500}, {0x26, 1500},
		{0x27, 3000}, {0x28, 3000},
		{0x2d, 400}, {0x2e, 400},
	}
	for i, e := range entries {
		off := 4 + i*6
		binary.LittleEndian.PutUint16(buf[off:off+2], e.id)
		binary.LittleEndian.PutUint32(buf[off+2:off+6], e.val)
	}

	stages := map[int]uint16{0: 760, 1: 770, 2: 780, 3: 200}
	patched, changed := PatchBragiOnboardDpiData(buf, stages)
	if !changed {
		t.Fatal("expected patched to report changed=true")
	}

	// Verify idempotency on second pass
	if _, again := PatchBragiOnboardDpiData(patched, stages); again {
		t.Fatal("expected second pass with identical stages to report changed=false")
	}

	got := map[uint16]uint32{}
	for i := range entries {
		off := 4 + i*6
		id := binary.LittleEndian.Uint16(patched[off : off+2])
		got[id] = binary.LittleEndian.Uint32(patched[off+2 : off+6])
	}
	if got[0x23] != 760 || got[0x24] != 760 || got[0x25] != 770 || got[0x27] != 780 || got[0x2d] != 200 {
		t.Fatalf("unexpected patched DPI values: %+v", got)
	}
	if got[0x1f] != 0x80000007 {
		t.Fatalf("expected non-DPI property 0x1f preserved, got 0x%x", got[0x1f])
	}
}
