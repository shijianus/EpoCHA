package store

import "testing"

func TestOpenUsesWALFullDurability(t *testing.T) {
	db := newDB(t)
	var mode string
	var synchronous int
	if err := db.h.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if err := db.h.QueryRow("PRAGMA synchronous").Scan(&synchronous); err != nil {
		t.Fatal(err)
	}
	if mode != "wal" || synchronous != 2 {
		t.Fatalf("durability = %s/%d; want wal/2 (FULL)", mode, synchronous)
	}
	// A replacement pooled connection must reapply the policy, not inherit it by accident.
	db.h.SetMaxIdleConns(0)
	if err := db.h.QueryRow("PRAGMA synchronous").Scan(&synchronous); err != nil {
		t.Fatal(err)
	}
	if synchronous != 2 {
		t.Fatalf("replacement connection synchronous=%d", synchronous)
	}
}
