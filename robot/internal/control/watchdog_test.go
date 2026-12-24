package control

import (
	"context"
	"encoding/json"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mattmc/tppv4/robot/config"
	"github.com/mattmc/tppv4/robot/internal/hardware/maestro"
	"github.com/mattmc/tppv4/robot/internal/hardware/motor"
	"github.com/pion/webrtc/v4"
)

type probe struct {
	motor.NoOpMotorController
	events chan string
}

func (p *probe) Stop(context.Context) error                     { p.events <- "stop"; return nil }
func (p *probe) SetSpeed(_ context.Context, l, r float64) error { p.events <- "drive"; return nil }

// Use actual SCTP delivery between local Pion peers, without media devices.
func TestLostStop(t *testing.T) {
	p := &probe{events: make(chan string, 32)}
	d := New(config.Defaults(), &maestro.Maestro{}, p)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	a, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	check(err)
	defer a.Close()
	b, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	check(err)
	defer b.Close()
	session := d.BeginSession()
	defer session.Close()
	b.OnDataChannel(func(dc *webrtc.DataChannel) {
		if dc.Label() == "drive" {
			session.HandleDriveChannel(dc)
		} else {
			session.HandleLaserChannel(dc)
		}
	})
	laser, err := a.CreateDataChannel("laser", nil)
	check(err)
	dc, err := a.CreateDataChannel("drive", nil)
	check(err)
	beats := make(chan map[string]any, 32)
	dc.OnMessage(func(m webrtc.DataChannelMessage) {
		var beat map[string]any
		if json.Unmarshal(m.Data, &beat) == nil {
			beats <- beat
		}
	})
	offer, err := a.CreateOffer(nil)
	check(err)
	done := webrtc.GatheringCompletePromise(a)
	check(a.SetLocalDescription(offer))
	<-done
	check(b.SetRemoteDescription(*a.LocalDescription()))
	answer, err := b.CreateAnswer(nil)
	check(err)
	done = webrtc.GatheringCompletePromise(b)
	check(b.SetLocalDescription(answer))
	<-done
	check(a.SetRemoteDescription(*b.LocalDescription()))
	reply := func(y float64) {
		t.Helper()
		select {
		case beat := <-beats:
			beat["type"] = "drive"
			beat["x"] = 0
			beat["y"] = y
			data, _ := json.Marshal(beat)
			check(dc.SendText(string(data)))
		case <-time.After(3 * time.Second):
			t.Fatal("no robot freshness challenge")
		}
	}
	reply(0)
	check(laser.SendText(`{"type":"laser","on":true}`))
	reply(1)
	select {
	case <-p.events:
	case <-time.After(time.Second):
		t.Fatal("missing drive")
	}
	d.mu.Lock()
	on := d.laserOn
	d.mu.Unlock()
	if on {
		t.Fatal("legacy command enabled laser")
	}
	check(laser.SendText(`{"type":"stop"}`))
	select {
	case <-p.events:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("reliable stop ignored")
	}
	reply(0)
	reply(0)
	reply(1)
	for _, want := range []string{"drive", "stop"} {
		select {
		case got := <-p.events:
			if got != want {
				t.Fatalf("want %s got %s", want, got)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing %s", want)
		}
	}
	if dc.ReadyState() != webrtc.DataChannelStateOpen {
		t.Fatal("must expire while connected")
	}
}

func TestShutdownRevokesLateCommands(t *testing.T) {
	p := &probe{events: make(chan string, 16)}
	d := New(config.Defaults(), &maestro.Maestro{}, p)
	l := &driveLease{done: make(chan struct{})}
	d.drive = l
	if err := d.EmergencyStop(); err != nil {
		t.Fatal(err)
	}
	<-p.events
	for _, y := range []float64{0, 1} {
		l.Tick++
		l.issued[l.Tick%history] = time.Now()
		x := 0.0
		d.accept(l, reply{heartbeat: l.heartbeat, Type: "drive", X: &x, Y: &y})
	}
	select {
	case e := <-p.events:
		t.Fatalf("revoked callback produced %s", e)
	default:
	}
}

func TestLeaseFreshness(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &probe{events: make(chan string, 32)}
		d := New(config.Defaults(), &maestro.Maestro{}, p)
		l := &driveLease{done: make(chan struct{})}
		d.drive = l
		issue := func(y float64) reply {
			l.Tick++
			l.issued[l.Tick%history] = time.Now()
			x := 0.
			return reply{heartbeat: l.heartbeat, Type: "drive", X: &x, Y: &y}
		}
		expect := func(want string) {
			t.Helper()
			select {
			case got := <-p.events:
				if got != want {
					t.Fatalf("want %q got %q", want, got)
				}
			default:
				if want != "" {
					t.Fatalf("missing %s", want)
				}
			}
		}
		d.accept(l, issue(1))
		expect("")
		d.accept(l, issue(0))
		old := issue(-1)
		fresh := issue(1)
		d.accept(l, fresh)
		expect("drive")
		d.accept(l, old)
		d.accept(l, fresh)
		expect("")
		time.Sleep(299 * time.Millisecond)
		synctest.Wait()
		expect("")
		time.Sleep(time.Millisecond)
		synctest.Wait()
		expect("stop")
		d.accept(l, fresh)
		d.accept(l, issue(1))
		expect("")
		d.accept(l, issue(0))
		d.accept(l, issue(1))
		expect("drive")
		d.accept(l, reply{Type: "stop"})
		expect("stop")
		stale := issue(0)
		time.Sleep(timeout)
		d.accept(l, stale)
		d.accept(l, issue(1))
		expect("")
	})
}

func TestRestartIsolatedFromOldPilot(t *testing.T) {
	m := &recordingMotor{}
	d := New(config.Defaults(), &maestro.Maestro{}, m)
	old := d.BeginSession()
	old.Close()
	current := d.BeginSession()
	old.Close()
	if m.stops != 1 || d.drive != current.lease {
		t.Fatal("old pilot interrupted new owner")
	}
	if err := d.EmergencyStop(); err != nil {
		t.Fatal(err)
	}
	if d.BeginSession() != nil {
		t.Fatal("accepted pilot during shutdown")
	}
}

type stopFault struct{ motor.NoOpMotorController }

func (*stopFault) Stop(context.Context) error { return context.DeadlineExceeded }

func TestFailedStopInhibitsDrive(t *testing.T) {
	d := New(config.Defaults(), &maestro.Maestro{}, &stopFault{})
	s := d.BeginSession()
	s.Close()
	if d.BeginSession() != nil {
		t.Fatal("admitted new driver after failed stop")
	}
}
