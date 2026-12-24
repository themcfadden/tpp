package main

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type fake struct {
	mu      sync.Mutex
	out     [12]float64
	offs    int
	failSet bool
	failOff bool
}

func (f *fake) SetTarget(c uint8, us float64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failSet {
		return errors.New("write failed")
	}
	f.out[c] = us
	return nil
}
func (f *fake) SetSpeed(uint8, uint16) error { return nil }
func (f *fake) Off(c uint8) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.offs++
	if f.failOff {
		return errors.New("off failed")
	}
	f.out[c] = 0
	return nil
}
func (f *fake) Position(uint8) (float64, error) { return 0, nil }
func (f *fake) on() (n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, v := range f.out {
		if v != 0 {
			n++
		}
	}
	return
}

func setup(t *testing.T) (*bench, *fake) {
	t.Helper()
	f := &fake{}
	b, err := newBench(f, filepath.Join(t.TempDir(), "servo.json"))
	if err != nil {
		t.Fatal(err)
	}
	if f.offs != channels || f.on() != 0 {
		t.Fatal("startup must only switch channels off")
	}
	return b, f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestLeaseExpiryAndRenewal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b, f := setup(t)
		must(t, b.power(1, b.epoch))
		e := b.state().Epoch
		for range 5 {
			time.Sleep(lease - time.Millisecond)
			must(t, b.move(1, e, 1500, false))
		}
		time.Sleep(lease - time.Millisecond)
		synctest.Wait()
		if f.on() != 1 {
			t.Fatal("expired early")
		}
		time.Sleep(time.Millisecond)
		synctest.Wait()
		if f.on() != 0 {
			t.Fatal("lost browser left servo powered")
		}
		if b.move(1, e, 1600, false) == nil || f.on() != 0 {
			t.Fatal("late move restarted servo")
		}
	})
}

func TestStopRejectsInFlightCommands(t *testing.T) {
	b, f := setup(t)
	old := b.state().Epoch
	must(t, b.off())
	if b.power(0, old) == nil {
		t.Fatal("late power request accepted")
	}
	must(t, b.power(0, b.state().Epoch))
	e := b.state().Epoch
	must(t, b.off())
	if b.move(0, e, 1600, false) == nil || f.on() != 0 {
		t.Fatal("late move accepted")
	}
}

func TestOneChannelAndLimits(t *testing.T) {
	b, f := setup(t)
	must(t, b.power(0, b.state().Epoch))
	must(t, b.power(2, b.state().Epoch))
	if f.on() != 1 || f.out[2] != 1500 {
		t.Fatal(f.out)
	}
	e := b.state().Epoch
	for _, us := range []float64{0, 999, 2001, math.NaN(), math.Inf(1)} {
		if b.move(2, e, us, false) == nil {
			t.Fatalf("accepted %v", us)
		}
	}
	if b.move(2, e, 2401, true) == nil || b.move(0, e, 1500, false) == nil || b.power(4, e) == nil || b.power(-1, e) == nil {
		t.Fatal("accepted out of range request")
	}
	must(t, b.move(2, e, 2400, true))
	must(t, b.off())
}

func TestFailuresLatch(t *testing.T) {
	b, f := setup(t)
	f.failSet = true
	if b.power(0, b.state().Epoch) == nil {
		t.Fatal("hid write failure")
	}
	f.failSet = false
	if b.power(0, b.state().Epoch) == nil || f.on() != 0 {
		t.Fatal("fault did not latch")
	}
	b, f = setup(t)
	f.failOff = true
	if b.off() == nil || !strings.Contains(b.state().Fault, "servo power") {
		t.Fatal("failed off not reported")
	}
}

func TestSaveReload(t *testing.T) {
	b, f := setup(t)
	s := b.state().Servos
	s[0].Role, s[1].Role = "camera_pan", "camera_pan"
	if b.save(s) == nil {
		t.Fatal("duplicate role accepted")
	}
	s[1].Role, s[1].MinUS, s[1].Reversed = "camera_tilt", 1100, true
	must(t, b.save(s))
	again, err := newBench(f, b.path)
	must(t, err)
	if again.servos[1] != s[1] {
		t.Fatal(again.servos)
	}
	s[2].CenterUS = 900
	if b.save(s) == nil {
		t.Fatal("bad limits accepted")
	}
}

func TestRejectsForeignRequests(t *testing.T) {
	b, f := setup(t)
	h := handler(b)
	do := func(host, header string) int {
		r := httptest.NewRequest("POST", "/api/power", strings.NewReader(`{"channel":0,"epoch":1}`))
		r.Host = host
		r.Header.Set("X-TPP-Bench", header)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if do("evil.example:8090", "1") != http.StatusForbidden || do("127.0.0.1:8090", "") != http.StatusForbidden || f.on() != 0 {
		t.Fatal("foreign request reached servo")
	}
	if do("127.0.0.1:18090", "1") != http.StatusOK || f.on() != 1 {
		t.Fatal("local request rejected")
	}
	must(t, b.off())
}
