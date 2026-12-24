package media

import (
	"strings"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"
)

// mediadevices stamps packets with its own fixed payload type (VP8 96, Opus
// 111) instead of the negotiated one. Chrome happens to use the same numbers;
// Safari does not, and then receives video it cannot decode.
type negotiated struct{ webrtc.TrackLocal }

func (t negotiated) Bind(ctx webrtc.TrackLocalContext) (webrtc.RTPCodecParameters, error) {
	mime := webrtc.MimeTypeVP8
	if t.Kind() == webrtc.RTPCodecTypeAudio {
		mime = webrtc.MimeTypeOpus
	}
	for _, c := range ctx.CodecParameters() {
		if strings.EqualFold(c.MimeType, mime) {
			return t.TrackLocal.Bind(payloadContext{ctx, c.PayloadType})
		}
	}
	return t.TrackLocal.Bind(ctx)
}

type payloadContext struct {
	webrtc.TrackLocalContext
	pt webrtc.PayloadType
}

func (c payloadContext) WriteStream() webrtc.TrackLocalWriter {
	return payloadWriter{c.TrackLocalContext.WriteStream(), uint8(c.pt)}
}

type payloadWriter struct {
	webrtc.TrackLocalWriter
	pt uint8
}

func (w payloadWriter) WriteRTP(h *rtp.Header, payload []byte) (int, error) {
	h.PayloadType = w.pt
	return w.TrackLocalWriter.WriteRTP(h, payload)
}
