package gettingstarted

import (
	"testing"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
)

func TestGettingStartedRoundTrip(t *testing.T) {
	db := testdb.OpenTestDB(t)

	alice, err := CreatePerson(db)
	if err != nil {
		t.Fatalf("CreatePerson: %v", err)
	}
	if alice.ID == nil {
		t.Fatal("CreatePerson did not set an ID on the returned person")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(alice.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop person %v: %v", alice.ID, err)
		}
	})

	if alice.Name != "alice" {
		t.Errorf("Name = %q, want %q", alice.Name, "alice")
	}
	if alice.Age != 28 {
		t.Errorf("Age = %d, want 28", alice.Age)
	}
	if alice.Email != "alice@example.com" {
		t.Errorf("Email = %q, want %q", alice.Email, "alice@example.com")
	}

	found, err := FindPersonByEmail(db)
	if err != nil {
		t.Fatalf("FindPersonByEmail: %v", err)
	}
	if found.ID != alice.ID {
		t.Errorf("FindPersonByEmail returned %v, want %v", found.ID, alice.ID)
	}
	if found.Name != "alice" || found.Age != 28 {
		t.Errorf("FindPersonByEmail returned %+v, want alice/28", *found)
	}

	people, err := ListPeopleOver18(db)
	if err != nil {
		t.Fatalf("ListPeopleOver18: %v", err)
	}
	var seen bool
	for _, p := range people {
		if p.ID == alice.ID {
			seen = true
			if p.Name != "alice" || p.Age != 28 {
				t.Errorf("ListPeopleOver18 returned %+v for alice, want alice/28", p)
			}
		}
	}
	if !seen {
		t.Errorf("ListPeopleOver18 did not contain alice (%v); got %d people", alice.ID, len(people))
	}
}
