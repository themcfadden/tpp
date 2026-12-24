package config

import (
	"encoding/json"
	"os"
	"testing"
)

func TestBench(t *testing.T) {
	path := t.TempDir() + "/map.json"
	t.Setenv("TPP_BENCH_FILE", path)
	t.Setenv("MAESTRO_PORT", "/dev/test")
	t.Setenv("MOTOR_DRIVER", "noop")
	a := []Axis{{3, "camera_pan", 1100, 1450, 1900, true}, {2, "pointer_pan", 1000, 1500, 2000, false}, {0, "camera_tilt", 1000, 1500, 2000, false}, {1, "pointer_tilt", 1000, 1500, 2000, false}}
	load := func() (Config, error) {
		data, _ := json.Marshal(a)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		return Load(path + ".yaml")
	}
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	p := c.Axes["camera_pan"]
	if p.Channel != 3 || p.Pulse(-1) != 1900 || p.Pulse(0) != 1450 || p.Pulse(1) != 1100 || p.Pulse(.5) != 1275 {
		t.Fatal(p)
	}
	for _, bad := range []Axis{{2, "camera_pan", 1100, 1450, 1900, true}, {3, "pointer_pan", 1100, 1450, 1900, true}, {3, "camera_pan", 1100, 1450, 1200, true}, {4, "camera_pan", 1100, 1450, 1900, true}} {
		a[0] = bad
		if _, err := load(); err == nil {
			t.Fatal(bad)
		}
	}
}
