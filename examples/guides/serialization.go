// Package guides holds the code examples for the guide pages. Every Go
// block shown on the site is embedded from this package, and the tests in
// guides_test.go run the examples against a live Gremlin server.
package guides

import (
	"encoding/json"
	"fmt"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region attributes
// A vertex property holds one serializable value, so a map field implements
// gsmtypes.SerializerType to choose its stored form — a JSON string here —
// and gsmtypes.DeserializerType to convert the stored value back when
// results load.
type Attributes map[string]string

// SerializeGremlinValue renders the map as JSON. Serialization only reads
// the value, so a value receiver is enough.
func (a Attributes) SerializeGremlinValue() (string, error) {
	encoded, err := json.Marshal(a)
	if err != nil {
		return "", fmt.Errorf("marshal attributes: %w", err)
	}
	return string(encoded), nil
}

// DeserializeGremlinValue parses the stored JSON back into the field. The
// driver invokes it through a pointer so the implementation can populate
// the value, so the receiver must be a pointer.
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

// #endregion attributes

// #region service-model
// Service stores its custom properties in a serialized Attributes field.
// The embedded gsmtypes.Vertex supplies the ID and timestamps, and the
// default label is the snake-cased struct name, "service".
type Service struct {
	gsmtypes.Vertex
	Name       string     `gremlin:"name"`
	Attributes Attributes `gremlin:"attributes"`
}

// #endregion service-model

// #region roundtrip
// RoundTripService creates a service whose attributes hold env=prod — the
// driver writes the field as the JSON string {"env":"prod"} — then loads
// the vertex back by ID, and the loaded Attributes field is a real map
// again.
func RoundTripService(db *driver.GremlinDriver) (Service, error) {
	service := Service{
		Name:       "search-1",
		Attributes: Attributes{"env": "prod"},
	}
	if err := driver.Create(db, &service); err != nil {
		return Service{}, fmt.Errorf("create service: %w", err)
	}
	loaded, err := driver.Model[Service](db).ID(service.ID)
	if err != nil {
		return Service{}, fmt.Errorf("load service: %w", err)
	}
	return loaded, nil
}

// #endregion roundtrip
