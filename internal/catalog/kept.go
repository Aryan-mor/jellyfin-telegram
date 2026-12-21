package catalog

import "context"

// keptSchema holds the documents a person sent to a bot by hand. They stay in the library whatever
// the size and country choices say.
const keptSchema = `CREATE TABLE IF NOT EXISTS kept_docs (doc_id INTEGER PRIMARY KEY);`

// KeepDoc protects a document from the size and country filters.
func (c *Catalog) KeepDoc(ctx context.Context, docID int64) error {
	_, err := c.db.ExecContext(ctx, `INSERT OR IGNORE INTO kept_docs(doc_id) VALUES(?)`, docID)
	return err
}

// DocKept reports that a person sent this document by hand.
func (c *Catalog) DocKept(ctx context.Context, docID int64) (bool, error) {
	var kept bool
	err := c.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM kept_docs WHERE doc_id=?)`, docID).Scan(&kept)
	return kept, err
}

// PostOf returns the message that holds a document in the library channel, or zero. A post the
// filters kept out of the library counts too.
func (c *Catalog) PostOf(ctx context.Context, docID int64) (int, error) {
	var id int
	err := c.db.QueryRowContext(ctx, `SELECT COALESCE(
		(SELECT MAX(message_id) FROM files WHERE doc_id=?1),
		(SELECT MAX(ready_id) FROM inbox_files WHERE doc_id=?1 AND state='ready'), 0)`, docID).Scan(&id)
	return id, err
}
