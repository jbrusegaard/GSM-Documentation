// Package interfaces holds the code examples for the Interfaces &
// Extensibility concept page. Every block shown on the site is embedded from
// this package, and the tests in this package run the examples against a
// live Gremlin server.
package interfaces

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region pointer-embed
// The shape to avoid: a pointer-embedded vertex. The model still compiles
// and passes the driver's interface check, but the embedded ID and
// timestamps are dropped on both the write and the load path, and Create
// panics while the embedded pointer is nil. Embed gsmtypes.Vertex by value
// instead.
type PointerPerson struct {
	*gsmtypes.Vertex
	Name string `gremlin:"name"`
}

// #endregion pointer-embed

// #region custom-label-iface
// User stores its vertices under a custom label. Implementing
// gsmtypes.CustomLabelType — a single Label() string method — is all it
// takes: a non-empty Label() return wins over the snake-cased struct name.
type User struct {
	gsmtypes.Vertex
	Name string `gremlin:"name"`
}

// Label returns the label for this model's vertices.
func (User) Label() string { return "user" }

// #endregion custom-label-iface

// #region serializer-type
// Attributes is persisted as a JSON string: Gremlin property values must be
// primitives, so the type implements gsmtypes.SerializerType to convert
// itself before it is written, and gsmtypes.DeserializerType to convert the
// stored value back when results are loaded.
type Attributes map[string]string

// SerializeGremlinValue renders the map as JSON. A value receiver works —
// serialization only reads the value.
func (a Attributes) SerializeGremlinValue() (string, error) {
	encoded, err := json.Marshal(a)
	if err != nil {
		return "", fmt.Errorf("marshal attributes: %w", err)
	}
	return string(encoded), nil
}

// DeserializeGremlinValue parses the stored JSON back into the field. It
// must use a pointer receiver: the driver calls it through a pointer so it
// can populate the value.
func (a *Attributes) DeserializeGremlinValue(value any) error {
	encoded, ok := value.(string)
	if !ok {
		return fmt.Errorf("attributes: expected string, got %T", value)
	}
	if err := json.Unmarshal([]byte(encoded), a); err != nil {
		return fmt.Errorf("unmarshal attributes: %w", err)
	}
	return nil
}

// #endregion serializer-type

// #region serializer-roundtrip
// Server carries the serialized field, and RoundTripServer runs the whole
// cycle: create stores the JSON string, and loading the vertex by ID hands
// the stored value back to DeserializeGremlinValue.
type Server struct {
	gsmtypes.Vertex
	Name       string     `gremlin:"name"`
	Attributes Attributes `gremlin:"attributes"`
}

// RoundTripServer creates a server with serialized attributes and reads it
// back by ID.
func RoundTripServer(db *driver.GremlinDriver) (Server, error) {
	server := Server{
		Name:       "web-1",
		Attributes: Attributes{"env": "prod"},
	}
	if err := driver.Create(db, &server); err != nil {
		return Server{}, fmt.Errorf("create server: %w", err)
	}
	loaded, err := driver.Model[Server](db).ID(server.ID)
	if err != nil {
		return Server{}, fmt.Errorf("load server: %w", err)
	}
	return loaded, nil
}

// #endregion serializer-roundtrip

// #region lastmodified-iface
// Post renames the automatically tracked last-modified property from
// "last_modified" to "updated_at", and redirects the driver's timestamp
// into the custom field.
type Post struct {
	gsmtypes.Vertex
	Title     string    `gremlin:"title"`
	UpdatedAt time.Time `gremlin:"updated_at"`
}

// LastModifiedProperty renames the tracked property; returning an empty
// string would disable last-modified tracking entirely.
func (p *Post) LastModifiedProperty() string { return "updated_at" }

// SetVertexLastModified routes the driver's stamp into the custom field,
// leaving the embedded LastModified zero — and a zero last_modified field
// that is not the tracked property is skipped on writes.
func (p *Post) SetVertexLastModified(ts time.Time) { p.UpdatedAt = ts }

// #endregion lastmodified-iface

// #region unmapped-iface
// Topic captures every stored property that no mapped field claims: after
// loading, the driver hands the leftovers to SetUnmappedProperties.
type Topic struct {
	gsmtypes.Vertex
	Title string `gremlin:"title"`

	unmapped map[string]any
}

// SetUnmappedProperties keeps the properties that matched no mapped field.
// A pointer receiver is what makes the collected properties stick.
func (t *Topic) SetUnmappedProperties(properties map[string]any) {
	t.unmapped = properties
}

// #endregion unmapped-iface
