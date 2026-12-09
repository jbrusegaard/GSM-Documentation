// Package writes holds the code examples for the Writes concept page. Every
// block shown on the site is embedded from this package, and the tests in
// this package run the examples against a live Gremlin server.
package writes

import (
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// --8<-- [start:create]
// Person is the model the examples write: the embedded gsmtypes.Vertex
// supplies the ID and timestamps, and the gremlin tags map the other fields
// to vertex properties.
type Person struct {
	gsmtypes.Vertex
	Name string   `gremlin:"name"`
	Age  int      `gremlin:"age"`
	Tags []string `gremlin:"tags"`
}

// CreatePerson stores a new person and returns it with the graph ID the
// server assigned. Create always adds a new vertex; it never updates.
func CreatePerson(db *driver.GremlinDriver, name string, age int, tags []string) (Person, error) {
	p := Person{Name: name, Age: age, Tags: tags}
	if err := driver.Create(db, &p); err != nil {
		return Person{}, err
	}
	return p, nil
}

// --8<-- [end:create]

// Label stores this package's people under their own label so the live tests
// can run against a shared server without colliding with the example pages
// that use the default "person" label.
func (Person) Label() string { return "writes_person" }

// --8<-- [start:save-create-vs-update]
// SavePerson stores p with driver.Save, which branches on the graph ID: with
// no ID yet it creates a new vertex and assigns one; with the ID set it
// updates that vertex in place, writing every mapped field.
func SavePerson(db *driver.GremlinDriver, p *Person) error {
	return driver.Save(db, p)
}

// --8<-- [end:save-create-vs-update]

// --8<-- [start:update-single]
// GrowOlder bumps the age of everyone named name. Update writes one property
// on every vertex the query matches and leaves the other properties alone.
func GrowOlder(db *driver.GremlinDriver, name string, age int) error {
	return driver.Model[Person](db).
		Where("name", comparator.EQ, name).
		Update("age", age)
}

// --8<-- [end:update-single]

// --8<-- [start:updates-map]
// EditPerson applies several properties in one traversal. Keys must match the
// gremlin tags on the model, and the whole update is validated before
// anything is written — one bad key rejects the update entirely.
func EditPerson(db *driver.GremlinDriver, name string, properties map[string]any) error {
	return driver.Model[Person](db).
		Where("name", comparator.EQ, name).
		Updates(properties)
}

// --8<-- [end:updates-map]

// --8<-- [start:remove-property]
// DropTags removes the tags property — the key and all its values — from
// everyone named name.
func DropTags(db *driver.GremlinDriver, name string) error {
	return driver.Model[Person](db).
		Where("name", comparator.EQ, name).
		RemoveProperty("tags")
}

// --8<-- [end:remove-property]

// --8<-- [start:remove-properties]
// DropAgeAndTags removes both properties from everyone named name in a single
// traversal.
func DropAgeAndTags(db *driver.GremlinDriver, name string) error {
	return driver.Model[Person](db).
		Where("name", comparator.EQ, name).
		RemoveProperties("age", "tags")
}

// --8<-- [end:remove-properties]

// --8<-- [start:delete]
// DeletePeople deletes every person whose name is one of names. Delete drops
// everything the query matches — with no conditions on the query, that would
// be the whole label.
func DeletePeople(db *driver.GremlinDriver, names ...string) error {
	return driver.Model[Person](db).
		Where("name", comparator.IN, names).
		Delete()
}

// --8<-- [end:delete]
