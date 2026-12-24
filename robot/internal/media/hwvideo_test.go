package media

import (
	"strconv"
	"testing"
	"time"
)

type packets chan []byte

func (p packets) Write(b []byte) (int, error) {
	p <- append([]byte(nil), b...)
	return len(b), nil
}

// A stand-in encoder: sends one RTCP and one RTP datagram, then runs or exits.
func fake(after string) func(int) []string {
	script := `
import socket,sys,time
s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM)
a=("127.0.0.1",int(sys.argv[1]))
s.sendto(bytes([128,200])+bytes(26),a)
s.sendto(bytes([128,96])+bytes(20),a)
` + after
	return func(port int) []string { return []string{"-c", script, strconv.Itoa(port)} }
}

func TestEncoderForwardsOnlyRTPAndStops(t *testing.T) {
	out, exited := make(packets, 4), make(chan error, 1)
	stop, err := startEncoder("python3", fake("time.sleep(60)"), out, func(err error) { exited <- err })
	if err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-out:
		if p[1] != 96 {
			t.Fatal("forwarded RTCP", p[1])
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no packet")
	}
	start := time.Now()
	stop()
	if time.Since(start) > 5*time.Second || len(exited) != 0 {
		t.Fatal("stop was slow or reported as a failure")
	}
}

func TestEncoderReportsUnexpectedExit(t *testing.T) {
	exited := make(chan error, 1)
	stop, err := startEncoder("python3", fake("sys.exit(3)"), make(packets, 4), func(err error) { exited <- err })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("exit not reported")
	}
}
