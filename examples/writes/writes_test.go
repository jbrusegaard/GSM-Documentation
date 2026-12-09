package writes

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// seedPerson creates a person and registers its cleanup right away, so a
// later failure in the test cannot leak the vertex.
func seedPerson(t *testing.T, db *driver.GremlinDriver, name string, age int, tags []string) Person {
	t.Helper()
	p, err := CreatePerson(db, name, age, tags)
	if err != nil {
		t.Fatalf("seed: create %s: %v", name, err)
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

// readStored fetches the vertex's stored properties with a label+ID-scoped
// raw read.
func readStored(t *testing.T, db *driver.GremlinDriver, label string, id any) map[string][]any {
	t.Helper()
	res, err := db.G().V(id).HasLabel(label).ValueMap().Next()
	if err != nil {
		t.Fatalf("raw read %v: %v", id, err)
	}
	data, ok := res.Data.(map[any]any)
	if !ok {
		t.Fatalf("raw read %v: unexpected valueMap type %T", id, res.Data)
	}
	stored := map[string][]any{}
	for k, v := range data {
		name, ok := k.(string)
		if !ok {
			continue
		}
		list, ok := v.([]any)
		if !ok {
			t.Fatalf("stored property %q has unexpected value type %T", name, v)
		}
		stored[name] = list
	}
	return stored
}

// sameMillis compares two timestamps at the server's millisecond precision.
func sameMillis(a, b time.Time) bool {
	return a.Truncate(time.Millisecond).Equal(b.Truncate(time.Millisecond))
}

// reload reads a person back by ID.
func reload(t *testing.T, db *driver.GremlinDriver, id any) Person {
	t.Helper()
	p, err := driver.Model[Person](db).ID(id)
	if err != nil {
		t.Fatalf("reload %v: %v", id, err)
	}
	return p
}

// nameCount counts people with an exact name.
func nameCount(t *testing.T, db *driver.GremlinDriver, name string) int {
	t.Helper()
	n, err := driver.Model[Person](db).Where("name", comparator.EQ, name).Count()
	if err != nil {
		t.Fatalf("count %s: %v", name, err)
	}
	return n
}

func TestCreate(t *testing.T) {
	db := testdb.OpenTestDB(t)

	p, err := CreatePerson(db, "alice", 28, []string{"alpha", "beta"})
	if err != nil {
		t.Fatalf("CreatePerson: %v", err)
	}
	id := p.ID
	t.Cleanup(func() {
		if err := <-db.G().V(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop person %v: %v", id, err)
		}
	})

	if p.ID == nil {
		t.Fatal("CreatePerson: ID not set on the struct after create")
	}
	if p.CreatedAt.IsZero() || p.LastModified.IsZero() {
		t.Errorf("CreatePerson: timestamps not stamped: created=%v lastModified=%v",
			p.CreatedAt, p.LastModified)
	}

	got := reload(t, db, id)
	if got.Name != "alice" || got.Age != 28 || !slices.Equal(got.Tags, []string{"alpha", "beta"}) {
		t.Errorf("reload = %+v, want alice/28/[alpha beta]", got)
	}
	// The server stores millisecond precision, so compare truncated.
	if !sameMillis(got.CreatedAt, p.CreatedAt) || !sameMillis(got.LastModified, p.LastModified) {
		t.Errorf("stored timestamps differ: got created=%v lastModified=%v, want %v / %v",
			got.CreatedAt, got.LastModified, p.CreatedAt, p.LastModified)
	}

	// pins v0.6.5 behavior; revisit at update pass.
	// A custom ID set on the struct before Create is ignored: the driver
	// drops the id field and only an IDGenerator can supply one.
	custom := Person{Name: "custom-id-person", Age: 1, ID: "my-custom-id"}
	if err := driver.Create(db, &custom); err != nil {
		t.Fatalf("create with custom ID: %v", err)
	}
	t.Cleanup(func() {
		if err := <-db.G().V(custom.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop person %v: %v", custom.ID, err)
		}
	})
	if custom.ID == "my-custom-id" {
		t.Errorf("custom ID was stored; the driver ignores IDs set on the struct")
	}
	if got := reload(t, db, custom.ID); got.Name != "custom-id-person" {
		t.Errorf("reload after custom-ID create = %+v", got)
	}
}

func TestSaveCreateVsUpdate(t *testing.T) {
	db := testdb.OpenTestDB(t)

	// No ID yet: Save takes the create path and assigns one.
	p := Person{Name: "alice", Age: 28, Tags: []string{"alpha", "beta"}}
	if err := SavePerson(db, &p); err != nil {
		t.Fatalf("SavePerson (create): %v", err)
	}
	if p.ID == nil {
		t.Fatal("SavePerson: create path did not set the ID")
	}
	id := p.ID
	t.Cleanup(func() {
		if err := <-db.G().V(id).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop person %v: %v", id, err)
		}
	})

	created := reload(t, db, id)
	time.Sleep(25 * time.Millisecond)

	// ID set: Save updates the same vertex in place.
	p.Name = "alice"
	p.Age = 30
	if err := SavePerson(db, &p); err != nil {
		t.Fatalf("SavePerson (update): %v", err)
	}
	if p.ID != id {
		t.Errorf("SavePerson changed the ID: %v -> %v", id, p.ID)
	}
	if n := nameCount(t, db, "alice"); n != 1 {
		t.Errorf("name count after update = %d, want 1 (update must not create a second vertex)", n)
	}

	got := reload(t, db, id)
	if got.Age != 30 {
		t.Errorf("Age after update = %d, want 30", got.Age)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("CreatedAt changed on update: %v -> %v", created.CreatedAt, got.CreatedAt)
	}
	if !got.LastModified.After(created.LastModified) {
		t.Errorf("LastModified not refreshed on update: %v -> %v", created.LastModified, got.LastModified)
	}

	// The update path writes every mapped field: a zero value overwrites.
	p.Age = 0
	if err := SavePerson(db, &p); err != nil {
		t.Fatalf("SavePerson (zero overwrite): %v", err)
	}
	if got := reload(t, db, id); got.Age != 0 {
		t.Errorf("Age = %d after saving a zero value, want 0 (zero values are written)", got.Age)
	}
}

func TestUpdateSingle(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice", 28, []string{"alpha", "beta"})
	bob := seedPerson(t, db, "bob", 35, nil)
	seedPerson(t, db, "carol", 19, nil)

	before := reload(t, db, alice.ID)
	time.Sleep(25 * time.Millisecond)

	if err := GrowOlder(db, "alice", 30); err != nil {
		t.Fatalf("GrowOlder: %v", err)
	}

	got := reload(t, db, alice.ID)
	if got.Age != 30 {
		t.Errorf("Age = %d, want 30", got.Age)
	}
	if got.Name != "alice" || !slices.Equal(got.Tags, []string{"alpha", "beta"}) {
		t.Errorf("untouched properties changed: name=%q tags=%v", got.Name, got.Tags)
	}
	if !got.LastModified.After(before.LastModified) {
		t.Errorf("LastModified not refreshed: %v -> %v", before.LastModified, got.LastModified)
	}
	if !got.CreatedAt.Equal(before.CreatedAt) {
		t.Errorf("CreatedAt changed on update: %v -> %v", before.CreatedAt, got.CreatedAt)
	}

	// The update is scoped to the query's matches.
	if got := reload(t, db, bob.ID); got.Age != 35 {
		t.Errorf("bob Age = %d, want 35 (other matches untouched)", got.Age)
	}
}

func TestUpdatesMap(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice", 28, []string{"alpha", "beta"})

	before := reload(t, db, alice.ID)
	time.Sleep(25 * time.Millisecond)

	props := map[string]any{"name": "alice2", "age": 30}
	if err := EditPerson(db, "alice", props); err != nil {
		t.Fatalf("EditPerson: %v", err)
	}

	got := reload(t, db, alice.ID)
	if got.Name != "alice2" || got.Age != 30 {
		t.Errorf("after Updates: name=%q age=%d, want alice2/30", got.Name, got.Age)
	}
	if !slices.Equal(got.Tags, []string{"alpha", "beta"}) {
		t.Errorf("untouched Tags changed: %v", got.Tags)
	}
	if !got.LastModified.After(before.LastModified) {
		t.Errorf("LastModified not refreshed: %v -> %v", before.LastModified, got.LastModified)
	}
}

func TestRemoveProperty(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice", 28, []string{"alpha", "beta"})

	before := reload(t, db, alice.ID)
	time.Sleep(25 * time.Millisecond)

	if err := DropTags(db, "alice"); err != nil {
		t.Fatalf("DropTags: %v", err)
	}

	stored := readStored(t, db, "writes_person", alice.ID)
	if _, ok := stored["tags"]; ok {
		t.Errorf("tags property still present after RemoveProperty: %v", stored["tags"])
	}
	if _, ok := stored["name"]; !ok {
		t.Error("name property was removed too; RemoveProperty must only drop the named property")
	}
	got := reload(t, db, alice.ID)
	if !got.LastModified.After(before.LastModified) {
		t.Errorf("LastModified not refreshed: %v -> %v", before.LastModified, got.LastModified)
	}
}

func TestRemoveProperties(t *testing.T) {
	db := testdb.OpenTestDB(t)
	alice := seedPerson(t, db, "alice", 28, []string{"alpha", "beta"})

	if err := DropAgeAndTags(db, "alice"); err != nil {
		t.Fatalf("DropAgeAndTags: %v", err)
	}

	stored := readStored(t, db, "writes_person", alice.ID)
	if _, ok := stored["age"]; ok {
		t.Errorf("age property still present: %v", stored["age"])
	}
	if _, ok := stored["tags"]; ok {
		t.Errorf("tags property still present: %v", stored["tags"])
	}
	if _, ok := stored["name"]; !ok {
		t.Error("name property was removed too")
	}
}

func TestDelete(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPerson(t, db, "alice", 28, nil)
	bob := seedPerson(t, db, "bob", 35, nil)
	seedPerson(t, db, "carol", 19, nil)

	if err := DeletePeople(db, "alice", "carol"); err != nil {
		t.Fatalf("DeletePeople: %v", err)
	}

	if n := nameCount(t, db, "alice"); n != 0 {
		t.Errorf("alice count = %d after delete, want 0", n)
	}
	if n := nameCount(t, db, "carol"); n != 0 {
		t.Errorf("carol count = %d after delete, want 0", n)
	}
	if n := nameCount(t, db, "bob"); n != 1 {
		t.Errorf("bob count = %d, want 1 (non-matching vertex survives)", n)
	}
	if _, err := driver.Model[Person](db).ID(bob.ID); err != nil {
		t.Errorf("bob lookup after delete: %v", err)
	}
}

// pins v0.6.5 behavior; revisit at update pass.
// On the default (non-Neptune) driver, Create and the Save update path write
// a slice field as a single property value holding the whole list, so a
// per-element filter matches nothing; Query.Update/Updates instead drop the
// property and rewrite it per element, and the filter then matches. Per-element
// writes on create/save happen only under Config.Driver == Neptune.
func TestSliceWriteMode(t *testing.T) {
	db := testdb.OpenTestDB(t)
	p := seedPerson(t, db, "slice-person", 28, []string{"alpha", "beta"})

	tagsEQ := func() int {
		t.Helper()
		n, err := driver.Model[Person](db).
			Where("name", comparator.EQ, "slice-person").
			Where("tags", comparator.EQ, "alpha").
			Count()
		if err != nil {
			t.Fatalf("tags EQ alpha: %v", err)
		}
		return n
	}

	// After Create: one property value that is itself the list.
	if n := tagsEQ(); n != 0 {
		t.Errorf("tags EQ alpha after Create = %d matches, want 0 (whole list is one value)", n)
	}
	stored := readStored(t, db, "writes_person", p.ID)
	if len(stored["tags"]) != 1 {
		t.Fatalf("stored tags = %v, want exactly 1 property value", stored["tags"])
	}
	list, ok := stored["tags"][0].([]any)
	if !ok || !slices.Equal(list, []any{"alpha", "beta"}) {
		t.Errorf("stored tags[0] = %#v, want the single value [alpha beta]", stored["tags"][0])
	}

	// Update rewrites the property per element.
	if err := driver.Model[Person](db).
		Where("name", comparator.EQ, "slice-person").
		Update("tags", []string{"alpha", "beta"}); err != nil {
		t.Fatalf("Update tags: %v", err)
	}
	if n := tagsEQ(); n != 1 {
		t.Errorf("tags EQ alpha after Update = %d matches, want 1 (per-element values)", n)
	}
	stored = readStored(t, db, "writes_person", p.ID)
	if !slices.Equal(stored["tags"], []any{"alpha", "beta"}) {
		t.Errorf("stored tags after Update = %v, want two values [alpha beta]", stored["tags"])
	}

	// Updates takes the same per-element path.
	if err := driver.Model[Person](db).
		Where("name", comparator.EQ, "slice-person").
		Update("tags", []string{"alpha"}); err != nil {
		t.Fatalf("Update tags back to one element: %v", err)
	}
	if err := EditPerson(db, "slice-person", map[string]any{"tags": []string{"alpha", "beta"}}); err != nil {
		t.Fatalf("EditPerson tags: %v", err)
	}
	if n := tagsEQ(); n != 1 {
		t.Errorf("tags EQ alpha after Updates = %d matches, want 1", n)
	}

	// And a Save with the ID set writes the whole list as one value again.
	got := reload(t, db, p.ID)
	got.Age = 29
	if err := SavePerson(db, &got); err != nil {
		t.Fatalf("SavePerson: %v", err)
	}
	if n := tagsEQ(); n != 0 {
		t.Errorf("tags EQ alpha after Save update = %d matches, want 0 (Save writes the whole list as one value)", n)
	}
}

// pins v0.6.5 behavior; revisit at update pass.
// Updates and RemoveProperties validate every key against the model's gremlin
// tags before touching the database: an unknown key or "id" fails the whole
// call and writes nothing, not even the valid keys.
func TestUpdatesValidatesKeys(t *testing.T) {
	db := testdb.OpenTestDB(t)
	p := seedPerson(t, db, "validate-person", 28, nil)

	before := reload(t, db, p.ID)

	// Update with an unknown key.
	err := driver.Model[Person](db).Where("name", comparator.EQ, "validate-person").
		Update("nope", 1)
	if err == nil || !strings.Contains(err.Error(), "propertyName not found in gremlin struct tags: nope") {
		t.Errorf("Update(unknown) error = %v, want a not-found error naming the key", err)
	}

	// Updates with a bad key among good keys: nothing is written at all.
	err = EditPerson(db, "validate-person", map[string]any{"age": 99, "nope": 1})
	if err == nil || !strings.Contains(err.Error(), "propertyName not found in gremlin struct tags: nope") {
		t.Errorf("Updates(mixed keys) error = %v, want a not-found error naming the key", err)
	}

	// The id key is rejected outright.
	err = driver.Model[Person](db).Where("name", comparator.EQ, "validate-person").
		Updates(map[string]any{"id": "x"})
	if err == nil || !strings.Contains(err.Error(), "cannot update vertex id") {
		t.Errorf(`Updates("id") error = %v, want "cannot update vertex id"`, err)
	}

	// RemoveProperties validates the same way.
	err = driver.Model[Person](db).Where("name", comparator.EQ, "validate-person").
		RemoveProperties("age", "nope")
	if err == nil || !strings.Contains(err.Error(), "propertyName not found in gremlin struct tags: nope") {
		t.Errorf("RemoveProperties(unknown) error = %v, want a not-found error naming the key", err)
	}
	err = driver.Model[Person](db).Where("name", comparator.EQ, "validate-person").
		RemoveProperties("id")
	if err == nil || !strings.Contains(err.Error(), "cannot remove vertex id") {
		t.Errorf(`RemoveProperties("id") error = %v, want "cannot remove vertex id"`, err)
	}

	// Nothing was written: same age, same last-modified.
	got := reload(t, db, p.ID)
	if got.Age != 28 {
		t.Errorf("Age = %d, want 28 (the failed updates must not write)", got.Age)
	}
	if !got.LastModified.Equal(before.LastModified) {
		t.Errorf("LastModified changed: %v -> %v (failed calls must not stamp)", before.LastModified, got.LastModified)
	}
	stored := readStored(t, db, "writes_person", p.ID)
	if _, ok := stored["age"]; !ok {
		t.Error("age property is gone; the failed RemoveProperties must not remove")
	}
}

func TestUpdateNilValue(t *testing.T) {
	db := testdb.OpenTestDB(t)
	p := seedPerson(t, db, "nil-person", 28, []string{"alpha", "beta"})

	// A nil scalar is written as a single null value; on this backend the
	// property ends up gone, the same observable state as RemoveProperty.
	if err := driver.Model[Person](db).Where("name", comparator.EQ, "nil-person").
		Update("age", nil); err != nil {
		t.Fatalf("Update(age, nil): %v", err)
	}
	if stored := readStored(t, db, "writes_person", p.ID); len(stored["age"]) != 0 {
		t.Errorf("stored age = %v, want the property gone after Update(age, nil)", stored["age"])
	}
	if got := reload(t, db, p.ID); got.Age != 0 {
		t.Errorf("Age = %d, want 0", got.Age)
	}
	if err := driver.Model[Person](db).Where("name", comparator.EQ, "nil-person").
		RemoveProperty("age"); err != nil {
		t.Fatalf("RemoveProperty(age) after nil update: %v", err)
	}

	// A nil slice value drops the property in the same traversal.
	if err := driver.Model[Person](db).Where("name", comparator.EQ, "nil-person").
		Update("tags", nil); err != nil {
		t.Fatalf("Update(tags, nil): %v", err)
	}
	if stored := readStored(t, db, "writes_person", p.ID); len(stored["tags"]) != 0 {
		t.Errorf("stored tags = %v, want the property dropped after Update(tags, nil)", stored["tags"])
	}

	// Pointer values are unwrapped: the value behind the pointer is written.
	tags := []string{"gamma", "delta"}
	if err := driver.Model[Person](db).Where("name", comparator.EQ, "nil-person").
		Update("tags", &tags); err != nil {
		t.Fatalf("Update(tags, &tags): %v", err)
	}
	n, err := driver.Model[Person](db).
		Where("name", comparator.EQ, "nil-person").
		Where("tags", comparator.EQ, "gamma").
		Count()
	if err != nil {
		t.Fatalf("count gamma: %v", err)
	}
	if n != 1 {
		t.Errorf("tags EQ gamma after pointer update = %d, want 1 (pointer value unwrapped)", n)
	}

	// A nil pointer to a slice drops the property, like a plain nil slice.
	var nilTags *[]string
	if err := driver.Model[Person](db).Where("name", comparator.EQ, "nil-person").
		Update("tags", nilTags); err != nil {
		t.Fatalf("Update(tags, nil pointer): %v", err)
	}
	if stored := readStored(t, db, "writes_person", p.ID); len(stored["tags"]) != 0 {
		t.Errorf("stored tags = %v, want the property dropped by a nil pointer to a slice", stored["tags"])
	}

	// A pointer to a scalar writes the value behind it.
	age := 31
	if err := driver.Model[Person](db).Where("name", comparator.EQ, "nil-person").
		Update("age", &age); err != nil {
		t.Fatalf("Update(age, &age): %v", err)
	}
	if got := reload(t, db, p.ID); got.Age != 31 {
		t.Errorf("Age = %d, want 31 (pointer to scalar unwrapped)", got.Age)
	}
}

// MetaPerson models a map-typed property for the map-value note on the page.
type MetaPerson struct {
	gsmtypes.Vertex
	Name string            `gremlin:"name"`
	Meta map[string]string `gremlin:"meta"`
}

// TestMapValueUpdate pins the caveat about map values: despite the
// "Cardinality.Set with keys as the value" doc comment, a map value is
// written as a single property value — the whole map replaces the old value.
func TestMapValueUpdate(t *testing.T) {
	db := testdb.OpenTestDB(t)

	m := MetaPerson{Name: "meta-person", Meta: map[string]string{"k": "v"}}
	if err := driver.Create(db, &m); err != nil {
		t.Fatalf("create MetaPerson: %v", err)
	}
	t.Cleanup(func() {
		if err := <-db.G().V(m.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop %v: %v", m.ID, err)
		}
	})

	stored := readStored(t, db, "meta_person", m.ID)
	if len(stored["meta"]) != 1 {
		t.Fatalf("stored meta = %v, want exactly 1 property value", stored["meta"])
	}
	if !reflect.DeepEqual(stored["meta"], []any{map[any]any{"k": "v"}}) {
		t.Errorf("stored meta = %#v, want the single map value {k: v}", stored["meta"])
	}

	// Updates replaces the whole map as one value; there are no per-key
	// writes, and no key from the old value survives separately.
	err := driver.Model[MetaPerson](db).Where("name", comparator.EQ, "meta-person").
		Update("meta", map[string]string{"k2": "v2"})
	if err != nil {
		t.Fatalf("Update meta: %v", err)
	}
	stored = readStored(t, db, "meta_person", m.ID)
	if !reflect.DeepEqual(stored["meta"], []any{map[any]any{"k2": "v2"}}) {
		t.Errorf("stored meta after update = %#v, want the single map value {k2: v2}", stored["meta"])
	}
}
