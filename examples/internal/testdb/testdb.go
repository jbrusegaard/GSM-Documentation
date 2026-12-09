// Package testdb opens live Gremlin connections for the docs examples'
// integration tests. Tests stay off unless a server is explicitly requested.
package testdb

import (
	"os"
	"testing"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
)

const (
	liveEnvVar  = "GSM_LIVE"
	urlEnvVar   = "GSM_TEST_URL"
	defaultTest = "ws://localhost:8182"
)

// OpenTestDB opens a driver against the live Gremlin server used by the docs
// examples. It skips the calling test unless GSM_LIVE=1, and takes the server
// URL from GSM_TEST_URL (default ws://localhost:8182). The driver is closed
// automatically when the test finishes.
func OpenTestDB(t *testing.T) *driver.GremlinDriver {
	t.Helper()
	if os.Getenv(liveEnvVar) != "1" {
		t.Skip("set GSM_LIVE=1 and docker compose up -d")
	}
	url := os.Getenv(urlEnvVar)
	if url == "" {
		url = defaultTest
	}
	db, err := driver.Open(url, driver.Config{Driver: driver.Gremlin})
	if err != nil {
		t.Fatalf("open gremlin driver at %s: %v", url, err)
	}
	t.Cleanup(db.Close)
	return db
}
