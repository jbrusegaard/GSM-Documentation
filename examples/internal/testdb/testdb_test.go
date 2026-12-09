package testdb

import (
	"testing"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

type smokeVertex struct {
	gsmtypes.Vertex
	Name string `json:"name" gremlin:"name"`
}

func TestSmokeCreateRoundTrip(t *testing.T) {
	db := OpenTestDB(t)

	v := smokeVertex{Name: "smoke"}
	if err := driver.Create(db, &v); err != nil {
		t.Fatalf("driver.Create: %v", err)
	}
	if v.ID == nil {
		t.Fatal("driver.Create did not set v.ID")
	}

	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(v.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop vertex %v: %v", v.ID, err)
		}
	})
}
