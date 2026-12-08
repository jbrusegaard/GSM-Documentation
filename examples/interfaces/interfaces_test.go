package interfaces

import (
	"maps"
	"testing"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
)

// TestSerializerRoundTrip exercises the serializer examples end to end: the
// Attributes field is created as a JSON string, read back through the model
// (which deserializes it), and the stored representation is checked with a
// raw read scoped to the vertex ID.
func TestSerializerRoundTrip(t *testing.T) {
	db := testdb.OpenTestDB(t)

	loaded, err := RoundTripServer(db)
	if err != nil {
		t.Fatalf("RoundTripServer: %v", err)
	}
	if loaded.ID == nil {
		t.Fatal("RoundTripServer returned a server without an ID")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(loaded.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop server %v: %v", loaded.ID, err)
		}
	})

	want := Attributes{"env": "prod"}
	if !maps.Equal(loaded.Attributes, want) {
		t.Errorf("Attributes = %v, want %v", loaded.Attributes, want)
	}

	// The stored property must be the serialized JSON string, not a map.
	result, err := db.G().V(loaded.ID).HasLabel("server").ElementMap().Next()
	if err != nil {
		t.Fatalf("raw read server %v: %v", loaded.ID, err)
	}
	stored, ok := result.GetInterface().(map[any]any)
	if !ok {
		t.Fatalf("raw read returned %T, want map[any]any", result.GetInterface())
	}
	if got := stored["attributes"]; got != `{"env":"prod"}` {
		t.Errorf("stored attributes = %#v, want the JSON string %q", got, `{"env":"prod"}`)
	}
}

// TestLastModifiedRenameLandsOnUpdatedAt creates a model whose last-modified
// tracking is renamed to "updated_at" with the stamp redirected into the
// custom field, then raw-reads the stored vertex: updated_at must be
// written, and the superseded last_modified property must not be.
func TestLastModifiedRenameLandsOnUpdatedAt(t *testing.T) {
	db := testdb.OpenTestDB(t)

	post := Post{Title: "graphs"}
	if err := driver.Create(db, &post); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if post.ID == nil {
		t.Fatal("Create did not set an ID on the post")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(post.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop post %v: %v", post.ID, err)
		}
	})

	if post.UpdatedAt.IsZero() {
		t.Error("Create should have stamped the redirected UpdatedAt field")
	}

	result, err := db.G().V(post.ID).HasLabel("post").ElementMap().Next()
	if err != nil {
		t.Fatalf("raw read post %v: %v", post.ID, err)
	}
	stored, ok := result.GetInterface().(map[any]any)
	if !ok {
		t.Fatalf("raw read returned %T, want map[any]any", result.GetInterface())
	}
	if _, ok := stored["updated_at"]; !ok {
		t.Errorf("stored properties lack %q; the renamed tracked property must be written, got %v", "updated_at", storedKeys(stored))
	}
	if _, ok := stored["last_modified"]; ok {
		t.Errorf("stored properties contain %q; the superseded embedded field must be skipped, got %v", "last_modified", storedKeys(stored))
	}
}

// storedKeys renders a result map's keys for failure messages.
func storedKeys(m map[any]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		if s, ok := k.(string); ok {
			keys = append(keys, s)
		}
	}
	return keys
}
