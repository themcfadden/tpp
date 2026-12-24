package maestro

import (
	"bytes"
	"testing"
)

func TestOffAndSpeedEncoding(t *testing.T) {
	m, p := newTestMaestro()
	if err := m.SetSpeed(3, 200); err != nil {
		t.Fatal(err)
	}
	if err := m.Off(3); err != nil {
		t.Fatal(err)
	}
	want := []byte{0x87, 3, 0x48, 1, 0x84, 3, 0, 0}
	if !bytes.Equal(p.buf.Bytes(), want) {
		t.Fatalf("got % x want % x", p.buf.Bytes(), want)
	}
}

func TestPositionFailsWithoutReply(t *testing.T) {
	m, _ := newTestMaestro()
	if _, err := m.Position(0); err == nil {
		t.Fatal("silent controller reported a position")
	}
}
