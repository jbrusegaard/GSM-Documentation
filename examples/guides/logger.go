package guides

import (
	"log"
	"log/slog"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	gsmlog "github.com/jbrusegaard/graph-struct-manager/log"
)

// #region slog-logger
// OpenWithSlog routes the driver's logs through an application's own
// *slog.Logger: gsmlog.NewSlogLogger adapts it to the driver's Logger
// interface, keeping your handlers, attributes, and output destination.
// Passing nil falls back to slog.Default().
func OpenWithSlog(url string, l *slog.Logger) (*driver.GremlinDriver, error) {
	return driver.Open(url, driver.Config{
		Driver: driver.Gremlin,
		Logger: gsmlog.NewSlogLogger(l),
	})
}

// #endregion slog-logger

// #region stdlib-logger
// stdlibLogger adapts the standard library's *log.Logger to the driver's
// four-method Logger interface. Any type with these four printf methods —
// Debugf, Infof, Warnf, Errorf — can serve as driver.Config.Logger.
type stdlibLogger struct{ l *log.Logger }

func (w stdlibLogger) Debugf(format string, args ...any) { w.l.Printf("DEBUG "+format, args...) }
func (w stdlibLogger) Infof(format string, args ...any)  { w.l.Printf("INFO "+format, args...) }
func (w stdlibLogger) Warnf(format string, args ...any)  { w.l.Printf("WARN "+format, args...) }
func (w stdlibLogger) Errorf(format string, args ...any) { w.l.Printf("ERROR "+format, args...) }

// OpenWithStdlibLogger opens a driver whose logs go to the stdlib
// *log.Logger through the wrapper: driver.Config.Logger replaces the
// default logger completely.
func OpenWithStdlibLogger(url string, l *log.Logger) (*driver.GremlinDriver, error) {
	return driver.Open(url, driver.Config{
		Driver: driver.Gremlin,
		Logger: stdlibLogger{l: l},
	})
}

// #endregion stdlib-logger
