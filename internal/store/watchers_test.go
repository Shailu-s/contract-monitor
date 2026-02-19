package store

import (
	"context"
	"testing"
)

func TestEventAllowed(t *testing.T) {
	if !EventAllowed("Upgraded", "") {
		t.Error("empty filter should allow all")
	}
	if !EventAllowed("Upgraded", "Upgraded,AdminChanged") {
		t.Error("should allow Upgraded")
	}
	if EventAllowed("RoleRevoked", "Upgraded,AdminChanged") {
		t.Error("should not allow RoleRevoked")
	}
}

func TestWatchedContractAddresses(t *testing.T) {
	dir := t.TempDir()
	db, err := Open("sqlite3", dir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	id, err := AddSubscriber(ctx, db, "https://example.com/hook", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := AddWatchedContract(ctx, db, id, 1, "0xabc", ""); err != nil {
		t.Fatal(err)
	}
	addrs, err := WatchedContractAddresses(ctx, db, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := addrs["abc"]; !ok {
		t.Errorf("expected abc in watched addresses: %v", addrs)
	}
}
