package control

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"time"

	"github.com/mattmc/tppv4/robot/internal/hardware/motor"
	"github.com/pion/webrtc/v4"
)

// Bench values, not a physical stopping guarantee. Use the robot's clock only.
const period = 50 * time.Millisecond
const timeout = 300 * time.Millisecond

const history = 8

type heartbeat struct {
	Tick  uint64 `json:"tick"`
	Epoch uint64 `json:"epoch"`
}
type reply struct {
	heartbeat
	Type string `json:"type"`
	X, Y *float64
}

// Fields are protected by Dispatcher.mu. A new epoch discards all outstanding replies.
type driveLease struct {
	heartbeat
	issued                       [history]time.Time
	last, servoTick, pointerTick uint64
	bound                        bool
	moving                       bool
	aimLogged                    map[string]uint64 // epoch+1 of the last logged aim
	deadline                     time.Time
	timer                        *time.Timer
	pointerTimer                 *time.Timer
	done                         chan struct{}
}

func (l *driveLease) reset() {
	l.Epoch++
	l.last = l.Tick
	l.servoTick = l.Tick
	l.pointerTick = l.Tick
	l.moving = false
	l.deadline = time.Time{}
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
	if l.pointerTimer != nil {
		l.pointerTimer.Stop()
		l.pointerTimer = nil
	}
}

func (l *driveLease) fresh(b heartbeat, last uint64, now time.Time) bool {
	return b.Epoch == l.Epoch && b.Tick > last && b.Tick <= l.Tick && l.Tick-b.Tick < uint64(len(l.issued)) && now.Before(l.issued[b.Tick%history].Add(timeout))
}

func (s *Session) HandleDriveChannel(dc *webrtc.DataChannel) {
	d, l := s.d, s.lease
	d.mu.Lock()
	if d.drive != l || l.bound {
		d.mu.Unlock()
		return
	}
	l.bound = true
	d.mu.Unlock()
	dc.OnClose(s.Close)
	dc.OnMessage(func(m webrtc.DataChannelMessage) {
		var r reply
		if json.Unmarshal(m.Data, &r) == nil {
			d.accept(l, r)
		}
	})
	dc.OnOpen(func() {
		go func() {
			ticker := time.NewTicker(period)
			defer ticker.Stop()
			for {
				select {
				case <-l.done:
					return
				case <-ticker.C:
					d.mu.Lock()
					l.Tick++
					l.issued[l.Tick%history] = time.Now()
					b := l.heartbeat
					d.mu.Unlock()
					data, _ := json.Marshal(b)
					if dc.BufferedAmount() == 0 {
						_ = dc.SendText(string(data))
					}
				}
			}
		}()
	})
}

func (d *Dispatcher) halt() {
	if err := d.stopLocked(); err != nil {
		log.Printf("control: stop failed: %v", err)
	}
}

func (d *Dispatcher) accept(l *driveLease, r reply) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.drive != l {
		return
	}
	if r.Type == "stop" {
		d.halt()
		return
	}
	now := time.Now()
	if !l.deadline.IsZero() && !now.Before(l.deadline) {
		d.halt()
		return
	}
	if r.Type != "drive" || !l.fresh(r.heartbeat, l.last, now) {
		return
	}
	until := l.issued[r.Tick%history].Add(timeout)
	if r.X == nil || r.Y == nil || math.Abs(*r.X) > 1 || math.Abs(*r.Y) > 1 {
		return
	}
	neutral := *r.X == 0 && *r.Y == 0
	// Require an explicit neutral sample after every stop.
	if !neutral && l.deadline.IsZero() {
		return
	}
	l.last = r.Tick
	if neutral && l.moving {
		d.halt()
		return
	}
	l.deadline = until
	if l.timer != nil {
		l.timer.Stop()
	}
	l.timer = time.AfterFunc(time.Until(until), func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.drive == l && l.last == r.Tick && l.deadline == until {
			d.halt()
		}
	})
	if neutral {
		return
	}
	l.moving = true
	left, right := motor.DifferentialDrive(*r.X, *r.Y)
	if err := d.motors.SetSpeed(context.Background(), left, right); err != nil {
		log.Printf("control: drive: %v", err)
		d.halt()
	}
}
