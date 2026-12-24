package control

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"sync"
	"time"

	"github.com/mattmc/tppv4/robot/config"

	"github.com/mattmc/tppv4/robot/internal/hardware/motor"
	"github.com/pion/webrtc/v4"
)

// cmd is the generic envelope for all pilot→robot data channel messages.
type cmd struct {
	heartbeat
	Type string  `json:"type"`
	Pan  float64 `json:"pan"`
	Tilt float64 `json:"tilt"`
}

// statusMsg is sent back to the pilot on the reliable status channel.
type statusMsg struct {
	Type  string `json:"type"`
	Laser bool   `json:"laser"`
}

type outputs interface {
	SetTarget(uint8, float64) error
	SetServo(uint8, float64, float64, float64) error
	SetLaser(uint8, bool) error
	Off(uint8) error
}

// Dispatcher routes WebRTC data channel messages to hardware controllers.
type Dispatcher struct {
	mu       sync.Mutex
	drive    *driveLease
	shutdown bool
	cfg      config.Config
	maestro  outputs
	motors   motor.MotorController
	statusDC *webrtc.DataChannel

	// current servo state (degrees)
	panDeg  float64
	tiltDeg float64
	laserOn bool
}

// New creates a Dispatcher. statusDC may be nil during initial setup (set later via SetStatusChannel).
func New(cfg config.Config, m outputs, mc motor.MotorController) *Dispatcher {
	return &Dispatcher{
		cfg:     cfg,
		maestro: m,
		motors:  mc,
	}
}

// A session owns one set of callbacks. Revocation and hardware writes share
// a lock so a callback queued by an old peer cannot drive a new session.
type Session struct {
	d     *Dispatcher
	lease *driveLease
}

func (d *Dispatcher) BeginSession() *Session {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.shutdown || d.drive != nil {
		return nil
	}
	d.drive = &driveLease{done: make(chan struct{})}
	return &Session{d, d.drive}
}

func (s *Session) Close() {
	d := s.d
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.drive == s.lease {
		if err := d.revokeLocked(); err != nil {
			log.Printf("control: session stop: %v", err)
		}
	}
}

// SetStatusChannel registers the reliable data channel used to send state back to the pilot.
func (s *Session) SetStatusChannel(dc *webrtc.DataChannel) {
	d := s.d
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.drive == s.lease {
		d.statusDC = dc
	}
}

// HandleServoChannel wires an unreliable data channel to servo commands.
func (s *Session) HandleServoChannel(dc *webrtc.DataChannel) {
	d := s.d
	dc.OnOpen(func() {
		log.Printf("control: servo channel open")
	})
	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		d.mu.Lock()
		defer d.mu.Unlock()
		var c cmd
		if err := json.Unmarshal(msg.Data, &c); err != nil {
			log.Printf("control: bad servo message: %v", err)
			return
		}
		l := s.lease
		now := time.Now()
		if d.drive != l || !now.Before(l.deadline) {
			return
		}
		if d.cfg.Axes != nil {
			var pose struct{ Pan, Tilt *float64 }
			if json.Unmarshal(msg.Data, &pose) != nil || pose.Pan == nil || pose.Tilt == nil {
				return
			}
			role := "camera"
			last := &l.servoTick
			switch c.Type {
			case "camera_aim":
			case "pointer_aim":
				role = "pointer"
				last = &l.pointerTick
			default:
				return
			}
			if !l.fresh(c.heartbeat, *last, now) || math.Abs(c.Pan) > 90 || math.Abs(c.Tilt) > 45 {
				return
			}
			*last = c.Tick
			pan, tilt := d.cfg.Axes[role+"_pan"], d.cfg.Axes[role+"_tilt"]
			err := d.maestro.SetTarget(uint8(pan.Channel), pan.Pulse(c.Pan/90))
			if err == nil {
				err = d.maestro.SetTarget(uint8(tilt.Channel), tilt.Pulse(c.Tilt/45))
			}
			if err == nil && l.aimLogged[role] != l.Epoch+1 {
				if l.aimLogged == nil {
					l.aimLogged = map[string]uint64{}
				}
				l.aimLogged[role] = l.Epoch + 1
				log.Printf("aim: %s ch%d=%.0fus ch%d=%.0fus", role, pan.Channel, pan.Pulse(c.Pan/90), tilt.Channel, tilt.Pulse(c.Tilt/45))
			}
			if err != nil {
				log.Printf("aim failed: %v", err)
				d.shutdown = true
				_ = d.revokeLocked()
			}
			return
		}
		if !l.fresh(c.heartbeat, l.servoTick, now) {
			return
		}
		l.servoTick = c.Tick
		switch c.Type {
		case "servo":
			d.panDeg = clampAngle(c.Pan, -90, 90)
			d.tiltDeg = clampAngle(c.Tilt, -45, 45)
		case "servo_delta":
			d.panDeg = clampAngle(d.panDeg+c.Pan, -90, 90)
			d.tiltDeg = clampAngle(d.tiltDeg+c.Tilt, -45, 45)
		case "center_head":
			d.panDeg = 0
			d.tiltDeg = 0
		default:
			return
		}
		// log.Printf("control: servo pan=%.1f° tilt=%.1f°", d.panDeg, d.tiltDeg)
		if err := d.maestro.SetServo(
			uint8(d.cfg.MaestroPanChannel), d.panDeg,
			d.cfg.PanMinUS, d.cfg.PanMaxUS,
		); err != nil {
			log.Printf("control: maestro pan: %v", err)
		}
		if err := d.maestro.SetServo(
			uint8(d.cfg.MaestroTiltChannel), d.tiltDeg,
			d.cfg.TiltMinUS, d.cfg.TiltMaxUS,
		); err != nil {
			log.Printf("control: maestro tilt: %v", err)
		}
	})
}

// The reliable channel is stop-only until the physical interlock is verified.
// Never accept laser-on or aiming from old clients, including buffered packets.
func (s *Session) HandleLaserChannel(dc *webrtc.DataChannel) {
	d := s.d
	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		var c cmd
		if json.Unmarshal(msg.Data, &c) != nil {
			return
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.drive == s.lease && c.Type == "stop" {
			d.halt()
		}
	})
}

// EmergencyStop permanently inhibits new sessions during process shutdown.
func (d *Dispatcher) EmergencyStop() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.shutdown = true
	return d.revokeLocked()
}

func (d *Dispatcher) revokeLocked() error {
	if d.drive != nil {
		close(d.drive.done)
		d.drive.reset()
		d.drive = nil
	}
	d.statusDC = nil
	return d.stopLocked()
}
func (d *Dispatcher) stopLocked() error {
	if d.drive != nil {
		d.drive.reset()
	}
	motorErr := d.motors.Stop(context.Background())
	var laserErr error
	if d.cfg.Axes != nil {
		for ch := range 4 {
			laserErr = errors.Join(laserErr, d.maestro.Off(uint8(ch)))
		}
	} else {
		laserErr = d.maestro.SetLaser(uint8(d.cfg.MaestroLaserChannel), false)
	}
	if laserErr == nil {
		d.laserOn = false
		d.sendStatus()
	}
	if err := errors.Join(motorErr, laserErr); err != nil {
		// Do not accept another command after a failed stop. Recovery requires
		// inspection and restart; a software request cannot prove a physical stop.
		d.shutdown = true
		if d.drive != nil {
			close(d.drive.done)
			d.drive = nil
		}
		return err
	}
	return nil
}

func (d *Dispatcher) sendStatus() {
	if d.statusDC == nil || d.statusDC.ReadyState() != webrtc.DataChannelStateOpen {
		return
	}
	data, _ := json.Marshal(statusMsg{Type: "status", Laser: d.laserOn})
	_ = d.statusDC.SendText(string(data))
}

func clampAngle(v, min, max float64) float64 {
	return math.Max(min, math.Min(max, v))
}
