package guides

import (
	"fmt"

	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region product-model
// CatalogItem is stored under the custom label "product": a non-empty
// Label() return wins over the snake-cased struct name, which would be
// "catalog_item".
type CatalogItem struct {
	gsmtypes.Vertex
	Name  string  `gremlin:"name"`
	Price float64 `gremlin:"price"`
}

// Label returns the label this model's vertices are stored and queried
// under. A value receiver works: the driver checks the pointer method set.
func (CatalogItem) Label() string { return "product" }

// #endregion product-model

// #region product-usage
// AddProduct stores a new catalog item and returns it with the
// server-assigned graph ID.
func AddProduct(db *driver.GremlinDriver, name string, price float64) (CatalogItem, error) {
	item := CatalogItem{Name: name, Price: price}
	if err := driver.Create(db, &item); err != nil {
		return CatalogItem{}, fmt.Errorf("create catalog item: %w", err)
	}
	return item, nil
}

// FindProduct locates one catalog item by name. driver.Model scopes every
// query to the model's label, so no HasLabel step appears anywhere in the
// code.
func FindProduct(db *driver.GremlinDriver, name string) (CatalogItem, error) {
	found, err := driver.Model[CatalogItem](db).
		Where("name", comparator.EQ, name).
		Take()
	if err != nil {
		return CatalogItem{}, fmt.Errorf("find catalog item: %w", err)
	}
	return found, nil
}

// #endregion product-usage
