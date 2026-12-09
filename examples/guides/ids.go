package guides

import (
	"fmt"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region invoice-model
// Invoice is the vertex model the IDs guide creates and reads back. The
// embedded gsmtypes.Vertex supplies the ID; Label keeps this package's
// invoices under their own "invoice" label.
type Invoice struct {
	gsmtypes.Vertex
	Number string  `gremlin:"number"`
	Total  float64 `gremlin:"total"`
}

// Label stores this package's invoices under their own "invoice" label.
func (Invoice) Label() string { return "invoice" }

// #endregion invoice-model

// #region preset-id
// InvoiceWithPresetID creates an invoice on a struct that already carries a
// hand-picked ID. On v0.6.5 the create path ignores that ID: the vertex is
// built without an id property, the server assigns one, and the assigned ID
// is written back over the struct's field.
func InvoiceWithPresetID(db *driver.GremlinDriver, picked any) (Invoice, error) {
	inv := Invoice{ID: picked, Number: "res-001", Total: 10}
	if err := driver.Create(db, &inv); err != nil {
		return Invoice{}, fmt.Errorf("create invoice: %w", err)
	}
	return inv, nil
}

// #endregion preset-id

// #region id-generator
// OpenInvoiceDriver opens a driver whose creates take their IDs from the
// supplied generator: Config.IDGenerator runs on every create, and the ID
// it returns becomes the vertex's ID. A generator that returns nil leaves
// the ID to the server.
func OpenInvoiceDriver(url string, nextID func() any) (*driver.GremlinDriver, error) {
	return driver.Open(url, driver.Config{
		Driver:      driver.Gremlin,
		IDGenerator: nextID,
	})
}

// CreateInvoice stores a new invoice and returns it carrying the ID the
// driver's generator supplied.
func CreateInvoice(db *driver.GremlinDriver, number string, total float64) (Invoice, error) {
	inv := Invoice{Number: number, Total: total}
	if err := driver.Create(db, &inv); err != nil {
		return Invoice{}, fmt.Errorf("create invoice: %w", err)
	}
	return inv, nil
}

// #endregion id-generator

// #region id-lookup
// InvoiceByID loads one invoice by its graph ID — the optimized by-ID path.
func InvoiceByID(db *driver.GremlinDriver, id any) (Invoice, error) {
	return driver.Model[Invoice](db).ID(id)
}

// InvoicesByID loads several invoices in one query that starts at exactly
// the supplied IDs.
func InvoicesByID(db *driver.GremlinDriver, ids ...any) ([]Invoice, error) {
	return driver.Model[Invoice](db).IDs(ids...).Find()
}

// #endregion id-lookup
