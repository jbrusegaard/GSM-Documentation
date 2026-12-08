// Package gettingstarted holds the code examples for the Getting Started
// guide. Every block shown on the site is embedded from this package, and
// the tests in this package run the examples against a live Gremlin server.
package gettingstarted

import (
	"fmt"

	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// --8<-- [start:model]
// Person is a vertex model: the embedded gsmtypes.Vertex supplies the ID and
// timestamp fields, and the gremlin tags map the other fields to vertex
// properties.
type Person struct {
	gsmtypes.Vertex
	Name  string `gremlin:"name"`
	Age   int    `gremlin:"age"`
	Email string `gremlin:"email"`
}

// --8<-- [end:model]

// --8<-- [start:connect]
// Connect opens a driver against the local Gremlin server.
func Connect() (*driver.GremlinDriver, error) {
	return driver.Open("ws://localhost:8182")
}

// --8<-- [end:connect]

// --8<-- [start:create-person]
// CreatePerson stores a new Person vertex and returns it with its ID set.
func CreatePerson(db *driver.GremlinDriver) (*Person, error) {
	alice := Person{
		Name:  "alice",
		Age:   28,
		Email: "alice@example.com",
	}
	if err := driver.Create(db, &alice); err != nil {
		return nil, fmt.Errorf("create person: %w", err)
	}
	return &alice, nil
}

// --8<-- [end:create-person]

// --8<-- [start:find-person]
// FindPersonByEmail looks up a single person by their email address.
func FindPersonByEmail(db *driver.GremlinDriver) (*Person, error) {
	found, err := driver.Model[Person](db).
		Where("email", comparator.EQ, "alice@example.com").
		Take()
	if err != nil {
		return nil, fmt.Errorf("find person by email: %w", err)
	}
	return &found, nil
}

// --8<-- [end:find-person]

// --8<-- [start:list-people]
// ListPeopleOver18 returns every person aged 18 or older, ordered by name.
func ListPeopleOver18(db *driver.GremlinDriver) ([]Person, error) {
	people, err := driver.Model[Person](db).
		Where("age", comparator.GTE, 18).
		OrderBy("name", driver.Asc).
		Find()
	if err != nil {
		return nil, fmt.Errorf("list people over 18: %w", err)
	}
	return people, nil
}

// --8<-- [end:list-people]
