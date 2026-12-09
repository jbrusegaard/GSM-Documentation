// Package relations holds the code examples for the Relations & Preload
// concept page. Every block shown on the site is embedded from this package,
// and the tests in this package run the examples against a live Gremlin
// server.
package relations

import (
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// --8<-- [start:edge-tag]
// The gremlinEdge tag declares a relation to another GSM vertex struct: the
// tag value is the edge label, and an optional direction follows after a
// comma — "out" (the default), "in", or "both". Relation fields are not
// vertex properties: the driver skips them when writing a vertex, and only
// Preload fills them in.
type Person struct {
	gsmtypes.Vertex
	Name   string  `gremlin:"name"`
	Age    int     `gremlin:"age"`
	Topics []Topic `gremlinEdge:"subscribes_to"`
}

// Topic carries the same relation from the other side: Posts follows
// outgoing "contains" edges, and Subscribers walks the same "subscribes_to"
// label in the "in" direction to load the people subscribed to the topic.
type Topic struct {
	gsmtypes.Vertex
	Title       string   `gremlin:"title"`
	Posts       []Post   `gremlinEdge:"contains"`
	Subscribers []Person `gremlinEdge:"subscribes_to,in"`
}

// Post is a plain vertex model — the target of the "contains" relation.
type Post struct {
	gsmtypes.Vertex
	Title string `gremlin:"title"`
}

// SubscribesTo is the edge model behind the "subscribes_to" label the tags
// name — the same model the Edges page uses: its snake-cased name is the
// edge label, so edges created with it are the edges Preload walks.
type SubscribesTo struct {
	gsmtypes.Edge
	Weight float64 `gremlin:"weight"`
}

// --8<-- [end:edge-tag]

// --8<-- [start:preload-slice]
// PeopleWithTopics loads every person together with their subscribed topics.
// Preload takes Go struct field names, not gremlin property names, and adds
// the relation's subtraversal to the query; nothing is sent until a query is
// run. A person with no "subscribes_to" edges loads with an empty slice, not
// an error.
func PeopleWithTopics(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).Preload("Topics").Find()
}

// --8<-- [end:preload-slice]

// --8<-- [start:preload-nested]
// PeopleWithTopicsAndPosts uses a dot separated path to load relations of
// relations: intermediate levels are preloaded implicitly, and each loaded
// topic gets its own Posts slice. Each level of the path runs once per
// vertex at the level above, so deep paths on dense graphs do a lot of
// work — keep preloaded paths shallow and narrow.
func PeopleWithTopicsAndPosts(db *driver.GremlinDriver) ([]Person, error) {
	return driver.Model[Person](db).Preload("Topics.Posts").Find()
}

// --8<-- [end:preload-nested]

// --8<-- [start:preload-in-direction]
// TopicSubscribers loads a topic with the people subscribed to it: the
// gremlinEdge tag's "in" direction walks the "subscribes_to" edges arriving
// at the topic. Preload works with Find, Take, and ID alike.
func TopicSubscribers(db *driver.GremlinDriver, topicID any) (Topic, error) {
	return driver.Model[Topic](db).Preload("Subscribers").ID(topicID)
}

// --8<-- [end:preload-in-direction]

// --8<-- [start:preload-dedup]
// TopicsDeduped loads a person's topics with PreloadDedup, which removes
// duplicate related vertices from the loaded slice, deduplicated by vertex
// identity. It matters when a relationship can reach the same vertex through
// more than one edge — parallel edges, or a "both" direction tag. Dedup
// applies to the relationship at the end of each path, so
// PreloadDedup("Topics.Posts") deduplicates the Posts slice on each topic.
func TopicsDeduped(db *driver.GremlinDriver, personID any) (Person, error) {
	return driver.Model[Person](db).PreloadDedup("Topics").ID(personID)
}

// --8<-- [end:preload-dedup]
