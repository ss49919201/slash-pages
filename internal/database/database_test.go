package database

import (
	"os"
	"testing"
)

func TestOpenRejectsBadDSN(t *testing.T) {
	for _, dsn := range []string{"not-a-dsn", "user:pass@tcp(127.0.0.1:1)/slash_pages"} {
		if db, err := Open(t.Context(), dsn); err == nil {
			db.Close()
			t.Errorf("Open(%q) succeeded, want an error", dsn)
		}
	}
}

// Set TEST_MYSQL_DSN to run this against a real server.
func TestOpenConnects(t *testing.T) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEST_MYSQL_DSN is not set")
	}
	db, err := Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var got int
	if err := db.QueryRowContext(t.Context(), "SELECT 1").Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Errorf("SELECT 1 = %d", got)
	}
}
