package models

import (
	"sort"
	"testing"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
)

func TestOmitEmptyOmitsZeroFields(t *testing.T) {
	db := testdb.OpenTestDB(t)

	member := Member{
		Name:  "alice",
		Email: "alice@example.com",
		// Nickname is intentionally left at its zero value.
	}
	if err := driver.Create(db, &member); err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(member.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop member %v: %v", member.ID, err)
		}
	})

	// Read the stored vertex back without going through the model: db.Label
	// starts a RawQuery scoped to the label, and Next returns the element map
	// keyed by the stored property names.
	result, err := db.Label("member").Has("name", "alice").Next()
	if err != nil {
		t.Fatalf("raw read member alice: %v", err)
	}
	stored, ok := result.GetInterface().(map[any]any)
	if !ok {
		t.Fatalf("raw read returned %T, want map[any]any", result.GetInterface())
	}
	if _, ok := stored["name"]; !ok {
		t.Errorf("stored properties lack %q; set fields must be written, got %v", "name", storedKeys(stored))
	}
	if _, ok := stored["nickname"]; ok {
		t.Errorf("stored properties contain %q; an omitempty field at its zero value must be absent, got %v", "nickname", storedKeys(stored))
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
	sort.Strings(keys)
	return keys
}
