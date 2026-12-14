package library

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateDbInitializesNewDatabaseAndReopensIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	db, err := createDb(path)
	if err != nil {
		t.Fatal(err)
	}
	var initialized bool
	if err := db.QueryRow("SELECT initialized FROM table_status WHERE item = 'application'").Scan(&initialized); err != nil {
		t.Fatal(err)
	}
	if !initialized {
		t.Fatal("application was not initialized")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = createDb(path)
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer db.Close()
	if err := db.QueryRow("SELECT initialized FROM table_status WHERE item = 'application'").Scan(&initialized); err != nil {
		t.Fatal(err)
	}
	if !initialized {
		t.Fatal("application initialization status was lost")
	}
}

func TestCreateDbSkipsInitializationForExistingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	existing, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := existing.Exec("CREATE TABLE existing_data (value TEXT)"); err != nil {
		t.Fatal(err)
	}
	if err := existing.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := createDb(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'table_status'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("initialized tables in an existing database")
	}
	if _, err := db.Exec("INSERT INTO existing_data VALUES ('preserved')"); err != nil {
		t.Fatal(err)
	}
}

func TestCreateDbReportsStatErrors(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(parent, nil, 0600); err != nil {
		t.Fatal(err)
	}
	_, err := createDb(filepath.Join(parent, "library.db"))
	if err == nil || !strings.Contains(err.Error(), "check database") {
		t.Fatalf("expected database existence check error, got %v", err)
	}
}
