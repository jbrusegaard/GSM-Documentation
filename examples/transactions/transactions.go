// Package transactions holds the code examples for the Transactions & Hooks
// concept page. Every block shown on the site is embedded from this package,
// and the tests in this package run the examples against a live Gremlin
// server.
package transactions

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// --8<-- [start:person-model]
// Person is the model the examples use. The embedded gsmtypes.Vertex
// supplies the ID and timestamps, and the gremlin-tagged fields map to
// vertex properties. Slug is a derived field the BeforeCreate hook fills and
// the graph stores; DisplayName has no gremlin tag — the driver never writes
// an untagged field — so the AfterFind hook can use it for loaded-only
// state.
type Person struct {
	gsmtypes.Vertex
	Name        string `gremlin:"name"`
	Slug        string `gremlin:"slug"`
	DisplayName string
}

// Topic and SubscribesTo carry the Relations page's "subscribes_to" domain:
// SubscribesTo is the same weighted edge model, and Topic is reduced to the
// fields the transaction example needs — the transaction links a person to
// the "graphs" topic with a weighted "subscribes_to" edge.
type Topic struct {
	gsmtypes.Vertex
	Title string `gremlin:"title"`
}

type SubscribesTo struct {
	gsmtypes.Edge
	Weight float64 `gremlin:"weight"`
}

// --8<-- [end:person-model]

// --8<-- [start:transaction-commit]
// Subscribe creates the person, the topic, and the "subscribes_to" edge in
// one transaction: all three writes become visible together, or not at all.
// The callback's tx driver works with the package-level functions unchanged;
// returning nil commits everything the callback wrote.
func Subscribe(
	db *driver.GremlinDriver, name, title string, weight float64,
) (Person, Topic, SubscribesTo, error) {
	var person Person
	var topic Topic
	var sub SubscribesTo
	err := db.Transaction(func(tx *driver.GremlinDriver) error {
		person = Person{Name: name}
		if err := driver.Create(tx, &person); err != nil {
			return err
		}
		topic = Topic{Title: title}
		if err := driver.Create(tx, &topic); err != nil {
			return err
		}
		sub = SubscribesTo{Weight: weight}
		if err := driver.CreateEdge(tx, &sub, &person, &topic); err != nil {
			return err
		}
		return nil
	})
	return person, topic, sub, err
}

// --8<-- [end:transaction-commit]

// --8<-- [start:transaction-rollback]
// CreateThenFail creates a person and then fails the unit of work: the
// callback returns an error after the create already ran inside the
// transaction, and the driver rolls the whole thing back. The returned
// person still carries the ID the transaction assigned — but no vertex
// exists in the graph.
func CreateThenFail(db *driver.GremlinDriver, name string) (Person, error) {
	var person Person
	err := db.Transaction(func(tx *driver.GremlinDriver) error {
		person = Person{Name: name}
		if err := driver.Create(tx, &person); err != nil {
			return err
		}
		return errors.New("unit of work failed after the create")
	})
	return person, err
}

// --8<-- [end:transaction-rollback]

// --8<-- [start:manual-begin-commit]
// RenamePerson uses the manual form: Begin returns a second driver bound to
// the transaction, reads and writes go through that driver, and Commit makes
// the change durable. On any failure the caller rolls back explicitly —
// Transaction does this bookkeeping for you; Begin/Commit is for workflows
// that span several calls.
func RenamePerson(db *driver.GremlinDriver, id any, name string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	person, err := driver.Model[Person](tx).ID(id)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	person.Name = name
	if err := driver.Save(tx, &person); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// --8<-- [end:manual-begin-commit]

// --8<-- [start:hook-before-create]
// BeforeCreate runs after the driver stamps the timestamps but before it
// serializes the struct: returning an error aborts the create — nothing is
// sent — and fields the hook sets are stored with the vertex.
func (p *Person) BeforeCreate(db *driver.GremlinDriver) error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("person: name is required")
	}
	p.Slug = strings.ToLower(strings.TrimSpace(p.Name))
	return nil
}

// --8<-- [end:hook-before-create]

// --8<-- [start:hook-after-find]
// AfterFind runs on every loaded row, after the result is unloaded into the
// struct: Find calls it per result, and Take and ID call it for the single
// row they return. It is where loaded-only state gets derived.
func (p *Person) AfterFind(db *driver.GremlinDriver) error {
	p.DisplayName = fmt.Sprintf("%s (%s)", p.Name, p.Slug)
	return nil
}

// --8<-- [end:hook-after-find]
