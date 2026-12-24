package main

import (
	"github.com/mattmc/tppv4/robot/config"
	"testing"
)

type startupRecorder struct {
	t   *testing.T
	off []uint8
}

func (s *startupRecorder) Center(ch uint8) error {
	s.t.Errorf("startup moved servo %d", ch)
	return nil
}
func (s *startupRecorder) SetLaser(ch uint8, on bool) error {
	if on {
		s.t.Fatal("pointer enabled")
	}
	s.off = append(s.off, ch)
	return nil
}
func TestNoStartupMotion(t *testing.T) {
	s := &startupRecorder{t: t}
	cfg := config.Defaults()
	cfg.MaestroLaserChannel = 4
	if err := initializeOutputs(s, cfg); err != nil {
		t.Fatal(err)
	}
	if len(s.off) != 1 || s.off[0] != 4 {
		t.Fatal(s.off)
	}
}
