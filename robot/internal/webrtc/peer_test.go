package webrtcpeer

import (
	"context"
	"github.com/gorilla/websocket"
	"github.com/mattmc/tppv4/robot/config"
	"github.com/mattmc/tppv4/robot/internal/control"
	"github.com/mattmc/tppv4/robot/internal/hardware/maestro"
	"github.com/mattmc/tppv4/robot/internal/hardware/motor"
	"github.com/mattmc/tppv4/robot/internal/media"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type motorProbe struct {
	motor.NoOpMotorController
	stopped chan struct{}
}

func (m *motorProbe) Stop(context.Context) error {
	select {
	case m.stopped <- struct{}{}:
	default:
	}
	return nil
}
func pilotServer(t *testing.T) (string, *motorProbe) {
	cfg := config.Defaults()
	m := &motorProbe{stopped: make(chan struct{}, 1)}
	s := httptest.NewServer(New(cfg, control.New(cfg, &maestro.Maestro{}, m), media.NewStub()))
	t.Cleanup(s.Close)
	return "ws" + strings.TrimPrefix(s.URL, "http"), m
}
func TestSecondPilotRejected(t *testing.T) {
	url, _ := pilotServer(t)
	first, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, res, err := websocket.DefaultDialer.Dial(url, nil)
	if err == nil {
		second.Close()
		t.Fatal("second pilot admitted")
	}
	if res == nil || res.StatusCode != 409 {
		t.Fatalf("expected busy, got %v", err)
	}
	res.Body.Close()
}
func TestSignalingCloseStopsRobot(t *testing.T) {
	url, m := pilotServer(t)
	c, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	select {
	case <-m.stopped:
	case <-time.After(time.Second):
		t.Fatal("signaling close did not stop drive")
	}
}
