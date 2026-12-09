package transactions

import (
	"errors"
	"strings"
	"testing"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
)

// The tests use the canonical labels (person / topic / subscribes_to) and
// stay isolated: reads are scoped to IDs or labels the test itself created,
// with each read's scope noted inline; the live suite runs with -p 1, so no
// other package's data is in flight.

// dropVertex registers cleanup that drops the vertex by ID. A nil ID is a
// no-op: it covers the failure paths where the driver never assigned one.
func dropVertex(t *testing.T, db *driver.GremlinDriver, id any) {
	t.Helper()
	t.Cleanup(func() {
		if id == nil {
			return
		}
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop vertex %v: %v", id, err)
		}
	})
}

// dropEdge registers cleanup that drops the edge by ID.
func dropEdge(t *testing.T, db *driver.GremlinDriver, id any) {
	t.Helper()
	t.Cleanup(func() {
		if id == nil {
			return
		}
		if err := <-db.G().E(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop edge %v: %v", id, err)
		}
	})
}

// countPersonsAt is the raw label+ID-scoped read the rollback tests use to
// assert absence: how many person vertices sit at the given ID.
func countPersonsAt(t *testing.T, db *driver.GremlinDriver, id any) int {
	t.Helper()
	res, err := db.G().V(id).HasLabel("person").Count().Next()
	if err != nil {
		t.Fatalf("count at %v: %v", id, err)
	}
	n, err := res.GetInt()
	if err != nil {
		t.Fatalf("count at %v: %v", id, err)
	}
	return int(n)
}

// pins the transaction-commit page section: a nil-returning callback commits
// every write in it — the person, the topic, and the "subscribes_to" edge
// are all visible once Transaction returns.
func TestTransactionCommit(t *testing.T) {
	db := testdb.OpenTestDB(t)

	// Cleanup is registered immediately after Subscribe returns, even on the
	// error path: dropping a vertex that was rolled back is a no-op, and a
	// half-committed run must not leak.
	person, topic, sub, err := Subscribe(db, "alice", "graphs", 1.5)
	dropVertex(t, db, person.ID)
	dropVertex(t, db, topic.ID)
	dropEdge(t, db, sub.ID)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	got, err := driver.Model[Person](db).ID(person.ID)
	if err != nil {
		t.Fatalf("read person back: %v", err)
	}
	if got.Name != "alice" {
		t.Errorf("person name = %q, want alice", got.Name)
	}
	if _, err := driver.Model[Topic](db).ID(topic.ID); err != nil {
		t.Fatalf("read topic back: %v", err)
	}
	edges, err := driver.Edge[SubscribesTo](db).From(&person).Find()
	if err != nil {
		t.Fatalf("read edge back: %v", err)
	}
	if len(edges) != 1 {
		t.Fatalf("subscribes_to edges = %d, want 1", len(edges))
	}
	if edges[0].Weight != 1.5 {
		t.Errorf("edge weight = %v, want 1.5", edges[0].Weight)
	}
}

// pins the transaction-rollback page section: a callback that returns an
// error rolls the whole transaction back — the vertex the callback created
// is absent at the ID the transaction assigned it.
func TestTransactionRollback(t *testing.T) {
	db := testdb.OpenTestDB(t)

	person, err := CreateThenFail(db, "bob")
	// Nothing was committed, but register the drop anyway so a broken
	// rollback cannot leak the vertex.
	dropVertex(t, db, person.ID)
	if err == nil || !strings.Contains(err.Error(), "unit of work failed after the create") {
		t.Fatalf("CreateThenFail error = %v, want the callback's error", err)
	}
	if person.ID == nil {
		t.Fatalf("person ID = nil, want the ID the transaction assigned")
	}
	if n := countPersonsAt(t, db, person.ID); n != 0 {
		t.Errorf("person vertices at %v after rollback = %d, want 0", person.ID, n)
	}
}

// pins the panic side of the rollback claim: a panicking callback is rolled
// back like an error return, and the panic itself propagates to the caller.
func TestTransactionPanicRollback(t *testing.T) {
	db := testdb.OpenTestDB(t)

	var person Person
	func() {
		defer func() {
			if recover() == nil {
				t.Errorf("Transaction swallowed the panic, want it to propagate")
			}
		}()
		_ = db.Transaction(func(tx *driver.GremlinDriver) error {
			person = Person{Name: "carol"}
			if err := driver.Create(tx, &person); err != nil {
				return err
			}
			panic("callback panic")
		})
	}()
	dropVertex(t, db, person.ID)
	if person.ID == nil {
		t.Fatalf("person ID = nil, want the ID the transaction assigned")
	}
	if n := countPersonsAt(t, db, person.ID); n != 0 {
		t.Errorf("person vertices at %v after panic rollback = %d, want 0", person.ID, n)
	}
}

// pins the manual-begin-commit page section: the rename done through the
// transaction-bound driver is durable after Commit.
func TestManualBeginCommit(t *testing.T) {
	db := testdb.OpenTestDB(t)

	alice := Person{Name: "alice"}
	if err := driver.Create(db, &alice); err != nil {
		t.Fatalf("seed: create person: %v", err)
	}
	dropVertex(t, db, alice.ID)

	if err := RenamePerson(db, alice.ID, "bob"); err != nil {
		t.Fatalf("RenamePerson: %v", err)
	}

	// Label+ID-scoped raw read: the stored name is the renamed one.
	res, err := db.G().V(alice.ID).HasLabel("person").ValueMap().Next()
	if err != nil {
		t.Fatalf("raw read %v: %v", alice.ID, err)
	}
	props, ok := res.Data.(map[any]any)
	if !ok {
		t.Fatalf("raw read %v: unexpected valueMap type %T", alice.ID, res.Data)
	}
	// Raw valueMap values arrive as cardinality lists.
	if name, ok := props["name"].([]any); !ok || len(name) != 1 || name[0] != "bob" {
		t.Errorf("stored name = %v, want [bob]", props["name"])
	}
}

// pins the sentinel claims: ErrNotInTransaction on Commit/Rollback without a
// Begin, InTransaction true only on the transaction-bound driver, and
// ErrNestedTransaction on Begin from a bound driver.
func TestTransactionSentinels(t *testing.T) {
	db := testdb.OpenTestDB(t)

	if db.InTransaction() {
		t.Errorf("fresh driver InTransaction() = true, want false")
	}
	if err := db.Commit(); !errors.Is(err, driver.ErrNotInTransaction) {
		t.Errorf("Commit without Begin = %v, want ErrNotInTransaction", err)
	}
	if err := db.Rollback(); !errors.Is(err, driver.ErrNotInTransaction) {
		t.Errorf("Rollback without Begin = %v, want ErrNotInTransaction", err)
	}

	err := db.Transaction(func(tx *driver.GremlinDriver) error {
		if !tx.InTransaction() {
			t.Errorf("transaction-bound driver InTransaction() = false, want true")
		}
		if db.InTransaction() {
			t.Errorf("original driver InTransaction() = true inside Transaction, want false")
		}
		if _, err := tx.Begin(); !errors.Is(err, driver.ErrNestedTransaction) {
			t.Errorf("nested Begin = %v, want ErrNestedTransaction", err)
		}
		// Transaction begins too, so nesting it hits the same sentinel.
		if nerr := tx.Transaction(func(*driver.GremlinDriver) error { return nil }); !errors.Is(nerr, driver.ErrNestedTransaction) {
			t.Errorf("nested Transaction = %v, want ErrNestedTransaction", nerr)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Transaction: %v", err)
	}
}

// pins the hook-before-create page section: BeforeCreate can set fields that
// are stored with the vertex (visible after a Find) and aborts the create on
// an error; Save with an empty ID runs the same hooks as Create.
func TestBeforeCreateHook(t *testing.T) {
	db := testdb.OpenTestDB(t)

	alice := Person{Name: "  Alice  "}
	if err := driver.Create(db, &alice); err != nil {
		t.Fatalf("create person: %v", err)
	}
	dropVertex(t, db, alice.ID)
	if alice.Slug != "alice" {
		t.Errorf("in-memory slug = %q, want alice", alice.Slug)
	}

	got, err := driver.Model[Person](db).ID(alice.ID)
	if err != nil {
		t.Fatalf("read person back: %v", err)
	}
	if got.Slug != "alice" {
		t.Errorf("stored slug = %q, want alice", got.Slug)
	}

	// The hook error aborts the create before anything is sent: no ID is
	// assigned and no vertex is written.
	empty := Person{}
	err = driver.Create(db, &empty)
	if err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Fatalf("create with empty name = %v, want the hook's error", err)
	}
	if empty.ID != nil {
		t.Errorf("aborted create assigned ID %v, want nil", empty.ID)
	}
	// No ID exists to scope to, so the absence check is label-scoped: no
	// person with an empty name is in the graph.
	res, err := db.G().V().HasLabel("person").Has("name", "").Count().Next()
	if err != nil {
		t.Fatalf("count empty-name persons: %v", err)
	}
	if n, err := res.GetInt(); err != nil || n != 0 {
		t.Errorf("empty-name persons = %v (err %v), want 0", n, err)
	}

	// Save routes an ID-less value through Create, so the hook runs there
	// too: the derived slug is set and stored.
	carol := Person{Name: "carol"}
	if err := driver.Save(db, &carol); err != nil {
		t.Fatalf("Save with empty ID: %v", err)
	}
	dropVertex(t, db, carol.ID)
	if carol.Slug != "carol" {
		t.Errorf("Save slug = %q, want carol", carol.Slug)
	}
	saved, err := driver.Model[Person](db).ID(carol.ID)
	if err != nil {
		t.Fatalf("read saved person back: %v", err)
	}
	if saved.Slug != "carol" {
		t.Errorf("stored slug after Save = %q, want carol", saved.Slug)
	}
}

// pins the hook-after-find page section: AfterFind runs on every loaded row
// — Find per result, Take and ID for their single row — and the field it
// fills is derived state, not a stored property.
func TestAfterFindHook(t *testing.T) {
	db := testdb.OpenTestDB(t)

	alice := Person{Name: "alice"}
	if err := driver.Create(db, &alice); err != nil {
		t.Fatalf("create alice: %v", err)
	}
	dropVertex(t, db, alice.ID)
	bob := Person{Name: "bob"}
	if err := driver.Create(db, &bob); err != nil {
		t.Fatalf("create bob: %v", err)
	}
	dropVertex(t, db, bob.ID)

	// The untagged field is never written: a label+ID-scoped raw read of the
	// stored properties carries no DisplayName key.
	res, err := db.G().V(alice.ID).HasLabel("person").ValueMap().Next()
	if err != nil {
		t.Fatalf("raw read %v: %v", alice.ID, err)
	}
	props, ok := res.Data.(map[any]any)
	if !ok {
		t.Fatalf("raw read %v: unexpected valueMap type %T", alice.ID, res.Data)
	}
	if v, present := props["DisplayName"]; present {
		t.Errorf("stored properties include DisplayName = %v; untagged fields must never persist", v)
	}

	people, err := driver.Model[Person](db).
		Where("name", comparator.IN, []string{"alice", "bob"}).
		Find()
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(people) != 2 {
		t.Fatalf("Find rows = %d, want 2", len(people))
	}
	for _, p := range people {
		want := p.Name + " (" + p.Slug + ")"
		if p.DisplayName != want {
			t.Errorf("Find row %q DisplayName = %q, want %q", p.Name, p.DisplayName, want)
		}
	}

	one, err := driver.Model[Person](db).
		Where("name", comparator.EQ, "alice").
		Take()
	if err != nil {
		t.Fatalf("Take: %v", err)
	}
	if one.DisplayName != "alice (alice)" {
		t.Errorf("Take DisplayName = %q, want %q", one.DisplayName, "alice (alice)")
	}

	byID, err := driver.Model[Person](db).ID(alice.ID)
	if err != nil {
		t.Fatalf("ID: %v", err)
	}
	if byID.DisplayName != "alice (alice)" {
		t.Errorf("ID DisplayName = %q, want %q", byID.DisplayName, "alice (alice)")
	}
}
