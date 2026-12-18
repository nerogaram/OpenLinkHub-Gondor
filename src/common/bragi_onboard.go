package common

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// BragiOnboardDpiFileID is the Bragi hardware profile HW1 property-table file ID.
const BragiOnboardDpiFileID uint16 = 0x6d63

const bragiFileSize = 100

// PatchBragiOnboardDpiData updates DPI stage entries (Stage 1-3 + Sniper) inside a 100-byte 0x6d63 Bragi table.
func PatchBragiOnboardDpiData(data []byte, stages map[int]uint16) ([]byte, bool) {
	if len(data) < bragiFileSize || len(stages) == 0 {
		return nil, false
	}

	propMap := make(map[uint16]uint32, 8)
	if v, ok := stages[0]; ok {
		propMap[0x23] = uint32(v)
		propMap[0x24] = uint32(v)
	}
	if v, ok := stages[1]; ok {
		propMap[0x25] = uint32(v)
		propMap[0x26] = uint32(v)
	}
	if v, ok := stages[2]; ok {
		propMap[0x27] = uint32(v)
		propMap[0x28] = uint32(v)
	}
	if v, ok := stages[3]; ok {
		propMap[0x2d] = uint32(v)
		propMap[0x2e] = uint32(v)
	}
	if len(propMap) == 0 {
		return nil, false
	}

	out := make([]byte, bragiFileSize)
	copy(out, data[:bragiFileSize])

	changed := false
	for i := 0; i < 16; i++ {
		off := 4 + i*6
		propID := binary.LittleEndian.Uint16(out[off : off+2])
		if target, ok := propMap[propID]; ok {
			cur := binary.LittleEndian.Uint32(out[off+2 : off+6])
			if cur != target {
				binary.LittleEndian.PutUint32(out[off+2:off+6], target)
				changed = true
			}
		}
	}
	return out, changed
}

// SyncBragiOnboardDPI reads 0x6d63 from the mouse, updates DPI stages if needed, and writes it back to onboard flash.
func SyncBragiOnboardDPI(
	xfer func(endpoint, buffer []byte) ([]byte, error),
	stages map[int]uint16,
) error {
	if xfer == nil {
		return errors.New("nil transfer function")
	}

	openCmd := []byte{0x0d, 0x01, byte(BragiOnboardDpiFileID & 0xff), byte(BragiOnboardDpiFileID >> 8)}
	closeCmd := []byte{0x05, 0x01, 0x01}

	resp, err := xfer(openCmd, nil)
	if err != nil {
		return fmt.Errorf("open 0x%04x for read: %w", BragiOnboardDpiFileID, err)
	}
	if len(resp) < 3 || resp[2] != 0x00 {
		return fmt.Errorf("open 0x%04x rejected (status=0x%02x)", BragiOnboardDpiFileID, resp[2])
	}

	c0, err0 := xfer([]byte{0x08, 0x01}, nil)
	c1, err1 := xfer([]byte{0x08, 0x01}, nil)
	_, _ = xfer(closeCmd, nil)
	if err0 != nil || err1 != nil || len(c0) < 64 || len(c1) < 42 {
		return fmt.Errorf("read 0x%04x failed: err0=%v err1=%v", BragiOnboardDpiFileID, err0, err1)
	}

	raw := make([]byte, 0, bragiFileSize)
	raw = append(raw, c0[3:64]...)
	raw = append(raw, c1[3:42]...)

	patched, changed := PatchBragiOnboardDpiData(raw, stages)
	if !changed {
		return nil
	}

	resp, err = xfer(openCmd, nil)
	if err != nil {
		return fmt.Errorf("open 0x%04x for write: %w", BragiOnboardDpiFileID, err)
	}
	if len(resp) < 3 || resp[2] != 0x00 {
		return fmt.Errorf("open 0x%04x for write rejected (status=0x%02x)", BragiOnboardDpiFileID, resp[2])
	}

	firstBuf := make([]byte, 4+57)
	binary.LittleEndian.PutUint16(firstBuf[0:2], uint16(len(patched)))
	copy(firstBuf[4:], patched[:57])

	w0, err := xfer([]byte{0x06, 0x01}, firstBuf)
	if err != nil || len(w0) < 3 || w0[2] != 0x00 {
		_, _ = xfer(closeCmd, nil)
		return fmt.Errorf("write chunk 0 failed: %w", err)
	}

	w1, err := xfer([]byte{0x07, 0x01}, patched[57:])
	_, _ = xfer(closeCmd, nil)
	if err != nil || len(w1) < 3 || w1[2] != 0x00 {
		return fmt.Errorf("write chunk 1 failed: %w", err)
	}
	return nil
}
