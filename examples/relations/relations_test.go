package relations

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
)

// The tests use the canonical labels (person / topic / post / subscribes_to /
// contains) and stay isolated by scoping every read to the vertex and edge
// IDs the test itself created; the live suite runs with -p 1, so no other
// package's data is in flight.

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

// seedPost creates a post and registers its cleanup right away.
func seedPost(t *testing.T, db *driver.GremlinDriver, title string) Post {
	t.Helper()
	p := Post{Title: title}
	if err := driver.Create(db, &p); err != nil {
		t.Fatalf("seed: create post %s: %v", title, err)
	}
	id := p.ID
	t.Cleanup(func() {
		if err := <-db.G().V(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop post %v: %v", id, err)
		}
	})
	return p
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

// seedContains creates a "contains" edge with raw Gremlin (the Post
// containment has no edge model in this package) and registers its cleanup
// by edge ID right away. It returns the generated edge ID.
func seedContains(t *testing.T, db *driver.GremlinDriver, from, to any) any {
	t.Helper()
	res, err := db.G().V(from).AddE("contains").To(db.G().V(to)).Id().Next()
	if err != nil {
		t.Fatalf("seed: create contains edge %v -> %v: %v", from, to, err)
	}
	id := res.GetInterface()
	t.Cleanup(func() {
		if err := <-db.G().E(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop edge %v: %v", id, err)
		}
	})
	return id
}

// peopleByName indexes a person list by the Name field.
func peopleByName(people []Person) map[string]Person {
	byName := make(map[string]Person, len(people))
	for _, p := range people {
		byName[p.Name] = p
	}
	return byName
}

// pins the edge-tag page section: gremlinEdge fields are not vertex
// properties — a created person never carries Topics (or the relation's edge
// label) as a stored property, even when the field is set in memory.
func TestEdgeTagNotPersisted(t *testing.T) {
	db := testdb.OpenTestDB(t)

	alice := Person{Name: "alice", Topics: []Topic{{Title: "graphs"}}}
	if err := driver.Create(db, &alice); err != nil {
		t.Fatalf("create person: %v", err)
	}
	t.Cleanup(func() {
		if err := <-db.G().V(alice.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop person %v: %v", alice.ID, err)
		}
	})

	// Label+ID-scoped raw read: the stored properties are exactly the tagged
	// ones — no relation field, no edge label among them.
	res, err := db.G().V(alice.ID).HasLabel("person").ValueMap().Next()
	if err != nil {
		t.Fatalf("raw read %v: %v", alice.ID, err)
	}
	props, ok := res.Data.(map[any]any)
	if !ok {
		t.Fatalf("raw read %v: unexpected valueMap type %T", alice.ID, res.Data)
	}
	// Raw valueMap values arrive as cardinality lists.
	if name, ok := props["name"].([]any); !ok || len(name) != 1 || name[0] != "alice" {
		t.Errorf("stored name = %v, want [alice]", props["name"])
	}
	for _, key := range []string{"Topics", "Subscribers", "Posts", "topics", "subscribes_to"} {
		if v, present := props[key]; present {
			t.Errorf("stored properties include %q = %v; gremlinEdge fields must never persist", key, v)
		}
	}
}

// pins the preload-slice page section: Preload("Topics") fills the slice for
// every person, a person with no subscribed edges loads with an empty slice
// and no error, and a plain Find without Preload leaves the field empty.
func TestPreloadSlice(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	seedPerson(t, db, "bob") // no subscribed edges: the empty-relation case
	carol := seedPerson(t, db, "carol")
	graphs := seedTopic(t, db, "graphs")
	seedSubscribesTo(t, db, &alice, &graphs, 1.5)
	seedSubscribesTo(t, db, &carol, &graphs, 3.0)

	people, err := PeopleWithTopics(db)
	if err != nil {
		t.Fatalf("PeopleWithTopics: %v", err)
	}
	byName := peopleByName(people)
	for _, name := range []string{"alice", "bob", "carol"} {
		if _, ok := byName[name]; !ok {
			t.Fatalf("PeopleWithTopics: %s missing from results", name)
		}
	}
	if topics := byName["alice"].Topics; len(topics) != 1 || topics[0].Title != "graphs" {
		t.Errorf("alice Topics = %+v, want exactly one topic titled graphs", byName["alice"].Topics)
	} else if fmt.Sprint(topics[0].ID) != fmt.Sprint(graphs.ID) {
		t.Errorf("alice topic ID = %v, want %v", topics[0].ID, graphs.ID)
	}
	if topics := byName["carol"].Topics; len(topics) != 1 || topics[0].Title != "graphs" {
		t.Errorf("carol Topics = %+v, want exactly one topic titled graphs", byName["carol"].Topics)
	}
	if topics := byName["bob"].Topics; len(topics) != 0 {
		t.Errorf("bob Topics = %+v, want an empty slice (no edges, no error)", byName["bob"].Topics)
	}

	// Take runs the preload too: one person, topics attached.
	one, err := driver.Model[Person](db).
		Where("name", comparator.EQ, "alice").
		Preload("Topics").
		Take()
	if err != nil {
		t.Fatalf("Take with Preload: %v", err)
	}
	if len(one.Topics) != 1 || one.Topics[0].Title != "graphs" {
		t.Errorf("Take(alice) Topics = %+v, want exactly one topic titled graphs", one.Topics)
	}

	// Without Preload the relation field stays empty: it is not a property
	// the query could fetch.
	plain, err := driver.Model[Person](db).Find()
	if err != nil {
		t.Fatalf("plain Find: %v", err)
	}
	if topics := peopleByName(plain)["alice"].Topics; len(topics) != 0 {
		t.Errorf("alice Topics without Preload = %+v, want empty", topics)
	}
}

// pins the note "invalid preloads error at execution, not compile time":
// an unknown field name and a field without the gremlinEdge tag both fail
// Find, Take, and ID with driver errors before any request is sent.
func TestPreloadInvalidField(t *testing.T) {
	db := testdb.OpenTestDB(t)

	_, err := driver.Model[Person](db).Preload("Nope").Find()
	if err == nil || !strings.Contains(err.Error(), "field Nope not found") {
		t.Errorf("Preload(\"Nope\").Find error = %v, want a field-not-found error", err)
	}
	_, err = driver.Model[Person](db).Preload("Nope").Take()
	if err == nil || !strings.Contains(err.Error(), "field Nope not found") {
		t.Errorf("Preload(\"Nope\").Take error = %v, want a field-not-found error", err)
	}
	_, err = driver.Model[Person](db).Preload("Nope").ID("any-id")
	if err == nil || !strings.Contains(err.Error(), "field Nope not found") {
		t.Errorf("Preload(\"Nope\").ID error = %v, want a field-not-found error", err)
	}

	// Name is a plain property field, not a marked relation.
	_, err = driver.Model[Person](db).Preload("Name").Find()
	if err == nil || !strings.Contains(err.Error(), "missing the gremlinEdge tag") {
		t.Errorf("Preload(\"Name\").Find error = %v, want a missing-tag error", err)
	}
	_, err = driver.Model[Person](db).Preload("Name").Take()
	if err == nil || !strings.Contains(err.Error(), "missing the gremlinEdge tag") {
		t.Errorf("Preload(\"Name\").Take error = %v, want a missing-tag error", err)
	}
	_, err = driver.Model[Person](db).Preload("Name").ID("any-id")
	if err == nil || !strings.Contains(err.Error(), "missing the gremlinEdge tag") {
		t.Errorf("Preload(\"Name\").ID error = %v, want a missing-tag error", err)
	}
}

// pins the preload-nested page section: Preload("Topics.Posts") loads the
// nested slice on every loaded topic; two people sharing a topic each carry
// their own copy of the posts; and separate Preload calls for overlapping
// paths ("Topics" then "Topics.Posts") load the same nested data as the
// single dotted call.
func TestPreloadNested(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	seedPerson(t, db, "bob") // no subscribed edges: the empty-relation case
	carol := seedPerson(t, db, "carol")
	graphs := seedTopic(t, db, "graphs")
	intro := seedPost(t, db, "intro")
	seedSubscribesTo(t, db, &alice, &graphs, 1.5)
	seedSubscribesTo(t, db, &carol, &graphs, 3.0)
	seedContains(t, db, graphs.ID, intro.ID)

	people, err := PeopleWithTopicsAndPosts(db)
	if err != nil {
		t.Fatalf("PeopleWithTopicsAndPosts: %v", err)
	}
	byName := peopleByName(people)
	for _, name := range []string{"alice", "carol"} {
		topics := byName[name].Topics
		if len(topics) != 1 {
			t.Fatalf("%s Topics = %+v, want exactly one topic", name, topics)
		}
		if fmt.Sprint(topics[0].ID) != fmt.Sprint(graphs.ID) {
			t.Fatalf("%s topic ID = %v, want %v", name, topics[0].ID, graphs.ID)
		}
		posts := topics[0].Posts
		if len(posts) != 1 || posts[0].Title != "intro" {
			t.Errorf("%s topic Posts = %+v, want exactly one post titled intro", name, posts)
		} else if fmt.Sprint(posts[0].ID) != fmt.Sprint(intro.ID) {
			t.Errorf("%s post ID = %v, want %v", name, posts[0].ID, intro.ID)
		}
	}
	if topics := byName["bob"].Topics; len(topics) != 0 {
		t.Errorf("bob Topics = %+v, want an empty slice", topics)
	}

	// Separate Preload calls for overlapping paths merge into the same nested
	// load: Topics then Topics.Posts matches the single dotted call.
	merged, err := driver.Model[Person](db).
		Preload("Topics").
		Preload("Topics.Posts").
		ID(alice.ID)
	if err != nil {
		t.Fatalf("merged Preload: %v", err)
	}
	if len(merged.Topics) != 1 || len(merged.Topics[0].Posts) != 1 {
		t.Fatalf("merged Preload topics/posts = %d/%d, want 1/1",
			len(merged.Topics), len(merged.Topics[0].Posts))
	}
	if merged.Topics[0].Posts[0].Title != "intro" {
		t.Errorf("merged Preload post title = %q, want intro", merged.Topics[0].Posts[0].Title)
	}
}

// pins the preload-in-direction page section: Preload("Subscribers") walks
// the "subscribes_to" edges arriving at the topic and loads the people.
func TestPreloadInDirection(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	carol := seedPerson(t, db, "carol")
	graphs := seedTopic(t, db, "graphs")
	seedSubscribesTo(t, db, &alice, &graphs, 1.5)
	seedSubscribesTo(t, db, &carol, &graphs, 3.0)

	topic, err := TopicSubscribers(db, graphs.ID)
	if err != nil {
		t.Fatalf("TopicSubscribers: %v", err)
	}
	if fmt.Sprint(topic.ID) != fmt.Sprint(graphs.ID) {
		t.Fatalf("topic ID = %v, want %v", topic.ID, graphs.ID)
	}
	var names []string
	for _, p := range topic.Subscribers {
		names = append(names, p.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"alice", "carol"}) {
		t.Errorf("subscribers = %v, want [alice carol]", names)
	}
}

// pins the preload-dedup page section on both sides of the parallel-edge
// scenario: driver.CreateEdge allows two "subscribes_to" edges between the same
// pair, a plain Preload then loads the topic twice, and PreloadDedup loads
// it once.
func TestPreloadDedup(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice")
	graphs := seedTopic(t, db, "graphs")

	first := seedSubscribesTo(t, db, &alice, &graphs, 1.5)
	second := seedSubscribesTo(t, db, &alice, &graphs, 3.0)
	if first.ID == nil || second.ID == nil {
		t.Fatalf("parallel edge create: IDs = %v / %v, want both set", first.ID, second.ID)
	}
	if fmt.Sprint(first.ID) == fmt.Sprint(second.ID) {
		t.Fatalf("parallel edge create: both edges got ID %v", first.ID)
	}

	// Without dedup: the topic is reachable twice, so it loads twice.
	withDup, err := driver.Model[Person](db).Preload("Topics").ID(alice.ID)
	if err != nil {
		t.Fatalf("Preload without dedup: %v", err)
	}
	if len(withDup.Topics) != 2 {
		t.Fatalf("Topics without dedup = %d, want 2 (one per parallel edge)", len(withDup.Topics))
	}

	// With PreloadDedup: duplicates collapse to a single topic.
	deduped, err := TopicsDeduped(db, alice.ID)
	if err != nil {
		t.Fatalf("TopicsDeduped: %v", err)
	}
	if len(deduped.Topics) != 1 {
		t.Fatalf("Topics with dedup = %d, want 1", len(deduped.Topics))
	}
	if deduped.Topics[0].Title != "graphs" {
		t.Errorf("deduped topic title = %q, want graphs", deduped.Topics[0].Title)
	}
	if fmt.Sprint(deduped.Topics[0].ID) != fmt.Sprint(graphs.ID) {
		t.Errorf("deduped topic ID = %v, want %v", deduped.Topics[0].ID, graphs.ID)
	}
}
