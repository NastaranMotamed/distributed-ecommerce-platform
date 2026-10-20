package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"testing"
	"time"
)

type attemptDriver struct{}
type attemptConn struct{ scenario string }
type attemptRows struct {
	values []driver.Value
	done   bool
}

func (attemptDriver) Open(name string) (driver.Conn, error) { return &attemptConn{scenario: name}, nil }
func (c *attemptConn) Prepare(string) (driver.Stmt, error) {
	return nil, fmt.Errorf("unexpected prepare")
}
func (c *attemptConn) Close() error              { return nil }
func (c *attemptConn) Begin() (driver.Tx, error) { return nil, fmt.Errorf("unexpected transaction") }
func (c *attemptConn) QueryContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Rows, error) {
	user, amount, currency, created := int64(7), int64(1250), "usd", time.Now()
	switch c.scenario {
	case "stale":
		created = created.Add(-24 * time.Hour)
	case "owner":
		user = 8
	case "amount":
		amount = 100
	case "currency":
		currency = "cad"
	case "failure":
		return nil, fmt.Errorf("database unavailable")
	}
	return &attemptRows{values: []driver.Value{user, amount, currency, "persisted-attempt", created}}, nil
}
func (r *attemptRows) Columns() []string {
	return []string{"user_id", "amount_minor", "currency", "idempotency_key", "created_at"}
}
func (r *attemptRows) Close() error { return nil }
func (r *attemptRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	copy(dest, r.values)
	r.done = true
	return nil
}
func init() { sql.Register("phase3-attempt-fake", attemptDriver{}) }
func TestAttemptReservation(t *testing.T) {
	for _, scenario := range []string{"valid", "stale", "owner", "amount", "currency", "failure"} {
		t.Run(scenario, func(t *testing.T) {
			conn, err := sql.Open("phase3-attempt-fake", scenario)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			r := &paymentRepository{conn: conn}
			key, err := r.ReserveAttempt(context.Background(), 1, 7, 1250, "usd")
			if scenario == "valid" {
				if err != nil || key != "persisted-attempt" {
					t.Fatal(err)
				}
			} else if err == nil {
				t.Fatal("unsafe reservation accepted")
			}
		})
	}
}
