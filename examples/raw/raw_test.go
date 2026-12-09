package raw

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"

	gremlingo "github.com/apache/tinkerpop/gremlin-go/v3/driver"
	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// The tests seed people under the raw_person label (this package's own) and
// topics and edges under the canonical topic / subscribes_to labels. Reads
// are scoped to the package's own label or to the vertex, edge, or topic IDs
// the test itself created, and every assertion checks only this test's
// vertices, so stale state from an interrupted run cannot change a result.

// seedPerson creates a person and registers the vertex's cleanup right away,
// so a mid-test failure cannot leak the vertex.
func seedPerson(t *testing.T, db *driver.GremlinDriver, name string, age int) Person {
	t.Helper()
	p := Person{Name: name, Age: age}
	if err := driver.Create(db, &p); err != nil {
		t.Fatalf("seed: create person %s: %v", name, err)
	}
	id := p.ID
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop person %v: %v", id, err)
		}
	})
	return p
}

// seedTopic creates a topic and registers its cleanup right away.
func seedTopic(t *testing.T, db *driver.GremlinDriver, title string) Topic {
	t.Helper()
	tp := Topic{Title: title}
	if err := driver.Create(db, &tp); err != nil {
		t.Fatalf("seed: create topic %s: %v", title, err)
	}
	id := tp.ID
	t.Cleanup(func() {
		if err := <-db.G().V(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop topic %v: %v", id, err)
		}
	})
	return tp
}

// seedSubscribesTo creates a "subscribes_to" edge with driver.CreateEdge
// (the SubscribesTo model supplies the label) and registers its cleanup by
// edge ID right away.
func seedSubscribesTo(t *testing.T, db *driver.GremlinDriver, from, to any, weight float64) SubscribesTo {
	t.Helper()
	sub := SubscribesTo{Weight: weight}
	if err := driver.CreateEdge(db, &sub, from, to); err != nil {
		t.Fatalf("seed: create subscribes_to edge %v -> %v: %v", from, to, err)
	}
	id := sub.ID
	t.Cleanup(func() {
		if err := <-db.G().E(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop edge %v: %v", id, err)
		}
	})
	return sub
}

// elementRow asserts the raw result is an element map and returns it.
func elementRow(t *testing.T, res *gremlingo.Result) map[any]any {
	t.Helper()
	row, ok := res.GetInterface().(map[any]any)
	if !ok {
		t.Fatalf("raw result: unexpected element map type %T (%v)", res.GetInterface(), res.GetInterface())
	}
	return row
}

// resultNames renders the names of raw ToList results. Those arrive as
// gremlingo vertices whose properties are a list of *VertexProperty values,
// with the property key carried on the embedded Label field.
func resultNames(t *testing.T, results []*gremlingo.Result) []string {
	t.Helper()
	names := make([]string, 0, len(results))
	for _, res := range results {
		vertex, err := res.GetVertex()
		if err != nil {
			t.Fatalf("raw result: not a vertex: %v (%T)", err, res.GetInterface())
		}
		props, ok := vertex.Properties.([]any)
		if !ok {
			t.Fatalf("raw result: unexpected properties type %T (%v)", vertex.Properties, vertex.Properties)
		}
		name := ""
		for _, p := range props {
			prop, ok := p.(*gremlingo.VertexProperty)
			if !ok {
				t.Fatalf("raw result: unexpected property type %T (%v)", p, p)
			}
			if prop.Label == "name" {
				name, _ = prop.Value.(string)
			}
		}
		names = append(names, name)
	}
	return names
}

// capturedLines returns a copy of the lines a captureLogger recorded.
func capturedLines(l *captureLogger) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.lines)
}

// hasLine reports whether the logger captured a line containing substr.
func hasLine(l *captureLogger, substr string) bool {
	return strings.Contains(strings.Join(capturedLines(l), "\n"), substr)
}

func TestRawQueryNextAndToList(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPerson(t, db, "alice", 28)
	seedPerson(t, db, "bob", 35)
	seedPerson(t, db, "carol", 19)

	// Next returns the first match as an element map: id, label, and the
	// stored properties.
	res, err := FindPersonRaw(db, "alice")
	if err != nil {
		t.Fatalf("FindPersonRaw: %v", err)
	}
	row := elementRow(t, res)
	if row["name"] != "alice" || row["label"] != "raw_person" {
		t.Errorf("Next row = %v, want name=alice label=raw_person", row)
	}
	// The id key is present; its value is not compared, so a stale duplicate
	// left by an interrupted run (same name, age, and label) cannot flake it.
	if row["id"] == nil {
		t.Error("Next row has no id")
	}
	// The element map's scalars arrive as gremlin wire types: int64 here.
	if age, ok := row["age"].(int64); !ok || age != 28 {
		t.Errorf("Next row age = %v (%T), want int64(28)", row["age"], row["age"])
	}

	// A miss is an error: RawQuery wraps the gremlin failure instead of
	// returning the gsmtypes.ErrNotFound sentinel the typed queries use.
	if _, err := FindPersonRaw(db, "nobody-404"); err == nil {
		t.Error("FindPersonRaw(missing) = nil error, want wrapped not-found")
	} else if !strings.Contains(err.Error(), "raw query next label raw_person") {
		t.Errorf("FindPersonRaw(missing) error = %v, want the raw-query wrapper", err)
	}

	// ToList returns every result under the label. The exact count is not
	// asserted: other tests in this package seed people under the same
	// label, and the suite is serialized, not order-isolated.
	all, err := AllPeopleRaw(db)
	if err != nil {
		t.Fatalf("AllPeopleRaw: %v", err)
	}
	names := resultNames(t, all)
	for _, want := range []string{"alice", "bob", "carol"} {
		if !slices.Contains(names, want) {
			t.Errorf("AllPeopleRaw names = %v, want them to include %q", names, want)
		}
	}
}

// resultIDs renders the graph IDs of raw ToList results as strings.
func resultIDs(t *testing.T, results []*gremlingo.Result) []string {
	t.Helper()
	ids := make([]string, 0, len(results))
	for _, res := range results {
		vertex, err := res.GetVertex()
		if err != nil {
			t.Fatalf("raw result: not a vertex: %v (%T)", err, res.GetInterface())
		}
		ids = append(ids, fmt.Sprint(vertex.Id))
	}
	return ids
}

func TestRawWhereRange(t *testing.T) {
	db := testdb.OpenTestDB(t)
	young := seedPerson(t, db, "w-young", 19)
	adult := seedPerson(t, db, "w-adult", 25)
	senior := seedPerson(t, db, "w-senior", 40)

	// Has carries a predicate value to the has step, Where attaches an
	// anonymous traversal — together they bound the age from both sides.
	got, err := PeopleAgedBetween(db, 20, 30)
	if err != nil {
		t.Fatalf("PeopleAgedBetween: %v", err)
	}
	// The age range cannot be ID-scoped, so the assertions are: this test's
	// w-adult vertex appears exactly once, and its two out-of-range vertices
	// do not appear at all. Stale vertices from an interrupted run, if any,
	// have different IDs and cannot change either.
	ids := resultIDs(t, got)
	adultID := fmt.Sprint(adult.ID)
	occurrences := 0
	for _, id := range ids {
		if id == adultID {
			occurrences++
		}
	}
	if occurrences != 1 {
		t.Errorf("PeopleAgedBetween(20, 30) IDs = %v, want %s exactly once", ids, adultID)
	}
	for name, out := range map[string]Person{"w-young": young, "w-senior": senior} {
		if slices.Contains(ids, fmt.Sprint(out.ID)) {
			t.Errorf("PeopleAgedBetween(20, 30) IDs = %v, want %s (%v) excluded", ids, name, out.ID)
		}
	}
}

func TestPreQueryCustomStart(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice", 28)
	seedPerson(t, db, "carol", 19) // subscribed to nothing: must not appear
	graphs := seedTopic(t, db, "graphs")
	seedSubscribesTo(t, db, &alice, &graphs, 1.5)

	// The custom start walks the topic's incoming edges, and the query's
	// own label filter, read, and hooks still apply.
	got, err := SubscribersOf(db, graphs.ID)
	if err != nil {
		t.Fatalf("SubscribersOf: %v", err)
	}
	if len(got) != 1 || got[0].Name != "alice" || got[0].Age != 28 {
		t.Errorf("SubscribersOf = %+v, want exactly alice (28)", got)
	} else if fmt.Sprint(got[0].ID) != fmt.Sprint(alice.ID) {
		t.Errorf("SubscribersOf loaded ID = %v, want %v", got[0].ID, alice.ID)
	}

	// A topic nobody subscribes to loads no people, not an error.
	empty := seedTopic(t, db, "ghost-topic")
	got, err = SubscribersOf(db, empty.ID)
	if err != nil {
		t.Fatalf("SubscribersOf(empty): %v", err)
	}
	if len(got) != 0 {
		t.Errorf("SubscribersOf(empty) = %+v, want no people", got)
	}

	// PreQuery cannot be combined with the edge endpoint steps; the query
	// builder rejects both orderings before anything is sent.
	_, err = driver.Edge[SubscribesTo](db).
		PreQuery(db.G().V(alice.ID)).
		From(alice.ID).
		Find()
	if err == nil || !strings.Contains(err.Error(), "from: cannot be combined with PreQuery") {
		t.Errorf("PreQuery+From = %v, want the combination error", err)
	}
	_, err = driver.Edge[SubscribesTo](db).
		From(alice.ID).
		PreQuery(db.G().V(alice.ID)).
		Find()
	if err == nil || !strings.Contains(err.Error(), "prequery: cannot be combined with From/To") {
		t.Errorf("From+PreQuery = %v, want the combination error", err)
	}
}

func TestGEscapeTopicTitles(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice", 28)
	graphs := seedTopic(t, db, "graphs")
	databases := seedTopic(t, db, "databases")
	seedSubscribesTo(t, db, &alice, &graphs, 1.5)
	seedSubscribesTo(t, db, &alice, &databases, 3.0)

	titles, err := TopicTitles(db, alice.ID)
	if err != nil {
		t.Fatalf("TopicTitles: %v", err)
	}
	slices.Sort(titles)
	if !slices.Equal(titles, []string{"databases", "graphs"}) {
		t.Errorf("TopicTitles = %v, want [databases graphs]", titles)
	}
}

// taggedPerson is a second vertex model with a multi-value property, used
// only by the multi-value pin below.
type taggedPerson struct {
	gsmtypes.Vertex
	Name string   `gremlin:"name"`
	Tags []string `gremlin:"tags"`
}

// Label keeps the pin's vertices under their own label.
func (taggedPerson) Label() string { return "raw_tagged_person" }

// pins v0.6.5 behavior; revisit at update pass.
// On the documented 3.7.4 server, RawQuery.Next's elementMap read returns a
// multi-valued property intact as a list — the page's forward-looking note
// about 3.8.x servers ties to this test.
func TestRawNextKeepsMultiValuedOn374(t *testing.T) {
	db := testdb.OpenTestDB(t)
	v := taggedPerson{Name: "raw-tags", Tags: []string{"alpha", "beta"}}
	if err := driver.Create(db, &v); err != nil {
		t.Fatalf("create tagged person: %v", err)
	}
	id := v.ID
	t.Cleanup(func() {
		if err := <-db.G().V(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop tagged person %v: %v", id, err)
		}
	})

	res, err := db.Label("raw_tagged_person").Has("name", "raw-tags").Next()
	if err != nil {
		t.Fatalf("raw Next: %v", err)
	}
	row := elementRow(t, res)
	values, ok := row["tags"].([]any)
	if !ok {
		t.Fatalf("Expected all stored tags as a list in Next result, got %T (%v)", row["tags"], row["tags"])
	}
	got := make([]string, 0, len(values))
	for _, value := range values {
		tag, isStr := value.(string)
		if !isStr {
			t.Fatalf("Expected string tag in Next result, got %T (%v)", value, value)
		}
		got = append(got, tag)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"alpha", "beta"}) {
		t.Errorf("Expected tags [alpha beta], got %v", values)
	}
}

func TestCustomLoggerCapture(t *testing.T) {
	// This test opens its own capture-logger drivers, so it uses the local
	// two-line skip gate instead of testdb.OpenTestDB.
	if os.Getenv("GSM_LIVE") != "1" {
		t.Skip("set GSM_LIVE=1 and docker compose up -d")
	}

	// With GSM_DEBUG on, every query the driver runs also lands in the
	// logger — the assertions below check both kinds of line.
	t.Setenv("GSM_DEBUG", "true")
	db, logger, err := OpenWithLogger(testURL())
	if err != nil {
		t.Fatalf("OpenWithLogger: %v", err)
	}
	t.Cleanup(db.Close)

	// Opening the driver itself logs a line.
	if !hasLine(logger, "Opening driver with url:") {
		t.Errorf("captured lines = %v, want the opening line", capturedLines(logger))
	}
	seedPerson(t, db, "log-alice", 28)
	if _, err := FindPersonRaw(db, "log-alice"); err != nil {
		t.Fatalf("FindPersonRaw on custom-logger driver: %v", err)
	}
	if !hasLine(logger, "Running Query: g.V().hasLabel('raw_person')") {
		t.Errorf("captured lines = %v, want the raw query line", capturedLines(logger))
	}

	// NewSlogLogger routes the driver's logs through the app's own slog
	// logger — here, a text handler writing to a buffer.
	var buf bytes.Buffer
	slogDB, err := OpenWithSlogLogger(testURL(), slog.New(slog.NewTextHandler(&buf, nil)))
	if err != nil {
		t.Fatalf("OpenWithSlogLogger: %v", err)
	}
	t.Cleanup(slogDB.Close)
	if !strings.Contains(buf.String(), "Opening driver with url:") {
		t.Errorf("slog buffer = %q, want the opening line", buf.String())
	}
}

func TestGSMDebugLogsRunningQuery(t *testing.T) {
	// Local two-line skip gate: this test opens its own capture-logger
	// drivers rather than using testdb.OpenTestDB.
	if os.Getenv("GSM_LIVE") != "1" {
		t.Skip("set GSM_LIVE=1 and docker compose up -d")
	}

	// Hermetic against an ambient GSM_DEBUG=true: the empty value fails the
	// == "true" check, so the quiet driver below is quiet by construction.
	t.Setenv("GSM_DEBUG", "")

	// A driver opened without GSM_DEBUG=true dumps nothing: the variable is
	// read once, when the driver opens — setting it later changes nothing.
	quietDB, quiet, err := OpenWithLogger(testURL())
	if err != nil {
		t.Fatalf("OpenWithLogger: %v", err)
	}
	t.Cleanup(quietDB.Close)
	seeded := seedPerson(t, quietDB, "dbg-alice", 28)
	if _, err := quietDB.Label("raw_person").Has("name", "dbg-alice").ToList(); err != nil {
		t.Fatalf("quiet raw query: %v", err)
	}
	if hasLine(quiet, "Running Query:") {
		t.Errorf("quiet driver logged %v, want no Running Query lines", capturedLines(quiet))
	}

	t.Setenv("GSM_DEBUG", "true")
	debugDB, debug, err := OpenWithLogger(testURL())
	if err != nil {
		t.Fatalf("OpenWithLogger with GSM_DEBUG: %v", err)
	}
	t.Cleanup(debugDB.Close)

	// The raw query's dump is the exact traversal Next sends.
	if _, err := FindPersonRaw(debugDB, "dbg-alice"); err != nil {
		t.Fatalf("FindPersonRaw with GSM_DEBUG: %v", err)
	}
	want := "Running Query: g.V().hasLabel('raw_person').has('name','dbg-alice').elementMap()"
	if !hasLine(debug, want) {
		t.Errorf("debug lines = %v, want %q", capturedLines(debug), want)
	}

	// The model query's dump shows the projection GSM adds internally.
	if _, err := SubscribersOf(debugDB, seeded.ID); err != nil {
		t.Fatalf("SubscribersOf with GSM_DEBUG: %v", err)
	}
	foundValueMapLine := false
	for _, line := range capturedLines(debug) {
		if strings.Contains(line, "Running Query: ") &&
			strings.Contains(line, "hasLabel('raw_person')") &&
			strings.Contains(line, "valueMap(true") {
			foundValueMapLine = true
		}
	}
	if !foundValueMapLine {
		t.Errorf("debug lines = %v, want a valueMap projection line for the model query",
			capturedLines(debug))
	}
}

// testURL resolves the live server URL the same way testdb does.
func testURL() string {
	if url := os.Getenv("GSM_TEST_URL"); url != "" {
		return url
	}
	return "ws://localhost:8182"
}
