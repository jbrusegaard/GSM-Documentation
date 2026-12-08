// Package models holds the code examples for the Models & Tags concept page.
// Every block shown on the site is embedded from this package, and the tests
// in this package run the examples against a live Gremlin server.
package models

import (
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// --8<-- [start:basic-model]
// Person is a vertex model: the embedded gsmtypes.Vertex supplies the ID and
// timestamp fields, and the gremlin tags map the other fields to vertex
// properties.
type Person struct {
	gsmtypes.Vertex
	Name  string `gremlin:"name"`
	Email string `gremlin:"email"`
}

// --8<-- [end:basic-model]

// --8<-- [start:omitempty-model]
// Member adds an optional field to the basic model: a field tagged
// omitempty that still holds its zero value is left out of the stored
// vertex entirely.
type Member struct {
	gsmtypes.Vertex
	Name     string `gremlin:"name"`
	Email    string `gremlin:"email"`
	Nickname string `gremlin:"nickname,omitempty"`
}

// --8<-- [end:omitempty-model]

// --8<-- [start:custom-label]
// TopicMember stores its vertices under a custom label instead of the
// snake-cased struct name "topic_member".
type TopicMember struct {
	gsmtypes.Vertex
	Role string `gremlin:"role"`
}

// Label returns the label used for this model's vertices. A non-empty return
// value overrides the default; an empty one falls back to the snake-cased
// struct name.
func (TopicMember) Label() string { return "member" }

// --8<-- [end:custom-label]

// --8<-- [start:edge-tag]
// A gremlinEdge field declares a relationship instead of a property. The tag
// holds the edge label and an optional direction: "out" (the default), "in",
// or "both". Topic reaches the people subscribed to it over incoming
// "subscribes_to" edges.
type Topic struct {
	gsmtypes.Vertex
	Title string   `gremlin:"title"`
	Subs  []Person `gremlinEdge:"subscribes_to,in"`
}

// --8<-- [end:edge-tag]

// --8<-- [start:subtraversal-tag]
// A gremlinSubTraversal field is filled by a custom traversal that the query
// attaches under the tag name; the field is not stored as a property.
type Post struct {
	gsmtypes.Vertex
	Title        string `gremlin:"title"`
	CommentCount int    `gremlinSubTraversal:"comment_count"`
}

// --8<-- [end:subtraversal-tag]
