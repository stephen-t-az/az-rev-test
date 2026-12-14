//go:build integration

package billing

import (
	"net"
	"testing"
	"time"
)

// TestInvoicesPersist needs the local Postgres from docker-compose.
func TestInvoicesPersist(t *testing.T) {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:5432", time.Second)
	if err != nil {
		t.Skip("postgres not reachable, skipping integration test")
	}
	conn.Close()
}
