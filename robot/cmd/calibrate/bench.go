package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	channels = 4 // channels 0-3; everything else is unreachable from this tool
	lease    = 500 * time.Millisecond
	slew     = 20 // 0.25 us per 10 ms units = 500 us/s
	narrowLo = 1000.0
	narrowHi = 2000.0
	wideLo   = 600.0
	wideHi   = 2400.0
)

type driver interface {
	SetTarget(uint8, float64) error
	SetSpeed(uint8, uint16) error
	Off(uint8) error
	Position(uint8) (float64, error)
}

type servo struct {
	Channel  int     `json:"channel"`
	Role     string  `json:"role"`
	MinUS    float64 `json:"min_us"`
	CenterUS float64 `json:"center_us"`
	MaxUS    float64 `json:"max_us"`
	Reversed bool    `json:"reversed"`
}

// bench allows one powered channel at a time. Every off request advances the
// epoch, so a command that was in flight when STOP was pressed is rejected.
type bench struct {
	mu     sync.Mutex
	hw     driver
	path   string
	epoch  uint64
	active int // -1 when all channels are off
	target float64
	until  time.Time
	timer  *time.Timer
	fault  string
	servos []servo
}

var errStale = errors.New("stopped or superseded; power the servo again")

func newBench(hw driver, path string) (*bench, error) {
	b := &bench{hw: hw, path: path, active: -1}
	for i := range channels {
		b.servos = append(b.servos, servo{Channel: i, MinUS: narrowLo, CenterUS: 1500, MaxUS: narrowHi})
	}
	data, err := os.ReadFile(path)
	if err == nil {
		var saved []servo
		if err = json.Unmarshal(data, &saved); err == nil {
			err = validate(saved)
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		b.servos = saved
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return b, b.off()
}

func (b *bench) off() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.offLocked()
}

func (b *bench) offLocked() error {
	b.epoch++
	b.active, b.target = -1, 0
	if b.timer != nil {
		b.timer.Stop()
	}
	var errs []error
	for i := range channels {
		errs = append(errs, b.hw.Off(uint8(i)))
	}
	err := errors.Join(errs...)
	if err != nil {
		// Latched: an off request that failed cannot be assumed to have worked.
		b.fault = "OFF FAILED - switch off servo power. " + err.Error()
	}
	return err
}

func (b *bench) power(ch int, epoch uint64) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fault != "" {
		return errors.New(b.fault)
	}
	if ch < 0 || ch >= channels {
		return errors.New("channel must be 0-3")
	}
	if epoch != b.epoch {
		return errStale
	}
	if err := b.offLocked(); err != nil {
		return err
	}
	if err := b.hw.SetSpeed(uint8(ch), slew); err != nil {
		return b.failLocked(err)
	}
	b.active = ch
	return b.driveLocked(b.servos[ch].CenterUS)
}

func (b *bench) move(ch int, epoch uint64, us float64, wide bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if epoch != b.epoch || ch != b.active || b.active < 0 {
		return errStale
	}
	if !time.Now().Before(b.until) {
		_ = b.offLocked()
		return errStale
	}
	lo, hi := narrowLo, narrowHi
	if wide {
		lo, hi = wideLo, wideHi
	}
	if !(us >= lo && us <= hi) {
		return fmt.Errorf("pulse must be %.0f-%.0f us", lo, hi)
	}
	return b.driveLocked(us)
}

func (b *bench) driveLocked(us float64) error {
	if us != b.target {
		if err := b.hw.SetTarget(uint8(b.active), us); err != nil {
			return b.failLocked(err)
		}
		b.target = us
	}
	b.until = time.Now().Add(lease)
	if b.timer != nil {
		b.timer.Stop()
	}
	epoch, until := b.epoch, b.until
	b.timer = time.AfterFunc(lease, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.epoch == epoch && b.until.Equal(until) {
			_ = b.offLocked()
		}
	})
	return nil
}

func (b *bench) failLocked(err error) error {
	b.fault = "controller write failed; restart the calibrator. " + err.Error()
	return errors.Join(err, b.offLocked())
}

func validate(s []servo) error {
	if len(s) != channels {
		return errors.New("expected four channels")
	}
	seen := map[string]bool{}
	for i, v := range s {
		if v.Channel != i {
			return fmt.Errorf("channel %d out of order", v.Channel)
		}
		if !(v.MinUS >= wideLo && v.MinUS < v.CenterUS && v.CenterUS < v.MaxUS && v.MaxUS <= wideHi) {
			return fmt.Errorf("channel %d needs %.0f <= min < center < max <= %.0f", i, wideLo, wideHi)
		}
		switch v.Role {
		case "":
			continue
		case "camera_pan", "camera_tilt", "pointer_pan", "pointer_tilt":
		default:
			return fmt.Errorf("unknown role %q", v.Role)
		}
		if seen[v.Role] {
			return fmt.Errorf("%s is assigned twice", v.Role)
		}
		seen[v.Role] = true
	}
	return nil
}

func (b *bench) save(s []servo) error {
	if err := validate(s); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(b.path), ".servo-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(append(data, '\n'))
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), b.path); err != nil {
		return err
	}
	b.servos = append([]servo(nil), s...)
	return nil
}

type state struct {
	Epoch  uint64  `json:"epoch"`
	Active int     `json:"active"`
	Target float64 `json:"target"`
	Fault  string  `json:"fault"`
	Servos []servo `json:"servos"`
	Error  string  `json:"error,omitempty"`
}

func (b *bench) state() state {
	b.mu.Lock()
	defer b.mu.Unlock()
	return state{Epoch: b.epoch, Active: b.active, Target: b.target, Fault: b.fault, Servos: append([]servo(nil), b.servos...)}
}
