package guides

import (
	"bytes"
	"log"
	"log/slog"
	"strings"
	"testing"
)

// TestStdlibLoggerCapture pins the logger guide for the stdlib wrapper:
// opening the driver always logs into the application's logger, and the
// "Running Query" dump appears only on drivers opened with GSM_DEBUG=true.
func TestStdlibLoggerCapture(t *testing.T) {
	requireLive(t)
	// Hermetic against an ambient GSM_DEBUG=true: the empty value fails the
	// == "true" check, so the quiet driver below is quiet by construction.
	t.Setenv("GSM_DEBUG", "")

	var quiet bytes.Buffer
	quietDB, err := OpenWithStdlibLogger(guideTestURL(t), log.New(&quiet, "", 0))
	if err != nil {
		t.Fatalf("OpenWithStdlibLogger: %v", err)
	}
	t.Cleanup(quietDB.Close)

	if !strings.Contains(quiet.String(), "Opening driver with url:") {
		t.Errorf("quiet buffer = %q, want the opening line", quiet.String())
	}
	// A query runs on the quiet driver, but nothing is dumped: without
	// GSM_DEBUG=true at open time there is no Running Query line.
	if _, err := quietDB.Label("log_probe").ToList(); err != nil {
		t.Fatalf("quiet raw query: %v", err)
	}
	if strings.Contains(quiet.String(), "Running Query:") {
		t.Errorf("quiet buffer = %q, want no Running Query line", quiet.String())
	}

	t.Setenv("GSM_DEBUG", "true")
	var loud bytes.Buffer
	loudDB, err := OpenWithStdlibLogger(guideTestURL(t), log.New(&loud, "", 0))
	if err != nil {
		t.Fatalf("OpenWithStdlibLogger with GSM_DEBUG: %v", err)
	}
	t.Cleanup(loudDB.Close)
	// The opening line lands with or without GSM_DEBUG — pin it on the
	// loud leg too.
	if !strings.Contains(loud.String(), "Opening driver with url:") {
		t.Errorf("loud buffer = %q, want the opening line", loud.String())
	}
	if _, err := loudDB.Label("log_probe").ToList(); err != nil {
		t.Fatalf("loud raw query: %v", err)
	}
	if !strings.Contains(loud.String(), "Running Query: g.V()") ||
		!strings.Contains(loud.String(), "log_probe") {
		t.Errorf("loud buffer = %q, want the log_probe Running Query line", loud.String())
	}
}

// TestSlogLoggerRouting pins the logger guide for the slog adapter: an
// application-owned *slog.Logger receives the driver's logs, and
// gsmlog.NewSlogLogger(nil) falls back to slog.Default().
func TestSlogLoggerRouting(t *testing.T) {
	requireLive(t)
	t.Setenv("GSM_DEBUG", "")

	var buf bytes.Buffer
	db, err := OpenWithSlog(guideTestURL(t), slog.New(slog.NewTextHandler(&buf, nil)))
	if err != nil {
		t.Fatalf("OpenWithSlog: %v", err)
	}
	t.Cleanup(db.Close)
	if !strings.Contains(buf.String(), "Opening driver with url:") {
		t.Errorf("slog buffer = %q, want the opening line", buf.String())
	}

	// NewSlogLogger(nil) wraps slog.Default(), so the driver's lines land
	// in whatever the application set as the default logger.
	var defBuf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&defBuf, nil)))
	defer slog.SetDefault(prev)
	nilDB, err := OpenWithSlog(guideTestURL(t), nil)
	if err != nil {
		t.Fatalf("OpenWithSlog(nil): %v", err)
	}
	t.Cleanup(nilDB.Close)
	if !strings.Contains(defBuf.String(), "Opening driver with url:") {
		t.Errorf("default slog buffer = %q, want the opening line via slog.Default()",
			defBuf.String())
	}
}
