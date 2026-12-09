// Package edges holds the code examples for the Edges concept page. Every
// block shown on the site is embedded from this package, and the tests in
// this package run the examples against a live Gremlin server.
package edges

import (
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// --8<-- [start:edge-model]
// Person and Topic are the endpoint vertex models: the embedded
// gsmtypes.Vertex supplies the ID and timestamps, and the gremlin tags map
// the other fields to vertex properties.
type Person struct {
	gsmtypes.Vertex
	Name string `gremlin:"name"`
	Age  int    `gremlin:"age"`
}

type Topic struct {
	gsmtypes.Vertex
	Title string `gremlin:"title"`
}

// SubscribesTo is an edge model: embedding gsmtypes.Edge instead of
// gsmtypes.Vertex makes driver.Edge queries for this type traverse g.E()
// instead of g.V(), and its snake-cased name is the edge label
// "subscribes_to". Weight is an ordinary single-valued edge property.
type SubscribesTo struct {
	gsmtypes.Edge
	Weight float64 `gremlin:"weight"`
}

// --8<-- [end:edge-model]

// --8<-- [start:create-edge]
// CreateSubscription attaches a new edge between two existing vertices,
// passing the GSM endpoint structs: the driver reads each vertex's graph ID
// off the struct and the generated edge ID is written back to the edge.
func CreateSubscription(db *driver.GremlinDriver, person *Person, topic *Topic) (SubscribesTo, error) {
	sub := SubscribesTo{Weight: 1.5}
	if err := driver.CreateEdge(db, &sub, person, topic); err != nil {
		return SubscribesTo{}, err
	}
	return sub, nil
}

// CreateSubscriptionByID is the same call with raw vertex IDs: any non-nil
// value that is not a GSM vertex struct is treated as a vertex ID.
func CreateSubscriptionByID(db *driver.GremlinDriver, personID, topicID any) (SubscribesTo, error) {
	sub := SubscribesTo{Weight: 3.0}
	if err := driver.CreateEdge(db, &sub, personID, topicID); err != nil {
		return SubscribesTo{}, err
	}
	return sub, nil
}

// --8<-- [end:create-edge]

// --8<-- [start:save-edge-update]
// SaveSubscription stores sub with driver.SaveEdge, which branches on the
// edge ID: with no ID yet it creates a new edge between from and to; with
// the ID set it updates that edge's properties. The update path matches the
// edge by ID and label and never touches its endpoints — Gremlin cannot
// re-point an existing edge, so moving a subscription means deleting the
// edge and creating a new one. The from and to arguments are only read on
// the create path.
func SaveSubscription(db *driver.GremlinDriver, sub *SubscribesTo, from, to any) error {
	return driver.SaveEdge(db, sub, from, to)
}

// --8<-- [end:save-edge-update]

// --8<-- [start:from-to]
// FromSubscriptions returns the edges leaving a person: From starts the
// traversal at the vertex (g.V(id).OutE()) instead of scanning every edge,
// so it is also the fast way to list one vertex's edges. The vertex may be
// a GSM struct or a raw ID.
func FromSubscriptions(db *driver.GremlinDriver, person *Person) ([]SubscribesTo, error) {
	return driver.Edge[SubscribesTo](db).From(person).Find()
}

// ToSubscriptions returns the edges arriving at a topic; To is the mirror
// of From (g.V(id).InE()).
func ToSubscriptions(db *driver.GremlinDriver, topic *Topic) ([]SubscribesTo, error) {
	return driver.Edge[SubscribesTo](db).To(topic).Find()
}

// --8<-- [end:from-to]

// --8<-- [start:between-pair]
// SubscriptionBetween returns the single edge between a person and a topic:
// combining From with To matches edges leaving one vertex and arriving at
// the other. Take returns the first result, or the sentinel
// gsmtypes.ErrNotFound when the pair has no edge.
func SubscriptionBetween(db *driver.GremlinDriver, person *Person, topic *Topic) (SubscribesTo, error) {
	return driver.Edge[SubscribesTo](db).From(person).To(topic).Take()
}

// --8<-- [end:between-pair]

// --8<-- [start:delete-unsubscribe]
// Unsubscribe deletes the subscription between a person and a topic:
// Query.Delete drops every edge the query matches, and the From/To
// conditions scope it to the single edge between the pair.
func Unsubscribe(db *driver.GremlinDriver, person *Person, topic *Topic) error {
	return driver.Edge[SubscribesTo](db).From(person).To(topic).Delete()
}

// --8<-- [end:delete-unsubscribe]
