package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"
)

const catalogLockID int64 = 0x636174616c6f67

func WithCatalogLock(ctx context.Context, db *sql.DB, initialize func(context.Context) error) (err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("get catalog lock connection: %w", err)
	}
	defer func() {
		err = errors.Join(err, conn.Close())
	}()

	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var unlocked bool
		unlockErr := conn.QueryRowContext(unlockCtx, "SELECT pg_advisory_unlock($1)", catalogLockID).Scan(&unlocked)
		if unlockErr != nil {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			err = errors.Join(err, fmt.Errorf("release catalog lock: %w", unlockErr))
		}
	}()

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		var acquired bool
		if err := conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", catalogLockID).Scan(&acquired); err != nil {
			return fmt.Errorf("acquire catalog lock: %w", err)
		}
		if acquired {
			break
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for catalog lock: %w", ctx.Err())
		case <-ticker.C:
		}
	}
	return initialize(ctx)
}
