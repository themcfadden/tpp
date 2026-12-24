package media

import (
	"testing"

	"github.com/pion/mediadevices"
)

func TestCheckDevices(t *testing.T) {
	cam := mediadevices.MediaDeviceInfo{Kind: mediadevices.VideoInput}
	mic := mediadevices.MediaDeviceInfo{Kind: mediadevices.AudioInput}
	if err := checkDevices([]mediadevices.MediaDeviceInfo{cam, mic}); err != nil {
		t.Fatal(err)
	}
	for _, d := range [][]mediadevices.MediaDeviceInfo{nil, {cam}, {mic}} {
		if checkDevices(d) == nil {
			t.Fatal("accepted", d)
		}
	}
}
