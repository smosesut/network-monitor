package storage

import "testing"

func TestUpsertDeviceKeepsIDAndUpdatesFields(t *testing.T) {
	db := openTestDB(t)

	id1, err := UpsertDevice(db, "router1", "192.168.1.1", "router")
	if err != nil {
		t.Fatal(err)
	}
	// Same name, new IP (e.g. DHCP change): must update in place, not duplicate.
	id2, err := UpsertDevice(db, "router1", "192.168.1.50", "router")
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 {
		t.Errorf("expected same id after upsert, got %d then %d", id1, id2)
	}

	devices, err := ListDevices(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(devices))
	}
	if devices[0].MgmtIP != "192.168.1.50" {
		t.Errorf("expected IP to update, got %s", devices[0].MgmtIP)
	}
	if devices[0].LastSeen != nil {
		t.Errorf("expected last_seen NULL for a never-polled device")
	}
}

func TestUpsertDeviceDefaultsType(t *testing.T) {
	db := openTestDB(t)

	if _, err := UpsertDevice(db, "pc1", "10.0.0.9", ""); err != nil {
		t.Fatal(err)
	}
	devices, _ := ListDevices(db)
	if devices[0].Type != "unknown" {
		t.Errorf("expected type 'unknown', got %q", devices[0].Type)
	}
}

func TestListDevicesEmptyIsNotNil(t *testing.T) {
	db := openTestDB(t)

	devices, err := ListDevices(db)
	if err != nil {
		t.Fatal(err)
	}
	if devices == nil {
		t.Error("expected empty slice, got nil (would encode as JSON null)")
	}
}
