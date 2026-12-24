package control

import (
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mattmc/tppv4/robot/config"
	"github.com/mattmc/tppv4/robot/internal/hardware/motor"
)

// pulses records the pulse on each channel; 0 means released.
type pulses struct{ us [4]float64 }

func (p *pulses) SetTarget(ch uint8, us float64) error            { p.us[ch] = us; return nil }
func (p *pulses) Off(ch uint8) error                              { p.us[ch] = 0; return nil }
func (p *pulses) SetServo(uint8, float64, float64, float64) error { panic("legacy servo path") }
func (p *pulses) SetLaser(uint8, bool) error                      { panic("switch output") }

func TestPointerParksUnlessControlled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := config.Config{Axes: map[string]config.Axis{}}
		for i, role := range []string{"camera_pan", "camera_tilt", "pointer_pan", "pointer_tilt"} {
			cfg.Axes[role] = config.Axis{Channel: i, Min: 1000, Center: 1500, Max: 2000}
		}
		hw := &pulses{}
		d := New(cfg, hw, &motor.NoOpMotorController{})
		if err := d.ParkPointer(); err != nil {
			t.Fatal(err)
		}
		parked := [2]float64{1500, 2000}
		check := func(when string, camera, pointer [2]float64) {
			t.Helper()
			synctest.Wait()
			d.mu.Lock()
			defer d.mu.Unlock()
			if got := [4]float64{camera[0], camera[1], pointer[0], pointer[1]}; hw.us != got {
				t.Fatalf("%s: pulses %v, want %v", when, hw.us, got)
			}
		}
		check("startup", [2]float64{}, parked)

		s := d.BeginSession()
		l := s.lease
		aim := func(kind string, pan, tilt int) {
			d.mu.Lock()
			defer d.mu.Unlock()
			l.Tick++
			now := time.Now()
			l.issued[l.Tick%history] = now
			d.aimLocked(l, kind, l.heartbeat, []byte(fmt.Sprintf(`{"pan":%d,"tilt":%d}`, pan, tilt)), now)
		}
		aim("camera_aim", 0, 0)
		for range 5 { // held joystick: repeated aims keep it there
			aim("pointer_aim", 90, -45)
			time.Sleep(period)
			check("held", [2]float64{1500, 1500}, [2]float64{2000, 1000})
		}
		time.Sleep(timeout)
		check("joystick released", [2]float64{1500, 1500}, parked)

		aim("pointer_aim", 90, -45)
		d.mu.Lock()
		d.halt()
		d.mu.Unlock()
		check("STOP", [2]float64{}, parked)

		aim("pointer_aim", 90, -45)
		s.Close()
		check("disconnect", [2]float64{}, parked)
		time.Sleep(time.Second)
		check("after disconnect", [2]float64{}, parked)
	})
}
