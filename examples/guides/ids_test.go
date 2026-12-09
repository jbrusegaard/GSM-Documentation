package guides

import (
	"crypto/rand"
	"fmt"
	"os"
	"testing"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
)

// requireLive skips the calling test unless the live suite is requested.
// Tests that open their own drivers (custom Config values) use this in
// place of testdb.OpenTestDB.
func requireLive(t *testing.T) {
	t.Helper()
	if os.Getenv("GSM_LIVE") != "1" {
		t.Skip("set GSM_LIVE=1 and docker compose up -d")
	}
}

// newUUID returns a random RFC 4122 version-4 UUID string. The reference
// server runs TinkerPop's UUID id strategy, so IDs the server assigns — or
// accepts from an IDGenerator — must be UUIDs.
func newUUID(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatalf("crypto/rand: %v", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// guideTestURL resolves the live server URL the same way testdb does:
// GSM_TEST_URL when set, the local default otherwise. It deliberately
// duplicates internal/testdb's URL resolution (the urlEnvVar/defaultTest
// constants and OpenTestDB's env handling in testdb.go) rather than sharing
// it, to keep that package's footprint untouched — update this in lockstep
// if testdb's default/env handling changes.
func guideTestURL(t *testing.T) string {
	t.Helper()
	if url := os.Getenv("GSM_TEST_URL"); url != "" {
		return url
	}
	return "ws://localhost:8182"
}

// TestPresetIDDroppedOnCreate pins the IDs guide: an ID set on the struct
// before driver.Create is ignored — the vertex is created with a fresh ID,
// no vertex exists under the pre-picked ID, and the struct's ID field is
// overwritten with the ID that was actually assigned.
func TestPresetIDDroppedOnCreate(t *testing.T) {
	db := testdb.OpenTestDB(t)

	// A UUID-shaped pre-picked ID keeps the check clean: the only question
	// is whether the create path uses it, not whether the server accepts
	// the format.
	picked := newUUID(t)
	inv, err := InvoiceWithPresetID(db, picked)
	if err != nil {
		t.Fatalf("InvoiceWithPresetID: %v", err)
	}
	if inv.ID == nil {
		t.Fatal("Create did not set an ID on the invoice")
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(inv.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop invoice %v: %v", inv.ID, err)
		}
	})

	if fmt.Sprint(inv.ID) == picked {
		t.Errorf("invoice kept the pre-picked ID %v; the create path assigns a fresh one", inv.ID)
	}
	rows, err := db.G().V(picked).ElementMap().ToList()
	if err != nil {
		t.Fatalf("raw read at pre-picked ID: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("vertices at the pre-picked ID %v = %d, want 0", picked, len(rows))
	}

	// The struct's ID now points at a real vertex: the by-ID lookup finds
	// it, proving the overwrite stored the assigned ID, not the picked one.
	found, err := InvoiceByID(db, inv.ID)
	if err != nil {
		t.Fatalf("InvoiceByID(%v): %v", inv.ID, err)
	}
	if found.Number != "res-001" {
		t.Errorf("InvoiceByID Number = %q, want %q", found.Number, "res-001")
	}
}

// TestIDGeneratorAssignsIDs pins the IDs guide's generator path: with
// Config.IDGenerator, created vertices carry the generated IDs; a generator
// returning nil falls back to the server-assigned ID; and ID()/IDs()
// lookups find the vertices.
func TestIDGeneratorAssignsIDs(t *testing.T) {
	requireLive(t)
	url := guideTestURL(t)

	// The reference server runs TinkerPop's UUID id strategy, so the
	// generator hands out random UUIDs; the IDs it returns are recorded to
	// compare against the assigned vertex IDs.
	var generated []string
	db, err := OpenInvoiceDriver(url, func() any {
		id := newUUID(t)
		generated = append(generated, id)
		return id
	})
	if err != nil {
		t.Fatalf("OpenInvoiceDriver: %v", err)
	}
	t.Cleanup(db.Close)

	inv1, err := CreateInvoice(db, "gen-1", 1.5)
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	inv2, err := CreateInvoice(db, "gen-2", 2.5)
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}

	// A generator that returns nil leaves the ID to the server.
	nilDB, err := OpenInvoiceDriver(url, func() any { return nil })
	if err != nil {
		t.Fatalf("OpenInvoiceDriver(nil generator): %v", err)
	}
	t.Cleanup(nilDB.Close)
	inv3, err := CreateInvoice(nilDB, "gen-3", 3.5)
	if err != nil {
		t.Fatalf("CreateInvoice on nil-generator driver: %v", err)
	}

	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		for _, id := range []any{inv1.ID, inv2.ID, inv3.ID} {
			if err := <-db.G().V(id).Drop().Iterate(); err != nil {
				t.Errorf("cleanup: drop invoice %v: %v", id, err)
			}
		}
	})

	if len(generated) != 2 {
		t.Fatalf("generator ran %d times, want 2 (once per create)", len(generated))
	}
	// The vertex IDs come back as gremlingo's UUID type, so the generated
	// strings are compared in their string form.
	if fmt.Sprint(inv1.ID) != generated[0] {
		t.Errorf("inv1.ID = %v, want the generated %v", inv1.ID, generated[0])
	}
	if fmt.Sprint(inv2.ID) != generated[1] {
		t.Errorf("inv2.ID = %v, want the generated %v", inv2.ID, generated[1])
	}
	if inv3.ID == nil || fmt.Sprint(inv3.ID) == "" {
		t.Error("nil generator: Create must still assign a server ID")
	}

	// The generated ID is the vertex's real ID: a raw read scoped to it
	// finds the invoice.
	stored, err := db.G().V(inv1.ID).HasLabel("invoice").ElementMap().Next()
	if err != nil {
		t.Fatalf("raw read %v: %v", inv1.ID, err)
	}
	row, ok := stored.GetInterface().(map[any]any)
	if !ok {
		t.Fatalf("raw read returned %T, want map[any]any", stored.GetInterface())
	}
	if row["number"] != "gen-1" {
		t.Errorf("stored number = %#v, want %q", row["number"], "gen-1")
	}

	// ID() and IDs() lookups find the created vertices.
	one, err := InvoiceByID(db, inv1.ID)
	if err != nil {
		t.Fatalf("InvoiceByID(%v): %v", inv1.ID, err)
	}
	if one.Number != "gen-1" || one.Total != 1.5 {
		t.Errorf("InvoiceByID = %+v, want gen-1 at 1.5", one)
	}
	both, err := InvoicesByID(db, inv1.ID, inv2.ID)
	if err != nil {
		t.Fatalf("InvoicesByID: %v", err)
	}
	if len(both) != 2 {
		t.Fatalf("InvoicesByID returned %d invoices, want 2", len(both))
	}
	if both[0].Number != "gen-1" || both[1].Number != "gen-2" {
		t.Errorf("InvoicesByID numbers = [%q %q], want [gen-1 gen-2]",
			both[0].Number, both[1].Number)
	}
}
