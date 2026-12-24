package media

import (
	"testing"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"
)

type captureWriter struct {
	webrtc.TrackLocalWriter
	got []uint8
}

func (w *captureWriter) WriteRTP(h *rtp.Header, p []byte) (int, error) {
	w.got = append(w.got, h.PayloadType)
	return len(p), nil
}

type fakeContext struct {
	webrtc.TrackLocalContext
	w *captureWriter
}

func (c fakeContext) WriteStream() webrtc.TrackLocalWriter { return c.w }
func (c fakeContext) CodecParameters() []webrtc.RTPCodecParameters {
	// Numbering unlike Chrome's: 96 is H264 and VP8 is elsewhere.
	p := func(mime string, pt webrtc.PayloadType) webrtc.RTPCodecParameters {
		return webrtc.RTPCodecParameters{RTPCodecCapability: webrtc.RTPCodecCapability{MimeType: mime}, PayloadType: pt}
	}
	return []webrtc.RTPCodecParameters{p(webrtc.MimeTypeH264, 96), p(webrtc.MimeTypeVP8, 100)}
}

// hardcoded mimics the camera library, which always writes payload type 96.
type hardcoded struct{ webrtc.TrackLocal }

func (hardcoded) Kind() webrtc.RTPCodecType { return webrtc.RTPCodecTypeVideo }
func (hardcoded) Bind(c webrtc.TrackLocalContext) (webrtc.RTPCodecParameters, error) {
	_, err := c.WriteStream().WriteRTP(&rtp.Header{PayloadType: 96}, []byte{1})
	return webrtc.RTPCodecParameters{}, err
}

func TestPacketsUseNegotiatedPayloadType(t *testing.T) {
	w := &captureWriter{}
	if _, err := (negotiated{hardcoded{}}).Bind(fakeContext{w: w}); err != nil {
		t.Fatal(err)
	}
	if len(w.got) != 1 || w.got[0] != 100 {
		t.Fatalf("payload types %v, want [100]", w.got)
	}
}
