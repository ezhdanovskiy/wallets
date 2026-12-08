package application

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/ezhdanovskiy/wallets/internal/config"
	"github.com/ezhdanovskiy/wallets/internal/http"
)

func newTestApplication() *Application {
	log := zap.NewNop().Sugar()
	cfg := &config.Config{HttpPort: 0} // :0 — any free port
	return &Application{
		log:        log,
		cfg:        cfg,
		httpServer: http.NewServer(log, cfg.HttpPort, nil),
		stopped:    make(chan struct{}),
	}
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

// Stop from another goroutine while Run is serving: must not race (go test -race)
// and Run must return only after Stop has finished.
func TestApplication_StopWhileRunning(t *testing.T) {
	app := newTestApplication()
	done := runAsync(app)

	time.Sleep(50 * time.Millisecond)
	app.Stop()

	waitRun(t, done)
	select {
	case <-app.stopped:
	default:
		t.Fatal("Run returned before Stop finished")
	}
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
