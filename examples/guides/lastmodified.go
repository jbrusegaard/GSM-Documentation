package guides

import (
	"fmt"
	"time"

	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// #region renamed-tracking
// Article renames the automatically tracked property from "last_modified"
// to "updated_at" and redirects the driver's stamp into the custom field.
// The embedded LastModified field stays zero — and a zero last_modified
// field that is not the tracked property is skipped on writes, so the
// vertex carries updated_at and no last_modified at all.
type Article struct {
	gsmtypes.Vertex
	Title     string    `gremlin:"title"`
	UpdatedAt time.Time `gremlin:"updated_at"`
}

// LastModifiedProperty renames the tracked property. The name is resolved
// once from a zero value of the type and cached, so it must be a constant.
func (a *Article) LastModifiedProperty() string { return "updated_at" }

// SetVertexLastModified routes the driver's stamp into the custom field.
func (a *Article) SetVertexLastModified(ts time.Time) { a.UpdatedAt = ts }

// #endregion renamed-tracking

// #region disabled-tracking
// Snapshot opts out of automatic tracking entirely: LastModifiedProperty
// returns "" and the driver never stamps a last-modified property on its
// own. The embedded LastModified field stays zero and is skipped on every
// struct-based write; created_at is still stamped on create.
type Snapshot struct {
	gsmtypes.Vertex
	Name string `gremlin:"name"`
}

// LastModifiedProperty disables automatic last-modified tracking.
func (s *Snapshot) LastModifiedProperty() string { return "" }

// #endregion disabled-tracking

// #region retitle-article
// RetitleArticle changes the title with a targeted update and returns the
// reloaded model. The update refreshes the tracked property — updated_at
// for this model — in the same traversal as the write.
func RetitleArticle(db *driver.GremlinDriver, id any, title string) (Article, error) {
	if err := driver.Model[Article](db).IDs(id).Update("title", title); err != nil {
		return Article{}, fmt.Errorf("retitle article: %w", err)
	}
	article, err := driver.Model[Article](db).ID(id)
	if err != nil {
		return Article{}, fmt.Errorf("load article: %w", err)
	}
	return article, nil
}

// #endregion retitle-article
