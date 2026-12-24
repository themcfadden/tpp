package media

import (
	"fmt"
	"strings"

	"github.com/pion/mediadevices"
)

// Ready reports whether a camera and microphone were found. mediadevices lists
// devices once, when the program starts, so a late device needs a restart.
func Ready() error { return checkDevices(mediadevices.EnumerateDevices()) }

func checkDevices(devices []mediadevices.MediaDeviceInfo) error {
	found := map[mediadevices.MediaDeviceType]bool{}
	for _, d := range devices {
		found[d.Kind] = true
	}
	var missing []string
	if !found[mediadevices.VideoInput] {
		missing = append(missing, "camera")
	}
	if !found[mediadevices.AudioInput] {
		missing = append(missing, "microphone")
	}
	if missing != nil {
		return fmt.Errorf("media: no %s found", strings.Join(missing, " or "))
	}
	return nil
}
