package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config holds all runtime configuration for the robot.
type Config struct {
	Axes         map[string]Axis `yaml:"-"`
	HTTPPort     int             `yaml:"http_port"`
	CameraDevice string          `yaml:"camera_device"`
	VideoEncoder string          `yaml:"video_encoder"` // "h264-hw" (Pi 4), otherwise software VP8
	VideoBitrate int             `yaml:"video_bitrate"`

	MaestroMappingVerified bool   `yaml:"maestro_mapping_verified"`
	MaestroPort            string `yaml:"maestro_port"`

	MotorDriver string `yaml:"motor_driver"` // "uart" | "noop"
	MotorPort   string `yaml:"motor_port"`
	MotorBaud   int    `yaml:"motor_baud"`

	// Maestro channel assignments
	MaestroPanChannel       int `yaml:"maestro_pan_channel"`
	MaestroTiltChannel      int `yaml:"maestro_tilt_channel"`
	MaestroLaserPanChannel  int `yaml:"maestro_laser_pan_channel"`
	MaestroLaserTiltChannel int `yaml:"maestro_laser_tilt_channel"`
	MaestroLaserChannel     int `yaml:"maestro_laser_channel"`

	// Servo calibration (microseconds)
	PanMinUS  float64 `yaml:"pan_min_us"`
	PanMaxUS  float64 `yaml:"pan_max_us"`
	TiltMinUS float64 `yaml:"tilt_min_us"`
	TiltMaxUS float64 `yaml:"tilt_max_us"`
}

// Defaults returns a Config populated with sensible defaults.
func Defaults() Config {
	return Config{
		HTTPPort:                8080,
		CameraDevice:            "/dev/video0",
		VideoBitrate:            1_000_000,
		MaestroPort:             "none",
		MotorDriver:             "noop",
		MotorPort:               "/dev/ttyUSB0",
		MotorBaud:               115200,
		MaestroPanChannel:       0,
		MaestroTiltChannel:      1,
		MaestroLaserPanChannel:  3,
		MaestroLaserTiltChannel: 4,
		MaestroLaserChannel:     2,
		PanMinUS:                992,
		PanMaxUS:                2000,
		TiltMinUS:               1000,
		TiltMaxUS:               1800,
	}
}

// Load reads config from a YAML file (if present) then overrides with env vars.
func Load(path string) (Config, error) {
	cfg := Defaults()

	data, err := os.ReadFile(path)
	if err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return cfg, err
		}
	}

	overrideString(&cfg.MaestroPort, "MAESTRO_PORT")
	overrideString(&cfg.MotorDriver, "MOTOR_DRIVER")
	overrideString(&cfg.MotorPort, "MOTOR_PORT")
	overrideString(&cfg.CameraDevice, "CAMERA_DEVICE")
	overrideString(&cfg.VideoEncoder, "VIDEO_ENCODER")
	overrideInt(&cfg.HTTPPort, "HTTP_PORT")
	overrideInt(&cfg.VideoBitrate, "VIDEO_BITRATE")
	overrideInt(&cfg.MotorBaud, "MOTOR_BAUD")

	if cfg.MaestroPort != "" && cfg.MaestroPort != "none" {
		if file := os.Getenv("TPP_BENCH_FILE"); file != "" {
			err := cfg.loadBench(file)
			return cfg, err
		}
		if !cfg.MaestroMappingVerified {
			return cfg, fmt.Errorf("Maestro mapping not verified; use MAESTRO_PORT=none for simulation")
		}
		// Validate the file without inherited channel or calibration defaults.
		explicit := Config{MaestroPanChannel: -1, MaestroTiltChannel: -1, MaestroLaserPanChannel: -1, MaestroLaserTiltChannel: -1, MaestroLaserChannel: -1}
		if err := yaml.Unmarshal(data, &explicit); err != nil {
			return cfg, err
		}
		var used [12]bool
		for _, ch := range []int{explicit.MaestroPanChannel, explicit.MaestroTiltChannel, explicit.MaestroLaserPanChannel, explicit.MaestroLaserTiltChannel, explicit.MaestroLaserChannel} {
			if ch < 0 || ch >= len(used) || used[ch] {
				return cfg, fmt.Errorf("Mini Maestro 12 requires five explicit distinct channels 0–11; missing or invalid channel %d", ch)
			}
			used[ch] = true
		}
		valid := func(lo, hi float64) bool { return 500 <= lo && lo < hi && hi <= 2500 }
		if !valid(explicit.PanMinUS, explicit.PanMaxUS) || !valid(explicit.TiltMinUS, explicit.TiltMaxUS) {
			return cfg, fmt.Errorf("invalid or missing camera pulse limits")
		}
	}
	return cfg, nil
}

func overrideString(dst *string, env string) {
	if v := os.Getenv(env); v != "" {
		*dst = v
	}
}

func overrideInt(dst *int, env string) {
	if v := os.Getenv(env); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*dst = n
		}
	}
}
