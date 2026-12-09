// Package gremling2gsm holds the code examples for the Gremlin-to-GSM
// conversion guide. Every block shown on the site is embedded from this
// package, and the tests in this package run the patterns against a live
// Gremlin server: the raw Gremlin traversal and the GSM chain run against
// the same seeded data and the test asserts they return the same results.
package gremling2gsm

import (
	gremlingo "github.com/apache/tinkerpop/gremlin-go/v3/driver"
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region models
// The patterns share one small domain: people, topics, and subscribes_to
// edges between them. Person carries a name, an email, and an age; with no
// Label method, the snake-cased struct name "person" is its label. The
// gremlinEdge-tagged Topics field declares the subscribes_to relation used
// by pattern 8 — relation fields are not vertex properties, so they are
// never stored and only Preload fills them.
type Person struct {
	gsmtypes.Vertex
	Name   string  `gremlin:"name"`
	Email  string  `gremlin:"email"`
	Age    int     `gremlin:"age"`
	Topics []Topic `gremlinEdge:"subscribes_to"`
}

// Topic is the other vertex model: its label is "topic".
type Topic struct {
	gsmtypes.Vertex
	Title string `gremlin:"title"`
}

// SubscribesTo is the edge model: its snake-cased name is the edge label
// "subscribes_to", and Weight is an ordinary single-valued edge property.
type SubscribesTo struct {
	gsmtypes.Edge
	Weight float64 `gremlin:"weight"`
}

// #endregion models

// #region pattern-label-scan
// AllPeople returns every person: driver.Model[Person] scopes the query to
// the model's label — "person" — and starts it at g.V().
func AllPeople(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).Find()
}

// #endregion pattern-label-scan

// #region pattern-equality
// PersonByEmail returns the single person with the given email: Where adds
// a property condition, and Take returns the first result.
func PersonByEmail(db *driver.GremlinDriver, email string) (Person, error) {
	return driver.Model[Person](db).
		Where("email", comparator.EQ, email).
		Take()
}

// #endregion pattern-equality

// #region pattern-comparators
// OlderThanAge returns the people whose age is greater than minAge.
func OlderThanAge(db *driver.GremlinDriver, minAge int) ([]Person, error) {
	return driver.Model[Person](db).
		Where("age", comparator.GT, minAge).
		Find()
}

// NamedEither returns the people whose name is one of the given values.
func NamedEither(db *driver.GremlinDriver, names []string) ([]Person, error) {
	return driver.Model[Person](db).
		Where("name", comparator.IN, names).
		Find()
}

// NamedWith returns the people whose name contains the given text.
func NamedWith(db *driver.GremlinDriver, text string) ([]Person, error) {
	return driver.Model[Person](db).
		Where("name", comparator.CONTAINS, text).
		Find()
}

// #endregion pattern-comparators

// #region pattern-range
// FirstTwo returns the first two people by name: OrderBy fixes the order
// and Range slices the result — the lower bound inclusive, the upper bound
// exclusive.
func FirstTwo(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).
		OrderBy("name", driver.Asc).
		Range(0, 2).
		Find()
}

// #endregion pattern-range

// #region pattern-order
// PeopleByName returns every person ordered by name, ascending.
func PeopleByName(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).
		OrderBy("name", driver.Asc).
		Find()
}

// #endregion pattern-order

// #region pattern-count
// PersonCount returns the number of people.
func PersonCount(db *driver.GremlinDriver) (int, error) {
	return driver.Model[Person](db).Count()
}

// #endregion pattern-count

// #region pattern-create-edge
// Subscribe attaches a subscribes_to edge between two existing vertices
// with driver.CreateEdge, and the generated edge ID is written back to the
// edge struct.
func Subscribe(db *driver.GremlinDriver, person *Person, topic *Topic, weight float64) (SubscribesTo, error) {
	sub := SubscribesTo{Weight: weight}
	if err := driver.CreateEdge(db, &sub, person, topic); err != nil {
		return SubscribesTo{}, err
	}
	return sub, nil
}

// #endregion pattern-create-edge

// #region pattern-preload
// AliceTopics loads the person named alice together with the topics she
// subscribes to. The Topics relation is declared with the gremlinEdge tag;
// Preload fills it by walking the subscribes_to edges — loading the topic
// models themselves, which is GSM's answer to a raw out().values("title")
// walk.
func AliceTopics(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).
		Where("name", comparator.EQ, "alice").
		Preload("Topics").
		Find()
}

// #endregion pattern-preload

// #region pattern-sub-traversal
// PersonSubCount is the person shape plus a sub-traversal field: the
// gremlinSubTraversal tag names the traversal that fills SubscribedCount,
// and the field is never stored as a property.
type PersonSubCount struct {
	gsmtypes.Vertex
	Name            string `gremlin:"name"`
	SubscribedCount int    `gremlinSubTraversal:"subscribed_count"`
}

// Label reads the vertices Person writes.
func (PersonSubCount) Label() string { return "person" }

// SubCountPerPerson attaches a sub-traversal — here the number of
// subscribes_to edges — to the query under the tag's name; it runs once
// per result row.
func SubCountPerPerson(db *driver.GremlinDriver) ([]PersonSubCount, error) {
	return driver.Model[PersonSubCount](db).
		AddSubTraversal("subscribed_count", gremlingo.T__.Out("subscribes_to").Count()).
		Find()
}

// #endregion pattern-sub-traversal

// #region pattern-delete
// DropPersonByName deletes the people whose name matches: Delete drops
// every element the query matches, so the Where is the blast radius.
func DropPersonByName(db *driver.GremlinDriver, name string) error {
	return driver.Model[Person](db).
		Where("name", comparator.EQ, name).
		Delete()
}

// #endregion pattern-delete

// #region raw-toolkit
// SubscribersOf starts a typed query somewhere other than V(): PreQuery
// replaces the query's default start with the topic's incoming
// subscribes_to edges, and the query still applies its label filter and
// loads Person structs.
func SubscribersOf(db *driver.GremlinDriver, topicID any) ([]Person, error) {
	return driver.Model[Person](db).
		PreQuery(db.G().V(topicID).In("subscribes_to")).
		Find()
}

// TopicTitlesOf runs a plain gremlingo traversal on the driver's traversal
// source: db.G() is the escape hatch for one-off traversals — the results
// are raw gremlingo results, with no struct loading and no hooks.
func TopicTitlesOf(db *driver.GremlinDriver, personID any) ([]string, error) {
	results, err := db.G().V(personID).Out("subscribes_to").Values("title").ToList()
	if err != nil {
		return nil, err
	}
	titles := make([]string, 0, len(results))
	for _, r := range results {
		titles = append(titles, r.GetString())
	}
	return titles, nil
}

// AdultsWhereTraversal keeps the query typed but attaches a raw Gremlin
// step: WhereTraversal appends any anonymous traversal as a where condition.
func AdultsWhereTraversal(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).
		WhereTraversal(gremlingo.T__.Has("age", gremlingo.P.Gte(18))).
		Find()
}

// AllPeopleRaw is an untyped read of a whole label: db.Label starts a
// RawQuery — element-level results, no model at all.
func AllPeopleRaw(db *driver.GremlinDriver) ([]*gremlingo.Result, error) {
	return db.Label("person").ToList()
}

// #endregion raw-toolkit
