// Package queries holds the code examples for the Queries concept page.
// Every block shown on the site is embedded from this package, and the tests
// in this package run the examples against a live Gremlin server.
package queries

import (
	gremlingo "github.com/apache/tinkerpop/gremlin-go/v3/driver"
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region models
// Person is the vertex model the examples query: the embedded
// gsmtypes.Vertex supplies the ID and timestamps, and the gremlin tags map
// the other fields to vertex properties.
type Person struct {
	gsmtypes.Vertex
	Name string `gremlin:"name"`
	Age  int    `gremlin:"age"`
}

// Topic is a second vertex model, used by the sub-traversal example.
type Topic struct {
	gsmtypes.Vertex
	Title string `gremlin:"title"`
}

// SubscribesTo is an edge model: embedding gsmtypes.Edge instead of
// gsmtypes.Vertex makes queries for this type traverse g.E() instead of
// g.V(), and its snake-cased name is the edge label "subscribes_to".
type SubscribesTo struct {
	gsmtypes.Edge
	Weight float64 `gremlin:"weight"`
}

// #endregion models

// #region where-eq
// FindByName returns the single person whose name matches exactly. Where
// takes a gremlin property name, a comparator operator, and a value.
func FindByName(db *driver.GremlinDriver, name string) (Person, error) {
	return driver.Model[Person](db).
		Where("name", comparator.EQ, name).
		Take()
}

// #endregion where-eq

// #region where-chain
// AdultsNamed returns the people matching every condition — chained Where
// calls are combined with AND.
func AdultsNamed(db *driver.GremlinDriver, name string, minAge int) ([]Person, error) {
	return driver.Model[Person](db).
		Where("name", comparator.EQ, name).
		Where("age", comparator.GTE, minAge).
		Find()
}

// #endregion where-chain

// #region where-traversal
// PeopleBetweenAge filters with a raw Gremlin step instead of a comparator:
// WhereTraversal attaches any anonymous traversal to the query, here a
// has(age, between) step that restricts the age to a range.
func PeopleBetweenAge(db *driver.GremlinDriver, low, high int) ([]Person, error) {
	return driver.Model[Person](db).
		WhereTraversal(gremlingo.T__.Has("age", gremlingo.P.Between(low, high))).
		Find()
}

// #endregion where-traversal

// #region select
// ListNames fetches only each person's ID and name. Select replaces the
// model's default fetch list; the vertex ID is always included, and fields
// that are not fetched stay at their zero values.
func ListNames(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).
		Select("name").
		Find()
}

// #endregion select

// #region labels
// PeopleUnderLabel lists vertices under an explicit label. Labels replaces
// the model's default label and accepts several labels, so one query can
// read vertices stored under different labels at once.
func PeopleUnderLabel(db *driver.GremlinDriver, labels ...string) ([]Person, error) {
	return driver.Model[Person](db).
		Labels(labels...).
		Find()
}

// #endregion labels

// #region dedup
// UniquePeople starts the traversal at the given graph IDs and collapses
// repeated results, so each vertex appears once even if its ID was passed
// more than once.
func UniquePeople(db *driver.GremlinDriver, ids ...any) ([]Person, error) {
	return driver.Model[Person](db).
		IDs(ids...).
		Dedup().
		Find()
}

// #endregion dedup

// #region limit
// Youngest returns the n youngest people: OrderBy fixes the order, and
// Limit caps how many results come back.
func Youngest(db *driver.GremlinDriver, n int) ([]Person, error) {
	return driver.Model[Person](db).
		OrderBy("age", driver.Asc).
		Limit(n).
		Find()
}

// #endregion limit

// #region offset-range
// Page returns one page of people sorted by age: Offset skips the first
// "offset" results and Limit takes at most "size" more.
func Page(db *driver.GremlinDriver, offset, size int) ([]Person, error) {
	return driver.Model[Person](db).
		OrderBy("age", driver.Asc).
		Offset(offset).
		Limit(size).
		Find()
}

// MiddleAges returns the people at result positions 1 and 2 of the
// age-sorted list. Range bounds are inclusive of the lower bound and
// exclusive of the upper bound. Range is ignored when Offset was set
// first: the driver logs a warning and drops the range.
func MiddleAges(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).
		OrderBy("age", driver.Asc).
		Range(1, 3).
		Find()
}

// #endregion offset-range

// #region order-by
// ByAgeDesc lists people oldest first. OrderBy takes a gremlin property
// name and driver.Asc or driver.Desc; a second OrderBy call replaces the
// first and logs a warning.
func ByAgeDesc(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).
		OrderBy("age", driver.Desc).
		Find()
}

// #endregion order-by

// #region find-take-count
// ListPeople returns every matching person.
func ListPeople(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).Find()
}

// FirstPerson returns the first person of the name-sorted result — Take
// returns the first result the traversal produces, and the sentinel
// gsmtypes.ErrNotFound when there is none.
func FirstPerson(db *driver.GremlinDriver) (Person, error) {
	return driver.Model[Person](db).
		OrderBy("name", driver.Asc).
		Take()
}

// CountPeople returns the number of matching vertices.
func CountPeople(db *driver.GremlinDriver) (int, error) {
	return driver.Model[Person](db).Count()
}

// #endregion find-take-count

// #region id-lookup
// PersonByID loads one vertex by its graph ID: the traversal starts at that
// ID instead of scanning the label by a property. A miss returns the
// sentinel gsmtypes.ErrNotFound.
func PersonByID(db *driver.GremlinDriver, id any) (Person, error) {
	return driver.Model[Person](db).ID(id)
}

// #endregion id-lookup

// #region ids-filter
// PeopleWithIDs narrows the query to the given graph IDs: the traversal
// starts at exactly those vertices instead of scanning the label. IDs
// accumulates across calls.
func PeopleWithIDs(db *driver.GremlinDriver, ids ...any) ([]Person, error) {
	return driver.Model[Person](db).IDs(ids...).Find()
}

// #endregion ids-filter

// #region sub-traversal
// PersonWithTopics reads the same "person" vertices as Person, plus a
// TopicCount field that a query fills with a traversal of its own. The
// gremlinSubTraversal tag names the traversal; the field is never stored
// as a property.
type PersonWithTopics struct {
	gsmtypes.Vertex
	Name       string `gremlin:"name"`
	TopicCount int    `gremlinSubTraversal:"topic_count"`
}

// Label reads the vertices Person writes.
func (PersonWithTopics) Label() string { return "person" }

// CountSubscribedTopics loads each person with the number of topics they
// subscribe to. AddSubTraversal attaches the traversal to the query under
// the tag name, and it runs once per result row.
func CountSubscribedTopics(db *driver.GremlinDriver) ([]PersonWithTopics, error) {
	return driver.Model[PersonWithTopics](db).
		AddSubTraversal("topic_count", gremlingo.T__.Out("subscribes_to").Count()).
		Find()
}

// #endregion sub-traversal

// #region scopes
// adultOnly is a scope: it receives the query, applies steps, and returns
// the query so scopes compose.
func adultOnly(q *driver.Query[Person]) *driver.Query[Person] {
	return q.Where("age", comparator.GTE, 18)
}

// olderThan returns a parameterized scope.
func olderThan(age int) driver.QueryScope[Person] {
	return func(q *driver.Query[Person]) *driver.Query[Person] {
		return q.Where("age", comparator.LT, age)
	}
}

// AdultsUnder applies both scopes to the query, in order.
func AdultsUnder(db *driver.GremlinDriver, maxAge int) ([]Person, error) {
	return driver.Model[Person](db).
		Scopes(adultOnly, olderThan(maxAge)).
		Find()
}

// #endregion scopes

// #region age-view
// PersonAgeView reads the same "person" vertices as Person with Age typed
// as a string: the stored integer loads as its decimal text ("28"), never
// as Go's rune conversion.
type PersonAgeView struct {
	gsmtypes.Vertex
	Name string `gremlin:"name"`
	Age  string `gremlin:"age"`
}

// Label reads the vertices Person writes.
func (PersonAgeView) Label() string { return "person" }

// AgeViews loads every person with their age as a string.
func AgeViews(db *driver.GremlinDriver) ([]PersonAgeView, error) {
	return driver.Model[PersonAgeView](db).Find()
}

// #endregion age-view
