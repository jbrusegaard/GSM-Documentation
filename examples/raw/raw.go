// Package raw holds the code examples for the Raw Gremlin & Debugging
// concept page. Every block shown on the site is embedded from this package,
// and the tests in this package run the examples against a live Gremlin
// server.
package raw

import (
	"fmt"
	"log/slog"
	"sync"

	gremlingo "github.com/apache/tinkerpop/gremlin-go/v3/driver"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
	gsmlog "github.com/jbrusegaard/graph-struct-manager/log"
)

// #region models
// Person is the vertex model these examples query: the embedded gsmtypes.
// Vertex supplies the ID and timestamps, and the gremlin tags map the other
// fields to vertex properties.
type Person struct {
	gsmtypes.Vertex
	Name string `gremlin:"name"`
	Age  int    `gremlin:"age"`
}

// Label stores this package's people under their own "raw_person" label, so
// label-scoped raw reads see only this package's vertices.
func (Person) Label() string { return "raw_person" }

// Topic is a plain vertex model: with no Label method, the snake-cased
// struct name "topic" is its label.
type Topic struct {
	gsmtypes.Vertex
	Title string `gremlin:"title"`
}

// SubscribesTo is an edge model: its snake-cased name is the edge label
// "subscribes_to", which driver.CreateEdge stamps on the edges it creates.
type SubscribesTo struct {
	gsmtypes.Edge
	Weight float64 `gremlin:"weight"`
}

// #endregion models

// #region raw-query
// FindPersonRaw runs a RawQuery for one person by name. db.Label starts the
// query under an explicit label: a raw query carries no model, so the label
// is named on every call. Next runs the traversal and returns the first
// result — here the element map of the matched vertex: its id, label, and
// properties.
func FindPersonRaw(db *driver.GremlinDriver, name string) (*gremlingo.Result, error) {
	return db.Label("raw_person").
		Has("name", name).
		Next()
}

// AllPeopleRaw lists every raw_person vertex: ToList runs the traversal and
// returns all of its results instead of just the first.
func AllPeopleRaw(db *driver.GremlinDriver) ([]*gremlingo.Result, error) {
	return db.Label("raw_person").ToList()
}

// #endregion raw-query

// #region raw-where
// PeopleAgedBetween narrows the raw query two ways: Has adds a property
// condition — the value, a P predicate here, is passed to the server's has
// step as-is — and Where attaches any anonymous Gremlin step as a where
// condition. Both only extend the traversal; nothing runs until Next or
// ToList is called.
func PeopleAgedBetween(db *driver.GremlinDriver, low, high int) ([]*gremlingo.Result, error) {
	return db.Label("raw_person").
		Has("age", gremlingo.P.Gte(low)).
		Where(gremlingo.T__.Has("age", gremlingo.P.Lte(high))).
		ToList()
}

// #endregion raw-where

// #region pre-query
// SubscribersOf loads the people subscribed to a topic as Person models.
// PreQuery replaces the query's default V() start with the given traversal —
// the people at the other end of the topic's subscribes_to edges — while the
// query still applies its own label filter, value-map read, and hooks.
func SubscribersOf(db *driver.GremlinDriver, topicID any) ([]Person, error) {
	return driver.Model[Person](db).
		PreQuery(db.G().V(topicID).In("subscribes_to")).
		Find()
}

// #endregion pre-query

// #region g-escape
// TopicTitles runs a plain Gremlin traversal on the driver's traversal
// source: db.G() hands out the same source the model queries start from.
// The results are raw gremlingo results — nothing is loaded into structs.
func TopicTitles(db *driver.GremlinDriver, personID any) ([]string, error) {
	results, err := db.G().V(personID).
		Out("subscribes_to").
		Values("title").
		ToList()
	if err != nil {
		return nil, fmt.Errorf("topic titles: %w", err)
	}
	titles := make([]string, 0, len(results))
	for _, result := range results {
		titles = append(titles, result.GetString())
	}
	return titles, nil
}

// #endregion g-escape

// #region custom-logger
// captureLogger records the driver's log lines. Any type implementing the
// four printf methods of log.Logger can take over the driver's logging.
type captureLogger struct {
	mu    sync.Mutex
	lines []string
}

func (l *captureLogger) Debugf(format string, args ...any) { l.record(format, args...) }
func (l *captureLogger) Infof(format string, args ...any)  { l.record(format, args...) }
func (l *captureLogger) Warnf(format string, args ...any)  { l.record(format, args...) }
func (l *captureLogger) Errorf(format string, args ...any) { l.record(format, args...) }

func (l *captureLogger) record(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

// OpenWithLogger opens a second driver whose logs land in the returned
// logger: Config.Logger replaces the default logger for that driver.
func OpenWithLogger(url string) (*driver.GremlinDriver, *captureLogger, error) {
	logger := &captureLogger{}
	db, err := driver.Open(url, driver.Config{Logger: logger})
	return db, logger, err
}

// OpenWithSlogLogger routes the driver's logs through an application's own
// *slog.Logger: log.NewSlogLogger adapts it to the driver's Logger
// interface, keeping your handlers, attributes, and output destination.
func OpenWithSlogLogger(url string, l *slog.Logger) (*driver.GremlinDriver, error) {
	db, err := driver.Open(url, driver.Config{Logger: gsmlog.NewSlogLogger(l)})
	return db, err
}

// #endregion custom-logger
