package webrtcpeer

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattmc/tppv4/robot/config"
	"github.com/mattmc/tppv4/robot/internal/control"
	"github.com/mattmc/tppv4/robot/internal/hardware/maestro"
	"github.com/mattmc/tppv4/robot/internal/hardware/motor"
	"github.com/mattmc/tppv4/robot/internal/media"
)

type browserMotor struct {
	motor.NoOpMotorController
	events chan string
}

func (m *browserMotor) SetSpeed(_ context.Context, l, r float64) error {
	if l == 1 && r == 1 {
		m.events <- "forward"
	} else {
		m.events <- "unexpected speed"
	}
	return nil
}
func (m *browserMotor) Stop(context.Context) error { m.events <- "stop"; return nil }

type browserServos struct {
	maestro.Maestro
	writes chan int
}

func (s *browserServos) SetTarget(ch uint8, us float64) error {
	if us < 1000 || us > 2000 {
		panic("invalid pulse")
	}
	s.writes <- int(ch)
	return nil
}
func (s *browserServos) Off(ch uint8) error         { s.writes <- 10 + int(ch); return nil }
func (s *browserServos) SetLaser(uint8, bool) error { panic("switch output reached on bench") }

// Explicit opt-in: isolated local Chromium, stub media, no camera or microphone.
func TestPilotBrowserWatchdog(t *testing.T) {
	if os.Getenv("TPP_BROWSER_TEST") != "1" {
		t.Skip("set TPP_BROWSER_TEST=1 for Chromium integration")
	}
	dir := "../../../pilot"
	html, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	// Use the production page and its actual JS. Suppress outbound control packets
	// after a short press to simulate a lost stop with the key still depressed.
	harness := `<script>
 Object.defineProperty(navigator,'mediaDevices',{value:{getUserMedia:async()=>{throw Error('no devices')}}});
 const PC=RTCPeerConnection;
 window.RTCPeerConnection=class extends PC{constructor(){super({iceServers:[]})}};
 const send=RTCDataChannel.prototype.send;
 let neutral=0, moving=0, dropUntil=0;
 RTCDataChannel.prototype.send=function(data){
  if(this.label==='drive'){
   if(performance.now()<dropUntil)return;
   const c=JSON.parse(data);
   if(c.type==='drive' && c.y===0 && neutral===1){
    for(const id of ['cameraPad','pointerPad']){
     const p=document.getElementById(id),r=p.getBoundingClientRect();p.setPointerCapture=()=>{};
     p.dispatchEvent(new PointerEvent('pointerdown',{clientX:r.left+r.width*.65,clientY:r.top+r.height*.55}));
     setTimeout(()=>p.dispatchEvent(new PointerEvent('pointerup')),120);
    }
   }
   if(c.type==='drive' && c.y===0 && ++neutral===5)
    document.dispatchEvent(new KeyboardEvent('keydown',{code:'KeyW'}));
   if(c.y===1 && ++moving===3)dropUntil=performance.now()+450;
  }
  return send.call(this,data);
 };
 </script>`
	page := strings.Replace(string(html), "</head>", harness+"</head>", 1)
	m := &browserMotor{events: make(chan string, 128)}
	cfg := config.Defaults()
	mux := http.NewServeMux()
	servos := &browserServos{writes: make(chan int, 128)}
	cfg.Axes = map[string]config.Axis{}
	for i, k := range []string{"camera_pan", "camera_tilt", "pointer_pan", "pointer_tilt"} {
		cfg.Axes[k] = config.Axis{Channel: i, Min: 1000, Center: 1500, Max: 2000}
	}
	mux.Handle("/ws", New(cfg, control.New(cfg, servos, m), media.NewStub()))
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(page))
	})
	mux.Handle("/", http.FileServer(http.Dir(dir)))
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "chromium", "--headless", "--disable-gpu", "--disable-background-networking", "--no-first-run", "--user-data-dir="+t.TempDir(), server.URL)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Signal(os.Interrupt); _ = cmd.Wait() }()
	for _, want := range []string{"forward", "forward", "forward", "stop"} {
		select {
		case got := <-m.events:
			if got != want {
				t.Fatalf("expected %s got %s", want, got)
			}
		case <-ctx.Done():
			t.Fatalf("timed out waiting for %s", want)
		}
	}
	select {
	case ev := <-m.events:
		t.Fatalf("unexpected action after timeout: %s", ev)
	case <-time.After(700 * time.Millisecond):
	}
	seen := map[int]bool{}
	for len(servos.writes) > 0 {
		seen[<-servos.writes] = true
	}
	for i := range 4 {
		// Camera channels are released on stop; pointer channels park instead.
		if !seen[i] || seen[10+i] != (i < 2) {
			t.Fatal("missing movement or stop", seen)
		}
	}
}
