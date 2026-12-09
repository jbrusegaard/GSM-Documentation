package guides

import (
	"errors"
	"fmt"

	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region account-model
// Account is the vertex model the error-handling examples query. With no
// Label method its label is the snake-cased struct name "account".
type Account struct {
	gsmtypes.Vertex
	Name    string  `gremlin:"name"`
	Balance float64 `gremlin:"balance"`
}

// #endregion account-model

// #region fetch-account
// FetchAccount loads one account by ID and returns a wrapped error on
// failure. A miss arrives as the gsmtypes.ErrNotFound sentinel; the %w wrap
// keeps it matchable, so callers can branch on errors.Is while the error
// still carries the call-site context.
func FetchAccount(db *driver.GremlinDriver, id any) (Account, error) {
	found, err := driver.Model[Account](db).ID(id)
	if err != nil {
		return Account{}, fmt.Errorf("fetch account %v: %w", id, err)
	}
	return found, nil
}

// #endregion fetch-account

// #region take-account
// AccountByName is the same pattern on the Take path: a query that matches
// nothing comes back as the same sentinel, and the %w wrap keeps it
// matchable through errors.Is.
func AccountByName(db *driver.GremlinDriver, name string) (Account, error) {
	found, err := driver.Model[Account](db).
		Where("name", comparator.EQ, name).
		Take()
	if err != nil {
		return Account{}, fmt.Errorf("account %q: %w", name, err)
	}
	return found, nil
}

// #endregion take-account

// #region exists-check
// AccountExists is the caller side of the pattern: match the sentinel with
// errors.Is so "not there" is an answer, while any other failure is
// returned as-is.
func AccountExists(db *driver.GremlinDriver, id any) (bool, error) {
	_, err := driver.Model[Account](db).ID(id)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, gsmtypes.ErrNotFound):
		return false, nil
	default:
		return false, err
	}
}

// #endregion exists-check
