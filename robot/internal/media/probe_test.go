package media

import (
	"errors"
	"strings"
	"testing"
)

func TestProbeNamesTheFailedDevice(t *testing.T) {
	if err := probe(func(bool) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for video, want := range map[bool]string{true: "camera", false: "microphone"} {
		err := probe(func(v bool) error {
			if v == video {
				return errors.New("no driver")
			}
			return nil
		})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatal(want, err)
		}
	}
}
