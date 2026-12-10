package db

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// auditUserKey carries the signed-in user on a request's context.
type auditUserKey struct{}

// WithAuditUser returns ctx carrying the app user that audit rows written
// under it record (audit.logged_actions.application_user). The auth
// middleware sets it once per request; nothing else needs to pass it on.
func WithAuditUser(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, auditUserKey{}, strconv.FormatInt(userID, 10))
}

// auditUserData is the key under which a connection remembers the user its
// application.user_id was last set to, in pgconn's CustomData.
const auditUserData = "audit_user"

// prepareAuditUser is the pool's PrepareConn hook: it sets
// application.user_id on each connection as it's acquired, from the
// acquiring context, so every query and transaction of a request audits its
// user without a transaction per request. Work no user started (the seed,
// signing in) clears it. A connection already set to that user is left
// alone, saving a round trip on most acquires.
func prepareAuditUser(ctx context.Context, conn *pgx.Conn) (bool, error) {
	userID, _ := ctx.Value(auditUserKey{}).(string)
	data := conn.PgConn().CustomData()
	if last, ok := data[auditUserData].(string); ok && last == userID {
		return true, nil
	}
	if _, err := conn.Exec(ctx, "select set_config('application.user_id', $1, false)", userID); err != nil {
		// Destroy the connection rather than risk it carrying the last
		// request's user.
		return false, err
	}
	data[auditUserData] = userID
	return true, nil
}
