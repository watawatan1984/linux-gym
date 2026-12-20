// Package loopdev prepares the host loop devices used as virtual disks in
// NAS scenarios. The devices themselves are attached at boot by a root
// oneshot unit (deploy/systemd/linuxgym-loopdev.service); this package
// only inspects and wipes them, which needs write access to the device
// node (granted to the service group by a udev rule) but no root.
package loopdev

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WipeBytes is how much is zeroed at each end of a device. It covers the
// partition table / GPT backup, every md superblock location (0.90/1.0 at
// the end, 1.1/1.2 at the start) and filesystem signatures.
const WipeBytes = 8 << 20

// Pool implements app.LoopPool.
type Pool struct {
	// Pattern is a printf pattern for device nodes, e.g. "/dev/loop%d".
	Pattern string
	// SysfsRoot is "/sys" in production (overridable for tests).
	SysfsRoot string
}

// DevicePath returns the device node of index.
func (p *Pool) DevicePath(i int) string { return fmt.Sprintf(p.Pattern, i) }

// ErrBusy means the kernel still holds the device (md array, dm, mount).
var ErrBusy = errors.New("loop device is in use on the host")

// Check verifies that the device is attached to a backing file and that
// nothing in the kernel holds it. A held device is never handed out: an
// md array assembled on it by the host (udev incremental assembly) or a
// stale mount would otherwise leak data between sessions.
func (p *Pool) Check(i int) error {
	name := filepath.Base(p.DevicePath(i))
	sys := filepath.Join(p.SysfsRoot, "block", name)
	if _, err := os.Stat(filepath.Join(sys, "loop", "backing_file")); err != nil {
		return fmt.Errorf("%s is not attached to a backing file: %w", name, err)
	}
	holders, err := os.ReadDir(filepath.Join(sys, "holders"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(holders) > 0 {
		return fmt.Errorf("%w: %s held by %s", ErrBusy, name, holders[0].Name())
	}
	return nil
}

// Wipe zeroes the head and tail of the device and syncs it.
func (p *Pool) Wipe(i int) error {
	if err := p.Check(i); err != nil {
		return err
	}
	f, err := os.OpenFile(p.DevicePath(i), os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if size < 2*WipeBytes {
		return fmt.Errorf("%s is too small (%d bytes)", p.DevicePath(i), size)
	}
	zero := make([]byte, 1<<20)
	for _, off := range []int64{0, size - WipeBytes} {
		for n := int64(0); n < WipeBytes; n += int64(len(zero)) {
			if _, err := f.WriteAt(zero, off+n); err != nil {
				return err
			}
		}
	}
	return f.Sync()
}
