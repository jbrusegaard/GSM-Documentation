package guides

import (
	"maps"
	"testing"
	"time"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
)

// TestSerializationRoundTrip runs the serialization guide's round-trip: the
// Attributes field is created as a JSON string, read back through the model
// (which deserializes it), and the stored representation is checked with a
// raw read scoped to the vertex ID.
func TestSerializationRoundTrip(t *testing.T) {
	db := testdb.OpenTestDB(t)

	loaded, err := RoundTripService(db)
	if err != nil {
		t.Fatalf("RoundTripService: %v", err)
	}
	if loaded.ID == nil {
		t.Fatal("RoundTripService returned a service without an ID")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(loaded.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop service %v: %v", loaded.ID, err)
		}
	})

	if loaded.Name != "search-1" {
		t.Errorf("Name = %q, want %q", loaded.Name, "search-1")
	}
	want := Attributes{"env": "prod"}
	if !maps.Equal(loaded.Attributes, want) {
		t.Errorf("Attributes = %v, want %v", loaded.Attributes, want)
	}

	// The stored property must be the serialized JSON string, not a map.
	result, err := db.G().V(loaded.ID).HasLabel("service").ElementMap().Next()
	if err != nil {
		t.Fatalf("raw read service %v: %v", loaded.ID, err)
	}
	stored, ok := result.GetInterface().(map[any]any)
	if !ok {
		t.Fatalf("raw read returned %T, want map[any]any", result.GetInterface())
	}
	if got := stored["attributes"]; got != `{"env":"prod"}` {
		t.Errorf("stored attributes = %#v, want the JSON string %q", got, `{"env":"prod"}`)
	}
}

// TestLabelOverride pins the labels guide: CatalogItem vertices are stored
// under the custom label "product" — never under the snake-cased struct
// name — and the model query finds them without any HasLabel step.
func TestLabelOverride(t *testing.T) {
	db := testdb.OpenTestDB(t)

	item, err := AddProduct(db, "widget-a", 9.99)
	if err != nil {
		t.Fatalf("AddProduct: %v", err)
	}
	if item.ID == nil {
		t.Fatal("AddProduct returned an item without an ID")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(item.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop product %v: %v", item.ID, err)
		}
	})

	if got := driver.GetLabel[CatalogItem](); got != "product" {
		t.Errorf("GetLabel[CatalogItem]() = %q, want %q", got, "product")
	}

	underProduct, err := db.G().V().HasLabel("product").Has("name", "widget-a").Count().Next()
	if err != nil {
		t.Fatalf("raw count under product: %v", err)
	}
	productCount, err := underProduct.GetInt()
	if err != nil {
		t.Fatalf("raw count under product: %v", err)
	}
	if productCount != 1 {
		t.Errorf("vertices under label product named widget-a = %d, want 1", productCount)
	}

	underSnake, err := db.G().V().HasLabel("catalog_item").Has("name", "widget-a").Count().Next()
	if err != nil {
		t.Fatalf("raw count under catalog_item: %v", err)
	}
	snakeCount, err := underSnake.GetInt()
	if err != nil {
		t.Fatalf("raw count under catalog_item: %v", err)
	}
	if snakeCount != 0 {
		t.Errorf("vertices under the default label catalog_item = %d, want 0", snakeCount)
	}

	found, err := FindProduct(db, "widget-a")
	if err != nil {
		t.Fatalf("FindProduct: %v", err)
	}
	if found.Name != "widget-a" || found.Price != 9.99 {
		t.Errorf("FindProduct = %+v, want widget-a at 9.99", found)
	}
}

// TestUnmappedPropertiesCaptured runs the unmapped-properties guide: a
// property added outside the struct (raw Gremlin, after the model create)
// is handed to SetUnmappedProperties on load, and the mapped fields are
// not among the leftovers.
func TestUnmappedPropertiesCaptured(t *testing.T) {
	db := testdb.OpenTestDB(t)

	loaded, err := TrackDeployment(db, "staging-1")
	if err != nil {
		t.Fatalf("TrackDeployment: %v", err)
	}
	if loaded.ID == nil {
		t.Fatal("TrackDeployment returned a deployment without an ID")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(loaded.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop deployment %v: %v", loaded.ID, err)
		}
	})

	if loaded.Name != "staging-1" {
		t.Errorf("Name = %q, want %q", loaded.Name, "staging-1")
	}
	// The value map's "label" key is not a mapped field either, so it also
	// arrives as a leftover; the mapped fields are not.
	want := map[string]any{"region": "eu-west-1", "label": "deployment"}
	if !maps.Equal(loaded.unmapped, want) {
		t.Errorf("unmapped = %v, want %v (mapped fields must not be leftovers)",
			loaded.unmapped, want)
	}
}

// TestLastModifiedRename pins the renamed-tracking guide: creates stamp the
// redirected UpdatedAt field and never write the superseded last_modified
// property — after create, after Save, and after a targeted update.
func TestLastModifiedRename(t *testing.T) {
	db := testdb.OpenTestDB(t)

	article := Article{Title: "draft"}
	if err := driver.Create(db, &article); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if article.ID == nil {
		t.Fatal("Create did not set an ID on the article")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(article.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop article %v: %v", article.ID, err)
		}
	})

	if article.UpdatedAt.IsZero() {
		t.Error("Create should have stamped the redirected UpdatedAt field")
	}
	if !article.LastModified.IsZero() {
		t.Errorf("embedded LastModified must stay zero under a rename, got %v", article.LastModified)
	}

	// assertStored raw-reads the vertex: updated_at present and equal to the
	// in-memory stamp at the server's millisecond precision, last_modified
	// absent, created_at still stamped.
	assertStored := func(stage string) map[any]any {
		t.Helper()
		result, err := db.G().V(article.ID).HasLabel("article").ElementMap().Next()
		if err != nil {
			t.Fatalf("%s: raw read article %v: %v", stage, article.ID, err)
		}
		stored, ok := result.GetInterface().(map[any]any)
		if !ok {
			t.Fatalf("%s: raw read returned %T, want map[any]any", stage, result.GetInterface())
		}
		if _, ok := stored["updated_at"]; !ok {
			t.Errorf("%s: stored properties lack %q, got keys %v", stage, "updated_at", rawKeys(stored))
		}
		if _, ok := stored["last_modified"]; ok {
			t.Errorf("%s: superseded last_modified must be skipped, got keys %v", stage, rawKeys(stored))
		}
		if _, ok := stored["created_at"]; !ok {
			t.Errorf("%s: created_at is stamped unconditionally, got keys %v", stage, rawKeys(stored))
		}
		return stored
	}

	stored := assertStored("after create")
	if got := rawTimeAsMillis(t, stored["updated_at"]); !got.Equal(article.UpdatedAt.Truncate(time.Millisecond)) {
		t.Errorf("stored updated_at = %v, want %v", got, article.UpdatedAt.Truncate(time.Millisecond))
	}

	saved := Article{Title: "revise"}
	saved.ID = article.ID
	saved.UpdatedAt = article.UpdatedAt
	if err := driver.Save(db, &saved); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !saved.UpdatedAt.After(article.UpdatedAt.Truncate(time.Millisecond)) &&
		!saved.UpdatedAt.Equal(article.UpdatedAt) {
		t.Errorf("Save refreshed UpdatedAt backwards: %v then %v", article.UpdatedAt, saved.UpdatedAt)
	}
	assertStored("after save")

	updated, err := RetitleArticle(db, article.ID, "final")
	if err != nil {
		t.Fatalf("RetitleArticle: %v", err)
	}
	if updated.Title != "final" {
		t.Errorf("Title = %q, want %q", updated.Title, "final")
	}
	if updated.UpdatedAt.Before(article.UpdatedAt) {
		t.Errorf("Update refreshed updated_at backwards: %v then %v", article.UpdatedAt, updated.UpdatedAt)
	}
	stored = assertStored("after update")
	if got := rawTimeAsMillis(t, stored["updated_at"]); !got.Equal(updated.UpdatedAt.Truncate(time.Millisecond)) {
		t.Errorf("stored updated_at = %v, want %v", got, updated.UpdatedAt.Truncate(time.Millisecond))
	}
}

// TestLastModifiedDisabled pins the disabled-tracking guide: with tracking
// off, nothing stamps last_modified — not create, not Save, not a targeted
// update — while created_at is still written on create.
func TestLastModifiedDisabled(t *testing.T) {
	db := testdb.OpenTestDB(t)

	snap := Snapshot{Name: "nightly"}
	if err := driver.Create(db, &snap); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if snap.ID == nil {
		t.Fatal("Create did not set an ID on the snapshot")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(snap.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop snapshot %v: %v", snap.ID, err)
		}
	})

	if !snap.LastModified.IsZero() {
		t.Errorf("Create must not stamp last_modified when tracking is disabled, got %v", snap.LastModified)
	}
	if snap.CreatedAt.IsZero() {
		t.Error("created_at is stamped unconditionally on create")
	}

	assertSilent := func(stage string) {
		t.Helper()
		result, err := db.G().V(snap.ID).HasLabel("snapshot").ElementMap().Next()
		if err != nil {
			t.Fatalf("%s: raw read snapshot %v: %v", stage, snap.ID, err)
		}
		stored, ok := result.GetInterface().(map[any]any)
		if !ok {
			t.Fatalf("%s: raw read returned %T, want map[any]any", stage, result.GetInterface())
		}
		if _, ok := stored["last_modified"]; ok {
			t.Errorf("%s: tracking is disabled, no last_modified may be written, got keys %v",
				stage, rawKeys(stored))
		}
		if _, ok := stored["created_at"]; !ok {
			t.Errorf("%s: created_at is stamped unconditionally, got keys %v", stage, rawKeys(stored))
		}
	}

	assertSilent("after create")

	snap.Name = "nightly-2"
	if err := driver.Save(db, &snap); err != nil {
		t.Fatalf("Save: %v", err)
	}
	assertSilent("after save")

	if err := driver.Model[Snapshot](db).
		Where("name", comparator.EQ, "nightly-2").
		Update("name", "nightly-3"); err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertSilent("after update")

	final, err := driver.Model[Snapshot](db).
		Where("name", comparator.EQ, "nightly-3").
		Take()
	if err != nil {
		t.Fatalf("reload renamed snapshot: %v", err)
	}
	if final.Name != "nightly-3" {
		t.Errorf("Name = %q, want %q", final.Name, "nightly-3")
	}
}

// rawKeys renders a result map's keys for failure messages.
func rawKeys(m map[any]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		if s, ok := k.(string); ok {
			keys = append(keys, s)
		}
	}
	return keys
}

// rawTimeAsMillis converts a raw value-map timestamp to a time.Time for
// millisecond-precision comparisons.
func rawTimeAsMillis(t *testing.T, value any) time.Time {
	t.Helper()
	switch ts := value.(type) {
	case time.Time:
		return ts.Truncate(time.Millisecond)
	case *time.Time:
		if ts != nil {
			return ts.Truncate(time.Millisecond)
		}
	}
	t.Fatalf("timestamp property is %T, want a time", value)
	return time.Time{}
}
