package guides

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// TestErrNotFoundPattern pins the error-handling guide: Take and ID misses
// come back as errors that match errors.Is(err, gsmtypes.ErrNotFound), and
// the legacy string-equality pattern — comparing err.Error() against
// "no more results" — does not hold on v0.6.5. The %w-wrapped example
// helpers keep the sentinel matchable, and Find on an empty query returns
// no results and no error at all.
func TestErrNotFoundPattern(t *testing.T) {
	db := testdb.OpenTestDB(t)

	missingID := fmt.Sprintf("missing-account-%d", time.Now().UnixNano())
	missingName := fmt.Sprintf("no-such-account-%d", time.Now().UnixNano())

	// assertSentinel checks both legs of the pin: the errors.Is match is
	// true and the string-equality pattern is false.
	assertSentinel := func(leg string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: got nil error, want the not-found sentinel", leg)
		}
		if !errors.Is(err, gsmtypes.ErrNotFound) {
			t.Errorf("%s: errors.Is(err, gsmtypes.ErrNotFound) = false, want true (err = %v)", leg, err)
		}
		if err.Error() == "no more results" {
			t.Errorf("%s: err.Error() = %q — the legacy string-equality string; v0.6.5 must not return it",
				leg, err)
		}
	}

	// The ID leg: a miss on a nonexistent graph ID.
	_, err := driver.Model[Account](db).ID(missingID)
	assertSentinel("ID miss", err)
	// The sentinel's own message is what the error carries, not gremlin's
	// no-results text.
	if err.Error() != "vertex/edge not found" {
		t.Errorf("ID miss error = %q, want the sentinel message %q",
			err.Error(), "vertex/edge not found")
	}

	// The Take leg: a query that matches nothing.
	_, err = driver.Model[Account](db).
		Where("name", comparator.EQ, missingName).
		Take()
	assertSentinel("Take miss", err)

	// The wrapped-context legs: the example helpers wrap with %w, so the
	// sentinel stays matchable and the error keeps its call-site context.
	_, err = FetchAccount(db, missingID)
	assertSentinel("FetchAccount miss", err)
	if !strings.HasPrefix(err.Error(), "fetch account ") {
		t.Errorf("FetchAccount miss error = %q, want the %q context prefix",
			err.Error(), "fetch account ")
	}
	_, err = AccountByName(db, missingName)
	assertSentinel("AccountByName miss", err)
	// AccountByName wraps as `account %q: %w`, so the miss keeps the quoted
	// name in its context prefix.
	if want := fmt.Sprintf("account %q: ", missingName); !strings.HasPrefix(err.Error(), want) {
		t.Errorf("AccountByName miss error = %q, want the %q context prefix",
			err.Error(), want)
	}

	// The caller-side branch: AccountExists distinguishes a miss from a
	// failed query.
	exists, err := AccountExists(db, missingID)
	if err != nil {
		t.Fatalf("AccountExists: %v", err)
	}
	if exists {
		t.Error("AccountExists(missing) = true, want false")
	}

	// The contrast: Find on the same empty query returns no results and no
	// error — only Take and ID map a miss to the sentinel.
	found, err := driver.Model[Account](db).
		Where("name", comparator.EQ, missingName).
		Find()
	if err != nil {
		t.Fatalf("Find on empty query: %v", err)
	}
	if len(found) != 0 {
		t.Errorf("Find on empty query returned %d results, want 0", len(found))
	}

	// The hit path: the example helpers work on a vertex that exists.
	acct := Account{Name: "hit-" + missingName, Balance: 42}
	if err := driver.Create(db, &acct); err != nil {
		t.Fatalf("Create account: %v", err)
	}
	t.Cleanup(func() {
		// gremlingo v3.7.4 Iterate returns a channel, not an error.
		if err := <-db.G().V(acct.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop account %v: %v", acct.ID, err)
		}
	})

	byID, err := FetchAccount(db, acct.ID)
	if err != nil {
		t.Fatalf("FetchAccount hit: %v", err)
	}
	if byID.Balance != 42 {
		t.Errorf("FetchAccount hit Balance = %v, want 42", byID.Balance)
	}
	byName, err := AccountByName(db, acct.Name)
	if err != nil {
		t.Fatalf("AccountByName hit: %v", err)
	}
	if byName.ID != acct.ID {
		t.Errorf("AccountByName hit ID = %v, want %v", byName.ID, acct.ID)
	}
	exists, err = AccountExists(db, acct.ID)
	if err != nil {
		t.Fatalf("AccountExists hit: %v", err)
	}
	if !exists {
		t.Error("AccountExists(hit) = false, want true")
	}
}
