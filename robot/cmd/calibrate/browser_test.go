package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Opt-in: drives the real page in Chromium against a fake controller.
func TestCalibrationPage(t *testing.T) {
	if os.Getenv("TPP_BROWSER_TEST") != "1" {
		t.Skip("set TPP_BROWSER_TEST=1 for Chromium integration")
	}
	b, f := setup(t)
	result := make(chan string, 4)
	script := `<script>
const wait=ms=>new Promise(r=>setTimeout(r,ms)), report=s=>realFetch('/result?'+encodeURIComponent(s));
const realFetch=window.fetch.bind(window);let cut=false;
window.fetch=(...a)=>cut?Promise.reject(Error('cut')):realFetch(...a);
(async()=>{
  while(!document.querySelector('section'))await wait(20);
  const card=document.querySelectorAll('section')[1], b=t=>[...card.querySelectorAll('button')].find(x=>x.textContent===t);
  b('Power on').click();await wait(900);
  b('+50').click();b('+5').click();await wait(300);await report('moved');await wait(200);
  document.dispatchEvent(new KeyboardEvent('keydown',{code:'Space',bubbles:true}));await wait(300);await report('stopped');await wait(200);
  b('Power on').click();await wait(300);await report('powered');await wait(200);
  cut=true;await wait(900);cut=false;await wait(400);await report('cut');
})().catch(e=>report('error '+e));
</script>`
	h := handler(b)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/result":
			result <- r.URL.RawQuery
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(strings.Replace(string(page), "</head>", script+"</head>", 1)))
		default:
			h.ServeHTTP(w, r)
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "chromium", "--headless", "--disable-gpu", "--no-first-run", "--disable-background-networking", "--user-data-dir="+t.TempDir(), srv.URL)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Signal(os.Interrupt); _ = cmd.Wait() }()
	for _, want := range []struct {
		name string
		us   float64
	}{{"moved", 1555}, {"stopped", 0}, {"powered", 1500}, {"cut", 0}} {
		select {
		case got := <-result:
			f.mu.Lock()
			us := f.out[1]
			f.mu.Unlock()
			if got != want.name || us != want.us {
				t.Fatalf("got %s at %v, want %s at %v", got, us, want.name, want.us)
			}
		case <-ctx.Done():
			t.Fatalf("timed out before %s", want.name)
		}
	}
}
