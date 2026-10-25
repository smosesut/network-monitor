package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestCreateAndGetUser(t *testing.T) {
	db := openTestDB(t)

	u := User{
		Username: "admin",
		Salt:     []byte{1, 2, 3, 4},
		Hash:     []byte{0xff, 0xfe},
		Role:     "admin",
	}

	err := CreateUser(db, u)
	if err != nil {
		t.Fatal(err)
	}

	got, err := GetUser(db, "admin")
	if err != nil {
		t.Fatal(err)
	}

	if got.Username != "admin" {
		t.Errorf("expected admin, got %s", got.Username)
	}
}

func TestGetUserNotFound(t *testing.T) {
	db := openTestDB(t)

	_, err := GetUser(db, "ghost")
	if err == nil {
		t.Errorf("expected error for missing user, got none")
	}
}

func TestOpenCreatesTables(t *testing.T) {
	db := openTestDB(t)

	for _, table := range []string{"devices", "metrics", "events", "alerts"} {
		var name string
		err := db.QueryRow("SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", table).Scan(&name)
		if err != nil {
			t.Errorf("table %q missing: %v", table, err)
		}
	}
}

func TestOpenIsRepeatable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	for i := 0; i < 2; i++ {
		db, err := Open(path)
		if err != nil {
			t.Fatalf("open #%d: %v", i+1, err)
		}
		db.Close()
	}
}

func TestForeignKeysEnforced(t *testing.T) {
	db := openTestDB(t)

	_, err := db.Exec("INSERT INTO metrics (device_id, metric_name, value, collected_at) VALUES (999, 'cpu_temp_c', 50, 0)")
	if err == nil {
		t.Error("expected insert with unknown device_id to fail")
	}
}

func TestDeleteDeviceCascades(t *testing.T) {
	db := openTestDB(t)

	res, err := db.Exec("INSERT INTO devices (hostname, mgmt_ip, device_type, created_at) VALUES ('sw1', '10.0.0.1', 'switch', 0)")
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	if _, err := db.Exec("INSERT INTO metrics (device_id, metric_name, value, collected_at) VALUES (?, 'cpu_temp_c', 50, 0)", id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DELETE FROM devices WHERE id = ?", id); err != nil {
		t.Fatal(err)
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM metrics").Scan(&count)
	if count != 0 {
		t.Errorf("expected metrics to be deleted with device, found %d", count)
	}
}

func TestSeverityChecked(t *testing.T) {
	db := openTestDB(t)

	db.Exec("INSERT INTO devices (hostname, mgmt_ip, device_type, created_at) VALUES ('r1', '10.0.0.2', 'router', 0)")
	_, err := db.Exec("INSERT INTO alerts (device_id, rule_name, severity, triggered_at) VALUES (1, 'high_temp', 'critcal', 0)")
	if err == nil {
		t.Error("expected invalid severity to be rejected")
	}
}
