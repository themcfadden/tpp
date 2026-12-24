package media

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"os/exec"
	"strconv"
	"syscall"
)

// hardwareArgs reads MJPEG from the webcam and encodes it with the Raspberry Pi
// hardware H.264 encoder, sending RTP to a local port.
func hardwareArgs(device string, bitrate, port int) []string {
	return []string{
		"-hide_banner", "-loglevel", "error", "-nostdin",
		"-fflags", "nobuffer", "-flags", "low_delay", "-probesize", "32", "-analyzeduration", "0",
		"-f", "v4l2", "-input_format", "mjpeg", "-video_size", "640x480", "-framerate", "30",
		"-threads", "1", "-i", device,
		"-an", "-vf", "format=yuv420p", "-fps_mode", "passthrough",
		"-c:v", "h264_v4l2m2m", "-profile:v", "66", "-b:v", strconv.Itoa(bitrate), "-g", "30",
		"-f", "rtp", fmt.Sprintf("rtp://127.0.0.1:%d?pkt_size=1200&rtcpport=%d", port, port),
	}
}

// startEncoder runs an encoder that sends RTP to the port given to args, and
// copies its packets to out. onExit runs only if the encoder stops by itself.
// The returned stop function waits until the process has released the camera.
func startEncoder(name string, args func(port int) []string, out io.Writer, onExit func(error)) (func(), error) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, fmt.Errorf("media: encoder socket: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, name, args(conn.LocalAddr().(*net.UDPAddr).Port)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	var stderr tail
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		cancel()
		conn.Close()
		return nil, fmt.Errorf("media: start encoder: %w", err)
	}
	done := make(chan struct{})
	go func() {
		buf := make([]byte, 1600)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			if isRTP(buf[:n]) {
				_, _ = out.Write(buf[:n]) // fails harmlessly while the peer is closing
			}
		}
	}()
	go func() {
		defer close(done)
		err := cmd.Wait()
		conn.Close()
		if ctx.Err() == nil {
			onExit(fmt.Errorf("media: encoder stopped: %v: %s", err, stderr.b))
		}
	}()
	return func() {
		cancel()
		<-done
	}, nil
}

// isRTP rejects RTCP, which shares the port (RFC 5761 packet types).
func isRTP(p []byte) bool { return len(p) >= 12 && (p[1] < 192 || p[1] > 223) }

// tail keeps the last part of the encoder's error output.
type tail struct{ b []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > 500 {
		t.b = bytes.Clone(t.b[len(t.b)-500:])
	}
	return len(p), nil
}
