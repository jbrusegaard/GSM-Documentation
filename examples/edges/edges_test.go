package edges

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	gremlingo "github.com/apache/tinkerpop/gremlin-go/v3/driver"
	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// The tests use the canonical labels (person / topic / subscribes_to) and
// stay isolated by scoping every read to the vertex and edge IDs the test
// itself created; the live suite runs with -p 1, so no other package's data
// is in flight.

// seedPerson creates a person and registers its cleanup right away, so a
// later failure in the test cannot leak the vertex.
func seedPerson(t *testing.T, db *driver.GremlinDriver, name string) Person {
	t.Helper()
	p := Person{Name: name}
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

// seedEdge creates a subscribes_to edge between the endpoints and registers
// its cleanup right away, so a later failure in the test cannot leak the
// edge.
func seedEdge(t *testing.T, db *driver.GremlinDriver, from, to any, weight float64) SubscribesTo {
	t.Helper()
	sub := SubscribesTo{Weight: weight}
	if err := driver.CreateEdge(db, &sub, from, to); err != nil {
		t.Fatalf("seed: create edge %v -> %v: %v", from, to, err)
	}
	id := sub.ID
	t.Cleanup(func() {
		if err := <-db.G().E(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop edge %v: %v", id, err)
		}
	})
	return sub
}

// edgeByID loads one edge by its graph ID.
func edgeByID(t *testing.T, db *driver.GremlinDriver, id any) SubscribesTo {
	t.Helper()
	sub, err := driver.Edge[SubscribesTo](db).ID(id)
	if err != nil {
		t.Fatalf("edge lookup %v: %v", id, err)
	}
	return sub
}

// fromCount counts the edges leaving a vertex.
func fromCount(t *testing.T, db *driver.GremlinDriver, vertex any) int {
	t.Helper()
	n, err := driver.Edge[SubscribesTo](db).From(vertex).Count()
	if err != nil {
		t.Fatalf("count from %v: %v", vertex, err)
	}
	return n
}

// toCount counts the edges arriving at a vertex.
func toCount(t *testing.T, db *driver.GremlinDriver, vertex any) int {
	t.Helper()
	n, err := driver.Edge[SubscribesTo](db).To(vertex).Count()
	if err != nil {
		t.Fatalf("count to %v: %v", vertex, err)
	}
	return n
}

// pins the create-edge page section: struct endpoints and raw-ID endpoints
// both create the edge, the generated edge ID is written back to the struct,
// and the timestamps are stamped.
func TestCreateEdge(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	carol := seedPerson(t, db, "carol")
	graphs := seedTopic(t, db, "graphs")

	sub, err := CreateSubscription(db, &alice, &graphs)
	if err != nil {
		t.Fatalf("CreateSubscription: %v", err)
	}
	if sub.ID == nil {
		t.Fatal("CreateSubscription: edge ID not set on the struct after create")
	}
	if sub.Weight != 1.5 {
		t.Errorf("Weight = %v, want 1.5", sub.Weight)
	}
	if sub.CreatedAt.IsZero() || sub.LastModified.IsZero() {
		t.Errorf("CreateSubscription: timestamps not stamped: created=%v lastModified=%v",
			sub.CreatedAt, sub.LastModified)
	}
	t.Cleanup(func() {
		if err := <-db.G().E(sub.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop edge %v: %v", sub.ID, err)
		}
	})

	// The stored properties round-trip through the edge query.
	got := edgeByID(t, db, sub.ID)
	if got.Weight != 1.5 {
		t.Errorf("stored Weight = %v, want 1.5", got.Weight)
	}
	if fromCount(t, db, &alice) != 1 || toCount(t, db, &graphs) != 1 {
		t.Errorf("endpoint counts after create: from(alice)=%d to(graphs)=%d, want 1/1",
			fromCount(t, db, &alice), toCount(t, db, &graphs))
	}

	// The raw-ID endpoint variant creates the same shape of edge.
	byID, err := CreateSubscriptionByID(db, carol.ID, graphs.ID)
	if err != nil {
		t.Fatalf("CreateSubscriptionByID: %v", err)
	}
	if byID.ID == nil || byID.Weight != 3.0 {
		t.Fatalf("CreateSubscriptionByID: ID=%v Weight=%v, want an ID and 3.0", byID.ID, byID.Weight)
	}
	t.Cleanup(func() {
		if err := <-db.G().E(byID.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop edge %v: %v", byID.ID, err)
		}
	})
	if w := edgeByID(t, db, byID.ID).Weight; w != 3.0 {
		t.Errorf("stored Weight = %v, want 3.0", w)
	}
	if n := fromCount(t, db, carol.ID); n != 1 {
		t.Errorf("from(carol raw ID) = %d, want 1", n)
	}
}

// pins the save-edge-update page section: SaveEdge with the ID set updates
// the properties in place and never re-points the endpoints.
func TestSaveEdgeUpdate(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	carol := seedPerson(t, db, "carol")
	graphs := seedTopic(t, db, "graphs")
	gremlins := seedTopic(t, db, "gremlins")

	sub := seedEdge(t, db, &alice, &graphs, 1.5)
	before := edgeByID(t, db, sub.ID)
	time.Sleep(25 * time.Millisecond)

	// Update with different endpoints passed in: the update path matches the
	// edge by ID and label, so the endpoints must stay untouched.
	sub.Weight = 2.5
	if err := SaveSubscription(db, &sub, &carol, &gremlins); err != nil {
		t.Fatalf("SaveSubscription: %v", err)
	}

	got := edgeByID(t, db, sub.ID)
	if got.Weight != 2.5 {
		t.Errorf("Weight after update = %v, want 2.5", got.Weight)
	}
	if !got.LastModified.After(before.LastModified) {
		t.Errorf("LastModified not refreshed: %v -> %v", before.LastModified, got.LastModified)
	}
	if !got.CreatedAt.Equal(before.CreatedAt) {
		t.Errorf("CreatedAt changed on update: %v -> %v", before.CreatedAt, got.CreatedAt)
	}
	if n := fromCount(t, db, &alice); n != 1 {
		t.Errorf("from(alice) after update = %d, want 1 (the update must not re-point the edge)", n)
	}
	if n := fromCount(t, db, &carol); n != 0 {
		t.Errorf("from(carol) after update = %d, want 0 (passed-in endpoints are ignored on update)", n)
	}
	if n := toCount(t, db, &graphs); n != 1 {
		t.Errorf("to(graphs) after update = %d, want 1", n)
	}
	if n := toCount(t, db, &gremlins); n != 0 {
		t.Errorf("to(gremlins) after update = %d, want 0", n)
	}
}

// pins the from-to page section: From and To accept structs and raw IDs and
// return the edges leaving or arriving at the vertex.
func TestFromTo(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	bob := seedPerson(t, db, "bob")
	carol := seedPerson(t, db, "carol")
	graphs := seedTopic(t, db, "graphs")
	gremlins := seedTopic(t, db, "gremlins")
	aliceEdge := seedEdge(t, db, &alice, &graphs, 1.5)
	seedEdge(t, db, &carol, &graphs, 3.0)

	fromAlice, err := FromSubscriptions(db, &alice)
	if err != nil {
		t.Fatalf("FromSubscriptions: %v", err)
	}
	if len(fromAlice) != 1 || fromAlice[0].Weight != 1.5 {
		t.Errorf("FromSubscriptions(alice) = %+v, want exactly one edge with weight 1.5", fromAlice)
	}
	// The reloaded edge is the one just created (IDs are compared as text:
	// the struct carries a uuid.UUID, a loaded query returns a string).
	if len(fromAlice) == 1 && fmt.Sprint(fromAlice[0].ID) != fmt.Sprint(aliceEdge.ID) {
		t.Errorf("FromSubscriptions: edge ID = %v, want %v", fromAlice[0].ID, aliceEdge.ID)
	}

	// A vertex with no matching edges returns no results, not an error.
	fromBob, err := FromSubscriptions(db, &bob)
	if err != nil {
		t.Fatalf("FromSubscriptions(bob): %v", err)
	}
	if len(fromBob) != 0 {
		t.Errorf("FromSubscriptions(bob) = %+v, want no results", fromBob)
	}

	// The To direction counts arrivals at the topic.
	toGraphs, err := ToSubscriptions(db, &graphs)
	if err != nil {
		t.Fatalf("ToSubscriptions: %v", err)
	}
	var weights []float64
	for _, e := range toGraphs {
		weights = append(weights, e.Weight)
	}
	slices.Sort(weights)
	if !slices.Equal(weights, []float64{1.5, 3.0}) {
		t.Errorf("ToSubscriptions(graphs) weights = %v, want [1.5 3.0]", weights)
	}
	toGremlins, err := ToSubscriptions(db, &gremlins)
	if err != nil {
		t.Fatalf("ToSubscriptions(gremlins): %v", err)
	}
	if len(toGremlins) != 0 {
		t.Errorf("ToSubscriptions(gremlins) = %+v, want no results", toGremlins)
	}
}

// pins the between-pair page section: From+To matches one pair and Take
// returns the ErrNotFound sentinel when the pair has no edge.
func TestBetweenPair(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	bob := seedPerson(t, db, "bob")
	graphs := seedTopic(t, db, "graphs")
	seedEdge(t, db, &alice, &graphs, 1.5)

	sub, err := SubscriptionBetween(db, &alice, &graphs)
	if err != nil {
		t.Fatalf("SubscriptionBetween: %v", err)
	}
	if sub.Weight != 1.5 {
		t.Errorf("Weight = %v, want 1.5", sub.Weight)
	}

	_, err = SubscriptionBetween(db, &bob, &graphs)
	if !errors.Is(err, gsmtypes.ErrNotFound) {
		t.Errorf("SubscriptionBetween(bob, graphs) error = %v, want the ErrNotFound sentinel", err)
	}
}

// pins the delete-unsubscribe page section: Delete scoped by From+To drops
// exactly the one edge between the pair.
func TestDeleteUnsubscribe(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	carol := seedPerson(t, db, "carol")
	graphs := seedTopic(t, db, "graphs")
	aliceEdge := seedEdge(t, db, &alice, &graphs, 1.5)
	carolEdge := seedEdge(t, db, &carol, &graphs, 3.0)

	if err := Unsubscribe(db, &alice, &graphs); err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}

	if n := fromCount(t, db, &alice); n != 0 {
		t.Errorf("from(alice) after delete = %d, want 0", n)
	}
	if _, err := driver.Edge[SubscribesTo](db).ID(aliceEdge.ID); !errors.Is(err, gsmtypes.ErrNotFound) {
		t.Errorf("edge lookup after delete error = %v, want the ErrNotFound sentinel", err)
	}
	if n := toCount(t, db, &graphs); n != 1 {
		t.Errorf("to(graphs) after delete = %d, want 1 (the other pair survives)", n)
	}
	if w := edgeByID(t, db, carolEdge.ID).Weight; w != 3.0 {
		t.Errorf("carol's edge Weight = %v, want 3.0 (untouched)", w)
	}
}

// pins the constraint "From/To are only supported on edge queries" and the
// From/To × PreQuery incompatibility in both directions. None of these send
// a request: the query builder rejects the chain up front.
func TestFromToConstraints(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")

	_, err := driver.Model[Person](db).From(&alice).Find()
	if err == nil || !strings.Contains(err.Error(), "only supported on edge queries") {
		t.Errorf("Model.From error = %v, want an edge-query-only error", err)
	}

	// From after PreQuery.
	_, err = driver.Edge[SubscribesTo](db).
		PreQuery(gremlingo.T__.V()).
		From(&alice).
		Find()
	if err == nil || !strings.Contains(err.Error(), "cannot be combined with PreQuery") {
		t.Errorf("PreQuery+From error = %v, want an incompatibility error", err)
	}

	// PreQuery after From.
	_, err = driver.Edge[SubscribesTo](db).
		From(&alice).
		PreQuery(gremlingo.T__.V()).
		Find()
	if err == nil || !strings.Contains(err.Error(), "cannot be combined with From/To") {
		t.Errorf("From+PreQuery error = %v, want an incompatibility error", err)
	}

	// Preload is not supported on edge queries either.
	_, err = driver.Edge[SubscribesTo](db).
		From(&alice).
		Preload("Whatever").
		Take()
	if err == nil || !strings.Contains(err.Error(), "preload: not supported on edge queries") {
		t.Errorf("Edge.Preload error = %v, want an unsupported-preload error", err)
	}

	// Edge[E] fails fast when E is not an edge type.
	_, err = driver.Edge[Person](db).Find()
	if err == nil || !strings.Contains(err.Error(), "does not implement EdgeType") {
		t.Errorf("Edge[Person] error = %v, want a fail-fast type error", err)
	}
}

// listPropsEdge is a test-only edge model, deliberately outside the embedded
// regions and under its own snake-cased "list_props_edge" label, for pinning
// the slice-field caveat below.
type listPropsEdge struct {
	gsmtypes.Edge
	Tags []string `gremlin:"tags"`
}

// pins the slice-field caveat: an edge model with a slice field is accepted
// by TinkerGraph, and the slice is stored as a single list-valued property.
func TestEdgeSliceProperty(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	graphs := seedTopic(t, db, "graphs")

	sub := listPropsEdge{Tags: []string{"alpha", "beta"}}
	if err := driver.CreateEdge(db, &sub, &alice, &graphs); err != nil {
		t.Fatalf("create list-valued edge: %v", err)
	}
	t.Cleanup(func() {
		if err := <-db.G().E(sub.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop edge %v: %v", sub.ID, err)
		}
	})

	// Label+ID-scoped raw read: the property exists and is a single value
	// whose value is the list — values("tags") counts exactly one.
	res, err := db.G().E(sub.ID).HasLabel("list_props_edge").Values("tags").Count().Next()
	if err != nil {
		t.Fatalf("raw read %v: %v", sub.ID, err)
	}
	if n, ok := res.Data.(int64); !ok || n != 1 {
		t.Fatalf("values(tags) count = %v (%T), want 1 (a single property value)", res.Data, res.Data)
	}
	res, err = db.G().E(sub.ID).HasLabel("list_props_edge").ValueMap().Next()
	if err != nil {
		t.Fatalf("raw read %v: %v", sub.ID, err)
	}
	data, ok := res.Data.(map[any]any)
	if !ok {
		t.Fatalf("raw read %v: unexpected valueMap type %T", sub.ID, res.Data)
	}
	tags, ok := data["tags"].([]any)
	if !ok || !slices.Equal(tags, []any{"alpha", "beta"}) {
		t.Errorf("stored tags = %#v, want the list value [alpha beta]", data["tags"])
	}
}
