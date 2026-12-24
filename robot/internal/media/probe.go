package media

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/pion/mediadevices"
	"github.com/pion/mediadevices/pkg/prop"
)

// Probe opens the camera and microphone once, as a pilot session would.
// mediadevices lists devices only when the program starts, so one that was not
// usable then stays unusable until a restart. A listed device is not enough.
func (c *Controller) Probe() error {
	return probe(func(video bool) error {
		if video && c.hardware() {
			_, err := os.Stat(c.cfg.CameraDevice)
			return err
		}
		constraints := mediadevices.MediaStreamConstraints{Codec: c.codecSelector}
		if video {
			constraints.Video = func(mc *mediadevices.MediaTrackConstraints) {
				mc.DeviceID = prop.String(c.cfg.CameraDevice)
				mc.Width = prop.Int(640)
				mc.Height = prop.Int(480)
			}
		} else {
			constraints.Audio = func(mc *mediadevices.MediaTrackConstraints) {
				mc.SampleRate = prop.Int(48000)
				mc.ChannelCount = prop.Int(1)
			}
		}
		stream, err := mediadevices.GetUserMedia(constraints)
		if err != nil {
			return err
		}
		for _, t := range stream.GetTracks() {
			t.Close()
		}
		time.Sleep(100 * time.Millisecond) // let the driver return to closed
		return nil
	})
}

func probe(open func(video bool) error) error {
	var errs []error
	if err := open(true); err != nil {
		errs = append(errs, fmt.Errorf("media: camera not usable: %w", err))
	}
	if err := open(false); err != nil {
		errs = append(errs, fmt.Errorf("media: microphone not usable: %w", err))
	}
	return errors.Join(errs...)
}
