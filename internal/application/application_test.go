package application

import (
	"fmt"
	"net"
	nethttp "net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/ezhdanovskiy/wallets/internal/config"
	"github.com/ezhdanovskiy/wallets/internal/dto"
	"github.com/ezhdanovskiy/wallets/internal/http"
)

func newTestApplication() *Application {
	return newTestApplicationWith(0, nil) // :0 — any free port
}

func newTestApplicationWith(port int, svc http.Service) *Application {
	log := zap.NewNop().Sugar()
	cfg := &config.Config{HttpPort: port}
	return &Application{
		log:        log,
		cfg:        cfg,
		httpServer: http.NewServer(log, cfg.HttpPort, svc),
		stopped:    make(chan struct{}),
	}
}

// blockingService blocks CreateWallet until release is closed.
type blockingService struct {
	http.Service
	entered chan struct{}
	release chan struct{}
}

func (s *blockingService) CreateWallet(dto.CreateWalletRequest) error {
	close(s.entered)
	<-s.release
	return nil
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func waitListening(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if c, err := net.Dial("tcp", addr); err == nil {
			c.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("server did not start listening on %s", addr)
}

func runAsync(app *Application) <-chan error {
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	return done
}

func waitRun(t *testing.T, done <-chan error) {
	t.Helper()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after Stop")
	}
}

// Stop from another goroutine while Run is serving must not race (go test -race).
func TestApplication_StopWhileRunning(t *testing.T) {
	app := newTestApplication()
	done := runAsync(app)

	time.Sleep(50 * time.Millisecond)
	app.Stop()

	waitRun(t, done)
}

// Run must not return while an in-flight request is still being drained by Stop:
// ListenAndServe returns as soon as Shutdown starts, so without waiting for Stop
// main would exit and cut the request off.
func TestApplication_RunWaitsForInFlightRequest(t *testing.T) {
	svc := &blockingService{entered: make(chan struct{}), release: make(chan struct{})}
	port := freePort(t)
	app := newTestApplicationWith(port, svc)
	done := runAsync(app)

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	waitListening(t, addr)

	respCode := make(chan int, 1)
	go func() {
		resp, err := nethttp.Post("http://"+addr+"/v1/wallets", "application/json", strings.NewReader(`{}`))
		if err != nil {
			respCode <- -1
			return
		}
		resp.Body.Close()
		respCode <- resp.StatusCode
	}()
	select {
	case <-svc.entered:
	case code := <-respCode:
		t.Fatalf("request finished (code=%d) without reaching the handler", code)
	case <-time.After(5 * time.Second):
		t.Fatal("request did not reach the handler")
	}

	go app.Stop()

	select {
	case err := <-done:
		t.Fatalf("Run returned (err=%v) while a request was still in flight", err)
	case <-time.After(200 * time.Millisecond):
	}

	close(svc.release)
	require.Equal(t, nethttp.StatusOK, <-respCode)
	waitRun(t, done)
}

// A signal can arrive before Run starts: Stop must still take effect,
// otherwise the process ignores SIGTERM and hangs.
func TestApplication_StopBeforeRun(t *testing.T) {
	app := newTestApplication()
	app.Stop()

	waitRun(t, runAsync(app))
}

func TestApplication_StopTwice(t *testing.T) {
	app := newTestApplication()
	done := runAsync(app)

	time.Sleep(50 * time.Millisecond)
	app.Stop()
	app.Stop()

	waitRun(t, done)
}
