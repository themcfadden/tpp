package config

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

type Axis struct {
	Channel  int     `json:"channel"`
	Role     string  `json:"role"`
	Min      float64 `json:"min_us"`
	Center   float64 `json:"center_us"`
	Max      float64 `json:"max_us"`
	Reversed bool    `json:"reversed"`
}

func (a Axis) Pulse(x float64) float64 {
	x = math.Max(-1, math.Min(1, x))
	if a.Reversed {
		x = -x
	}
	if x < 0 {
		return a.Center + x*(a.Center-a.Min)
	}
	return a.Center + x*(a.Max-a.Center)
}
func (c *Config) loadBench(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var rows []json.RawMessage
	if err = json.Unmarshal(data, &rows); err != nil {
		return err
	}
	if len(rows) != 4 || c.MotorDriver != "noop" {
		return fmt.Errorf("bench requires four axes and noop drive")
	}
	axes := map[string]Axis{}
	var used [4]bool
	for _, row := range rows {
		a := Axis{Channel: -1}
		if err = json.Unmarshal(row, &a); err != nil {
			return err
		}
		if a.Channel < 0 || a.Channel >= 4 || used[a.Channel] || !(1000 <= a.Min && a.Min < a.Center && a.Center < a.Max && a.Max <= 2000) {
			return fmt.Errorf("invalid bench axis: %+v", a)
		}
		used[a.Channel] = true
		axes[a.Role] = a
	}
	for _, role := range []string{"camera_pan", "camera_tilt", "pointer_pan", "pointer_tilt"} {
		if _, ok := axes[role]; !ok {
			return fmt.Errorf("missing %s", role)
		}
	}
	c.Axes = axes
	return nil
}
