package catalog

import "context"

// heldSchema holds library-channel message ids that are only staging a file for a person.
// The indexer and intake skip them until they are deleted.
const heldSchema = `CREATE TABLE IF NOT EXISTS held_msgs (message_id INTEGER PRIMARY KEY);`

// HoldMsg keeps a staging post out of the library.
func (c *Catalog) HoldMsg(ctx context.Context, messageID int) error {
	_, err := c.db.ExecContext(ctx, `INSERT OR IGNORE INTO held_msgs(message_id) VALUES(?)`, messageID)
	return err
}

// ReleaseMsg lets a message be indexed again. A missing id is fine.
func (c *Catalog) ReleaseMsg(ctx context.Context, messageID int) error {
	_, err := c.db.ExecContext(ctx, `DELETE FROM held_msgs WHERE message_id=?`, messageID)
	return err
}

// MsgHeld reports that this channel message is staging, not a library post.
func (c *Catalog) MsgHeld(ctx context.Context, messageID int) (bool, error) {
	var held bool
	err := c.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM held_msgs WHERE message_id=?)`, messageID).Scan(&held)
	return held, err
}

// HeldMsgs lists staging message ids, oldest first.
func (c *Catalog) HeldMsgs(ctx context.Context) ([]int, error) {
	rows, err := c.db.QueryContext(ctx, `SELECT message_id FROM held_msgs ORDER BY message_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
