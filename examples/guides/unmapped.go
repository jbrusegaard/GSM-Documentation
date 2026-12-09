package guides

import (
	"fmt"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region deployment-model
// Deployment captures every stored property that no mapped field claims:
// after loading, the driver hands the leftovers to
// SetUnmappedProperties. The pointer receiver is what makes the collected
// properties stick — the driver collects into the pointer it loaded.
type Deployment struct {
	gsmtypes.Vertex
	Name string `gremlin:"name"`

	unmapped map[string]any
}

// SetUnmappedProperties stores the properties that matched no mapped
// field. The driver passes a fresh map on every load.
func (d *Deployment) SetUnmappedProperties(properties map[string]any) {
	d.unmapped = properties
}

// UnmappedProperties returns the captured leftovers from the last load.
func (d Deployment) UnmappedProperties() map[string]any { return d.unmapped }

// #endregion deployment-model

// #region track-deployment
// TrackDeployment creates a deployment through the model, adds a "region"
// property with raw Gremlin — outside the struct's field set — and loads
// the vertex back through the model. The loaded Deployment carries
// region=eu-west-1 in its unmapped properties, along with the vertex's
// label key; the mapped fields (id, name, created_at, last_modified) are
// not among the leftovers.
func TrackDeployment(db *driver.GremlinDriver, name string) (Deployment, error) {
	deployment := Deployment{Name: name}
	if err := driver.Create(db, &deployment); err != nil {
		return Deployment{}, fmt.Errorf("create deployment: %w", err)
	}
	// gremlingo v3.7.4 Iterate returns a channel, not an error.
	if err := <-db.G().V(deployment.ID).Property("region", "eu-west-1").Iterate(); err != nil {
		return Deployment{}, fmt.Errorf("add raw property: %w", err)
	}
	loaded, err := driver.Model[Deployment](db).ID(deployment.ID)
	if err != nil {
		return Deployment{}, fmt.Errorf("load deployment: %w", err)
	}
	return loaded, nil
}

// #endregion track-deployment
