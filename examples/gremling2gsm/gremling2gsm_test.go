package gremling2gsm

import (
	"fmt"
	"slices"
	"testing"

	gremlingo "github.com/apache/tinkerpop/gremlin-go/v3/driver"
	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
)

// seeded holds one test's seed data: the three people, the "graphs" topic,
// and the two seeded subscribes_to edges (alice 1.5, carol 3.0).
type seeded struct {
	alice, bob, carol Person
	graphs            Topic
}

// seed creates the page's people — alice (28, alice@example.com), bob (35),
// carol (19) — the "graphs" topic, and the two seeded edges, registering
// every cleanup before the next creation so a mid-seed error cannot leak.
func seed(t *testing.T, db *driver.GremlinDriver) seeded {
	t.Helper()
	specs := []Person{
		{Name: "alice", Email: "alice@example.com", Age: 28},
		{Name: "bob", Email: "bob@example.com", Age: 35},
		{Name: "carol", Email: "carol@example.com", Age: 19},
	}
	var data seeded
	for _, spec := range specs {
		p := spec
		if err := driver.Create(db, &p); err != nil {
			t.Fatalf("seed: create %s: %v", p.Name, err)
		}
		id := p.ID
		t.Cleanup(func() { dropVertex(t, db, id) })
		switch p.Name {
		case "alice":
			data.alice = p
		case "bob":
			data.bob = p
		case "carol":
			data.carol = p
		}
	}

	graphs := Topic{Title: "graphs"}
	if err := driver.Create(db, &graphs); err != nil {
		t.Fatalf("seed: create topic: %v", err)
	}
	t.Cleanup(func() { dropVertex(t, db, graphs.ID) })
	data.graphs = graphs

	for _, e := range []struct {
		person Person
		weight float64
	}{
		{data.alice, 1.5},
		{data.carol, 3.0},
	} {
		sub, err := Subscribe(db, &e.person, &graphs, e.weight)
		if err != nil {
			t.Fatalf("seed: create edge: %v", err)
		}
		id := sub.ID
		t.Cleanup(func() { dropEdge(t, db, id) })
	}
	return data
}

// dropVertex / dropEdge are the cleanups: gremlingo v3.7.4 Iterate returns
// a channel, not an error.
func dropVertex(t *testing.T, db *driver.GremlinDriver, id any) {
	t.Helper()
	if err := <-db.G().V(id).Drop().Iterate(); err != nil {
		t.Errorf("cleanup: drop vertex %v: %v", id, err)
	}
}

func dropEdge(t *testing.T, db *driver.GremlinDriver, id any) {
	t.Helper()
	if err := <-db.G().E(id).Drop().Iterate(); err != nil {
		t.Errorf("cleanup: drop edge %v: %v", id, err)
	}
}

// id renders a graph ID for comparison.
func id(v any) string { return fmt.Sprint(v) }

// vertexIDs collects the IDs of raw traversal results that are vertices.
func vertexIDs(t *testing.T, results []*gremlingo.Result) []string {
	t.Helper()
	ids := make([]string, 0, len(results))
	for _, r := range results {
		v, err := r.GetVertex()
		if err != nil {
			t.Fatalf("raw result is not a vertex: %v", err)
		}
		ids = append(ids, id(v.Id))
	}
	return ids
}

// personIDs renders person IDs in result order.
func personIDs(people []Person) []string {
	ids := make([]string, 0, len(people))
	for _, p := range people {
		ids = append(ids, id(p.ID))
	}
	return ids
}

// sorted renders a sorted copy — for set comparisons whose order the server
// leaves unspecified.
func sorted(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return out
}

// assertSameIDs asserts the raw and GSM sides returned the same vertex IDs.
func assertSameIDs(t *testing.T, pattern string, rawIDs, gsmIDs []string) {
	t.Helper()
	if !slices.Equal(sorted(rawIDs), sorted(gsmIDs)) {
		t.Errorf("%s: raw IDs %v != GSM IDs %v", pattern, sorted(rawIDs), sorted(gsmIDs))
	}
}

// assertSameOrder asserts the raw and GSM sides returned the same vertex IDs
// in the same order.
func assertSameOrder(t *testing.T, pattern string, rawIDs, gsmIDs []string) {
	t.Helper()
	if !slices.Equal(rawIDs, gsmIDs) {
		t.Errorf("%s: raw order %v != GSM order %v", pattern, rawIDs, gsmIDs)
	}
}

// assertContains asserts this test's seeded people are in the result.
func assertContains(t *testing.T, pattern string, ids []string, people ...Person) {
	t.Helper()
	for _, p := range people {
		if !slices.Contains(ids, id(p.ID)) {
			t.Errorf("%s: result %v is missing this test's %s (%v)",
				pattern, ids, p.Name, p.ID)
		}
	}
}

// assertExcludes asserts the given people are not in the result.
func assertExcludes(t *testing.T, pattern string, ids []string, people ...Person) {
	t.Helper()
	for _, p := range people {
		if slices.Contains(ids, id(p.ID)) {
			t.Errorf("%s: result %v wrongly contains %s (%v)", pattern, ids, p.Name, p.ID)
		}
	}
}

// rawCount runs a raw traversal ending in count() and returns the number.
func rawCount(t *testing.T, tr *gremlingo.GraphTraversal) int {
	t.Helper()
	result, err := tr.Count().Next()
	if err != nil {
		t.Fatalf("raw count: %v", err)
	}
	n, err := result.GetInt()
	if err != nil {
		t.Fatalf("raw count: %v", err)
	}
	return n
}

// TestPatternsMatchRaw is the page's core claim, run against the live
// server: for every pattern that has a one-to-one equivalent, the raw
// Gremlin traversal from the page's fence and the GSM chain from the page's
// region run against the same seeded data and return the same results —
// the same result IDs for the vertex patterns, and the same count for
// pattern 6, which counts the label scan.
func TestPatternsMatchRaw(t *testing.T) {
	db := testdb.OpenTestDB(t)
	data := seed(t, db)

	t.Run("pattern-1-label-scan", func(t *testing.T) {
		rawResults, err := db.G().V().HasLabel("person").ToList()
		if err != nil {
			t.Fatalf("raw pattern 1: %v", err)
		}
		gsmPeople, err := AllPeople(db)
		if err != nil {
			t.Fatalf("GSM pattern 1: %v", err)
		}
		rawIDs := vertexIDs(t, rawResults)
		assertSameIDs(t, "pattern 1", rawIDs, personIDs(gsmPeople))
		assertContains(t, "pattern 1", rawIDs, data.alice, data.bob, data.carol)
	})

	t.Run("pattern-2-equality", func(t *testing.T) {
		rawResults, err := db.G().V().HasLabel("person").
			Has("email", "alice@example.com").ToList()
		if err != nil {
			t.Fatalf("raw pattern 2: %v", err)
		}
		got, err := PersonByEmail(db, "alice@example.com")
		if err != nil {
			t.Fatalf("GSM pattern 2: %v", err)
		}
		rawIDs := vertexIDs(t, rawResults)
		assertSameIDs(t, "pattern 2", rawIDs, personIDs([]Person{got}))
		if got.ID != data.alice.ID || got.Name != "alice" {
			t.Errorf("pattern 2: PersonByEmail = %+v, want this test's alice (%v)",
				got, data.alice.ID)
		}
	})

	t.Run("pattern-3-comparators", func(t *testing.T) {
		// gt(25): alice (28) and bob (35), not carol (19).
		rawResults, err := db.G().V().HasLabel("person").
			Has("age", gremlingo.P.Gt(25)).ToList()
		if err != nil {
			t.Fatalf("raw pattern 3 gt: %v", err)
		}
		gt, err := OlderThanAge(db, 25)
		if err != nil {
			t.Fatalf("GSM pattern 3 gt: %v", err)
		}
		rawGT := vertexIDs(t, rawResults)
		assertSameIDs(t, "pattern 3 gt", rawGT, personIDs(gt))
		assertContains(t, "pattern 3 gt", rawGT, data.alice, data.bob)
		assertExcludes(t, "pattern 3 gt", rawGT, data.carol)

		// within("alice", "carol").
		rawResults, err = db.G().V().HasLabel("person").
			Has("name", gremlingo.P.Within("alice", "carol")).ToList()
		if err != nil {
			t.Fatalf("raw pattern 3 within: %v", err)
		}
		in, err := NamedEither(db, []string{"alice", "carol"})
		if err != nil {
			t.Fatalf("GSM pattern 3 within: %v", err)
		}
		rawIn := vertexIDs(t, rawResults)
		assertSameIDs(t, "pattern 3 within", rawIn, personIDs(in))
		assertContains(t, "pattern 3 within", rawIn, data.alice, data.carol)
		assertExcludes(t, "pattern 3 within", rawIn, data.bob)

		// containing("li"): alice only.
		rawResults, err = db.G().V().HasLabel("person").
			Has("name", gremlingo.TextP.Containing("li")).ToList()
		if err != nil {
			t.Fatalf("raw pattern 3 containing: %v", err)
		}
		contains, err := NamedWith(db, "li")
		if err != nil {
			t.Fatalf("GSM pattern 3 containing: %v", err)
		}
		rawContains := vertexIDs(t, rawResults)
		assertSameIDs(t, "pattern 3 containing", rawContains, personIDs(contains))
		assertContains(t, "pattern 3 containing", rawContains, data.alice)
		assertExcludes(t, "pattern 3 containing", rawContains, data.bob, data.carol)
	})

	t.Run("pattern-4-range", func(t *testing.T) {
		rawResults, err := db.G().V().HasLabel("person").
			Order().By("name").
			Range(0, 2).ToList()
		if err != nil {
			t.Fatalf("raw pattern 4: %v", err)
		}
		got, err := FirstTwo(db)
		if err != nil {
			t.Fatalf("GSM pattern 4: %v", err)
		}
		rawIDs := vertexIDs(t, rawResults)
		// range() keeps the order the stream arrives in, so compare ordered.
		assertSameOrder(t, "pattern 4", rawIDs, personIDs(got))
		if len(got) != 2 || got[0].Name != "alice" || got[1].Name != "bob" {
			t.Errorf("pattern 4: FirstTwo = %v, want [alice bob]", personNames(got))
		}
	})

	t.Run("pattern-5-order", func(t *testing.T) {
		rawResults, err := db.G().V().HasLabel("person").
			Order().By("name").ToList()
		if err != nil {
			t.Fatalf("raw pattern 5: %v", err)
		}
		got, err := PeopleByName(db)
		if err != nil {
			t.Fatalf("GSM pattern 5: %v", err)
		}
		rawIDs := vertexIDs(t, rawResults)
		assertSameOrder(t, "pattern 5", rawIDs, personIDs(got))
		names := personNames(got)
		if !slices.Equal(names, []string{"alice", "bob", "carol"}) {
			t.Errorf("pattern 5: names = %v, want [alice bob carol]", names)
		}
	})

	t.Run("pattern-6-count", func(t *testing.T) {
		rawN := rawCount(t, db.G().V().HasLabel("person"))
		n, err := PersonCount(db)
		if err != nil {
			t.Fatalf("GSM pattern 6: %v", err)
		}
		if rawN != n {
			t.Errorf("pattern 6: raw count %d != GSM count %d", rawN, n)
		}
		// This test's three people are among them.
		if n < 3 {
			t.Errorf("pattern 6: count %d < 3 seeded people", n)
		}
	})

	t.Run("pattern-10-delete", func(t *testing.T) {
		const name = "dave"

		// Raw side: the exact drop() from the page's fence.
		dave := Person{Name: name, Email: "dave@example.com", Age: 40}
		if err := driver.Create(db, &dave); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		t.Cleanup(func() { dropVertex(t, db, dave.ID) })

		if err := <-db.G().V().HasLabel("person").Has("name", name).Drop().Iterate(); err != nil {
			t.Fatalf("raw pattern 10 drop: %v", err)
		}
		if n := rawCount(t, db.G().V().HasLabel("person").Has("name", name)); n != 0 {
			t.Errorf("pattern 10: raw drop left %d person(s) named %s, want 0", n, name)
		}

		// GSM side: Where(...).Delete() drops exactly what the query matches.
		dave2 := Person{Name: name, Email: "dave@example.com", Age: 40}
		if err := driver.Create(db, &dave2); err != nil {
			t.Fatalf("recreate %s: %v", name, err)
		}
		t.Cleanup(func() { dropVertex(t, db, dave2.ID) })

		if err := DropPersonByName(db, name); err != nil {
			t.Fatalf("GSM pattern 10 delete: %v", err)
		}
		if n := rawCount(t, db.G().V().HasLabel("person").Has("name", name)); n != 0 {
			t.Errorf("pattern 10: GSM delete left %d person(s) named %s, want 0", n, name)
		}
	})
}

// personNames renders the names in result order.
func personNames(people []Person) []string {
	names := make([]string, 0, len(people))
	for _, p := range people {
		names = append(names, p.Name)
	}
	return names
}

// toFloat renders a gremlingo numeric result as a float64.
func toFloat(t *testing.T, v any) float64 {
	t.Helper()
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	default:
		t.Fatalf("raw result is not numeric: %T", v)
		return 0
	}
}

// TestPattern7CreateEdgeRoundTrip pins the edge-creation pattern: the raw
// addV/addE chain from the page's fence runs and creates an edge, and the
// GSM side (driver.CreateEdge) creates one too — raw reads scoped to this
// test's vertices confirm each edge exists under the subscribes_to label
// with its weight.
func TestPattern7CreateEdgeRoundTrip(t *testing.T) {
	db := testdb.OpenTestDB(t)
	data := seed(t, db)

	// The raw chain: two addV steps and an addE between them, exactly the
	// page's fence.
	if err := <-db.G().AddV("person").Property("name", "erin").As("erin").
		AddV("topic").Property("title", "gremlin").As("t").
		AddE("subscribes_to").From("erin").To("t").
		Property("weight", 1.5).Iterate(); err != nil {
		t.Fatalf("raw pattern 7 chain: %v", err)
	}
	// Register the cleanups before asserting: the chain may have created
	// the vertices even if it failed. Dropping a missing vertex is a no-op.
	t.Cleanup(func() {
		if err := <-db.G().V().HasLabel("person").Has("name", "erin").Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop erin: %v", err)
		}
	})
	t.Cleanup(func() {
		if err := <-db.G().V().HasLabel("topic").Has("title", "gremlin").Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop gremlin topic: %v", err)
		}
	})

	// The chain's vertices exist and carry the edge.
	if n := rawCount(t, db.G().V().HasLabel("person").Has("name", "erin")); n != 1 {
		t.Errorf("pattern 7: chain created %d people named erin, want 1", n)
	}
	topicResults, err := db.G().V().HasLabel("topic").
		Has("title", "gremlin").ToList()
	if err != nil {
		t.Fatalf("pattern 7: read chain topic: %v", err)
	}
	if len(topicResults) != 1 {
		t.Fatalf("pattern 7: chain topic results = %d, want 1", len(topicResults))
	}
	chainTopic, err := topicResults[0].GetVertex()
	if err != nil {
		t.Fatalf("pattern 7: chain topic result is not a vertex: %v", err)
	}
	if n := rawCount(t, db.G().V(chainTopic.Id).InE("subscribes_to")); n != 1 {
		t.Errorf("pattern 7: chain topic has %d incoming edges, want 1", n)
	}
	weightResult, err := db.G().V(chainTopic.Id).
		InE("subscribes_to").Values("weight").Next()
	if err != nil {
		t.Fatalf("pattern 7: read chain edge weight: %v", err)
	}
	if w := toFloat(t, weightResult.Data); w != 1.5 {
		t.Errorf("pattern 7: chain edge weight = %v, want 1.5", w)
	}

	// The GSM side: CreateEdge attaches the edge between existing vertices.
	sub, err := Subscribe(db, &data.bob, &data.graphs, 3.0)
	if err != nil {
		t.Fatalf("GSM pattern 7: Subscribe: %v", err)
	}
	t.Cleanup(func() { dropEdge(t, db, sub.ID) })

	if n := rawCount(t, db.G().E(sub.ID).HasLabel("subscribes_to")); n != 1 {
		t.Errorf("pattern 7: GSM edge %v has label count %d, want 1", sub.ID, n)
	}
	if n := rawCount(t, db.G().V(data.bob.ID).OutE("subscribes_to").HasId(sub.ID)); n != 1 {
		t.Errorf("pattern 7: GSM edge %v not reachable from bob, want 1", sub.ID)
	}
	weightResult, err = db.G().E(sub.ID).Values("weight").Next()
	if err != nil {
		t.Fatalf("pattern 7: read GSM edge weight: %v", err)
	}
	if w := toFloat(t, weightResult.Data); w != 3.0 {
		t.Errorf("pattern 7: GSM edge weight = %v, want 3.0", w)
	}
}

// TestPattern8PreloadMatchesRaw pins the pattern-8 fallback: the raw
// out("subscribes_to").values("title") walk and the GSM Preload answer run
// against the same data and return the same titles.
func TestPattern8PreloadMatchesRaw(t *testing.T) {
	db := testdb.OpenTestDB(t)
	data := seed(t, db)

	rawResults, err := db.G().V().HasLabel("person").
		Has("name", "alice").
		Out("subscribes_to").
		Values("title").ToList()
	if err != nil {
		t.Fatalf("raw pattern 8: %v", err)
	}
	rawTitles := make([]string, 0, len(rawResults))
	for _, r := range rawResults {
		rawTitles = append(rawTitles, r.GetString())
	}

	rows, err := AliceTopics(db)
	if err != nil {
		t.Fatalf("GSM pattern 8: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("GSM pattern 8: AliceTopics returned %d rows, want 1", len(rows))
	}
	if rows[0].ID != data.alice.ID {
		t.Fatalf("GSM pattern 8: got person %v, want this test's alice (%v)",
			rows[0].ID, data.alice.ID)
	}
	preloaded := make([]string, 0, len(rows[0].Topics))
	for _, topic := range rows[0].Topics {
		preloaded = append(preloaded, topic.Title)
	}

	slices.Sort(rawTitles)
	slices.Sort(preloaded)
	if !slices.Equal(rawTitles, preloaded) {
		t.Errorf("pattern 8: raw titles %v != preloaded titles %v", rawTitles, preloaded)
	}
	// The seeded edge gives alice exactly the "graphs" topic.
	if !slices.Equal(preloaded, []string{"graphs"}) {
		t.Errorf("pattern 8: preloaded titles = %v, want [graphs]", preloaded)
	}
}

// TestPattern9SubTraversalMatchesRaw pins the sub-traversal pattern: the raw
// project(...).by(out().count()) walk and the GSM AddSubTraversal chain
// return the same per-person counts.
func TestPattern9SubTraversalMatchesRaw(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seed(t, db)

	rawResults, err := db.G().V().HasLabel("person").
		Project("name", "subscribed").
		By("name").
		By(gremlingo.T__.Out("subscribes_to").Count()).ToList()
	if err != nil {
		t.Fatalf("raw pattern 9: %v", err)
	}
	rawCounts := map[string]int{}
	for _, r := range rawResults {
		data, ok := r.Data.(map[any]any)
		if !ok {
			t.Fatalf("raw pattern 9: unexpected result type %T", r.Data)
		}
		name, ok := data["name"].(string)
		if !ok {
			t.Fatalf("raw pattern 9: unexpected name value %v", data["name"])
		}
		n, err := toInt(data["subscribed"])
		if err != nil {
			t.Fatalf("raw pattern 9: %v", err)
		}
		rawCounts[name] = n
	}

	rows, err := SubCountPerPerson(db)
	if err != nil {
		t.Fatalf("GSM pattern 9: %v", err)
	}
	gsmCounts := map[string]int{}
	for _, row := range rows {
		gsmCounts[row.Name] = row.SubscribedCount
	}
	if len(rawCounts) != len(gsmCounts) {
		t.Errorf("pattern 9: raw has %d rows, GSM has %d", len(rawCounts), len(gsmCounts))
	}
	for name, rawN := range rawCounts {
		if gsmCounts[name] != rawN {
			t.Errorf("pattern 9: %s: raw count %d != GSM count %d", name, rawN, gsmCounts[name])
		}
	}
	// This test's people: alice and carol subscribe once, bob not at all.
	for name, want := range map[string]int{
		"alice": 1, "bob": 0, "carol": 1,
	} {
		if got, ok := gsmCounts[name]; !ok || got != want {
			t.Errorf("pattern 9: %s count = %d (present: %v), want %d", name, got, ok, want)
		}
	}
}

// toInt renders a gremlingo numeric result as an int.
func toInt(v any) (int, error) {
	switch n := v.(type) {
	case int:
		return n, nil
	case int64:
		return int(n), nil
	case float64:
		return int(n), nil
	default:
		return 0, fmt.Errorf("not numeric: %T", v)
	}
}
