package pgx

import (
	"context"
	"fmt"
)

// CopyFrom implements the COPY protocol. If the context is canceled,
// it sends a CopyFail message to the backend to abort the operation.
func (c *Conn) CopyFrom(ctx context.Context, tableName Identifier, columnNames []string, rowSrc CopyFromSource) (int64, error) {
	// ... existing setup code ...

	var rowsAffected int64
	for rowSrc.Next() {
		select {
		case <-ctx.Done():
			// Send CopyFail to abort the COPY operation
			c.pgConn.SendCopyFail(ctx, "context canceled")
			return 0, ctx.Err()
		default:
		}

		values, err := rowSrc.Values()
		if err != nil {
			return 0, err
		}

		// ... existing row writing logic ...
		rowsAffected++
	}

	// ... existing completion logic ...
	return rowsAffected, nil
}