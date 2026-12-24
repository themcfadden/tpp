package control

import (
	"context"
	"github.com/mattmc/tppv4/robot/config"
	"github.com/mattmc/tppv4/robot/internal/hardware/maestro"
	"github.com/mattmc/tppv4/robot/internal/hardware/motor"
	"testing"
)

type recordingMotor struct {
	motor.NoOpMotorController
	stops int
}

func (m *recordingMotor) Stop(context.Context) error { m.stops++; return nil }
func TestEmergencyStopClearsLaserAndStopsDrive(t *testing.T) {
	m := &recordingMotor{}
	d := New(config.Defaults(), &maestro.Maestro{}, m)
	d.laserOn = true
	if err := d.EmergencyStop(); err != nil {
		t.Fatal(err)
	}
	if d.laserOn || m.stops != 1 {
		t.Fatalf("laser=%v stops=%d", d.laserOn, m.stops)
	}
}
