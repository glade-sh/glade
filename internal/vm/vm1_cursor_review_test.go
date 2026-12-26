package vm

import (
	"fmt"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPaginationCursorPurgedSnapshotLookupBudget(t *testing.T) {
	const count = 20000
	org := testDataOrg()
	accounts := org.Objects["Account"]
	accounts.Records = make(map[storage.ID]storage.Record, count+1)
	snapshots := make([]Value, count)
	for i := range count {
		missing := Object("Account")
		missing.Fields["Id"] = String(fmt.Sprintf("001%012d", i))
		snapshots[i] = missing
		present := storage.ID(fmt.Sprintf("001%012d", i+count))
		accounts.Records[present] = storage.Record{ID: present, Object: "Account"}
	}
	// A soft-deleted row with a stored 18-character ID still matches its
	// snapshot's 15-character ID even when the stored checksum is noncanonical.
	const deletedID = "0010000000abcde"
	storedID := storage.ID(deletedID + "ZZZ")
	deleted := storage.Record{ID: storedID, Object: "Account"}
	deleted.System.IsDeleted = true
	accounts.Records[storedID] = deleted
	deletedSnapshot := Object("Account")
	deletedSnapshot.Fields["Id"] = String(deletedID)
	snapshots = append(snapshots, deletedSnapshot, snapshots[0])
	org.Objects["Account"] = accounts
	machine := New(nil)
	machine.SetOrg(&org)
	cursor := Object("Database.PaginationCursor")
	cursor.Fields["Records"] = List(snapshots...)

	start := time.Now()
	page, _, _, _, err := machine.databaseCursorFetch(cursor, "fetchPage", []Value{Int(0), Int(count + 1)}, false)
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("fetch with %d purged IDs took %s, want at most 1s", count, elapsed)
	}
	if got := page.Fields["numDeletedRecords"].Int; got != 1 {
		t.Fatalf("got %d deleted rows, want 1", got)
	}
	if got := len(page.Fields["records"].Coll.GetList()); got != count+1 {
		t.Fatalf("got %d snapshot rows, want %d", got, count+1)
	}
}
