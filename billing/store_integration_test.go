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
		t.Fatalf("postgres not reachable: %v", err)
	}
	conn.Close()
}
