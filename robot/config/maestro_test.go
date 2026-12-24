package config

import (
	"os"
	"strings"
	"testing"
)

func TestMaestroRequiresVerifiedMap(t *testing.T) {
	const mapping = `maestro_pan_channel: 0
maestro_tilt_channel: 1
maestro_laser_pan_channel: 2
maestro_laser_tilt_channel: 3
maestro_laser_channel: 4
pan_min_us: 1000
pan_max_us: 2000
tilt_min_us: 1100
tilt_max_us: 1800
`
	path := t.TempDir() + "/robot.yaml"
	t.Setenv("MAESTRO_PORT", "")
	for _, tc := range []struct {
		name, yaml string
		reject     bool
	}{
		{"no hardware by default", "{}", false},
		{"old config", "maestro_port: /dev/test", true},
		{"incomplete", "maestro_port: /dev/test\nmaestro_mapping_verified: true", true},
		{"overlap", "maestro_port: /dev/test\nmaestro_mapping_verified: true\nmaestro_pan_channel: 2", true},
		{"outside mini 12", "maestro_port: /dev/test\nmaestro_mapping_verified: true\nmaestro_laser_pan_channel: 12", true},
		{"negative", "maestro_port: /dev/test\nmaestro_mapping_verified: true\nmaestro_tilt_channel: -1", true},
		{"invalid pulse", "maestro_port: /dev/test\nmaestro_mapping_verified: true\ntilt_min_us: .nan", true},
		{"reversed", "maestro_port: /dev/test\nmaestro_mapping_verified: true\npan_max_us: 900", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.yaml), 0600); err != nil {
				t.Fatal(err)
			}
			c, err := Load(path)
			if (err != nil) != tc.reject {
				t.Fatalf("unexpected load result: %v", err)
			}
			if tc.yaml == "{}" && c.MaestroPort != "none" {
				t.Fatal("default opens serial port")
			}
		})
	}
	const enabled = "maestro_port: /dev/test\nmaestro_mapping_verified: true\n" + mapping
	for _, change := range [][2]string{{"pan_channel: 0", "pan_channel: 2"}, {"tilt_channel: 1", "tilt_channel: -1"}, {"laser_channel: 4", "laser_channel: 12"}, {"pan_max_us: 2000", "pan_max_us: 900"}, {"tilt_min_us: 1100", "tilt_min_us: .nan"}} {
		bad := strings.Replace(enabled, change[0], change[1], 1)
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Errorf("accepted %s", change[1])
		}
	}
	if err := os.WriteFile(path, []byte(enabled), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MAESTRO_PORT", "none")
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
}
