package serverfiles

import "testing"

// The first snapshot of a project stays: one taken when a second server starts would hold what the
// first server wrote already, and take it as the person's.
func TestAProjectKeepsTheSnapshotTakenBeforeTheFirstServer(test *testing.T) {
	record := Open("")
	first := &Snapshot{Server: "lamp-server", Files: map[string]bool{"keeper.go": true}}
	later := &Snapshot{Server: "quay-server", Files: map[string]bool{"keeper.go": true, "written.bin": true}}
	record.KeepSnapshots(map[string]*Snapshot{"/harbour": first})
	record.KeepSnapshots(map[string]*Snapshot{"/harbour": later})
	if kept := record.Snapshot("/harbour"); kept != first {
		test.Errorf("the record keeps the snapshot before %s, want the one before lamp-server", kept.Server)
	}
	if kept := record.Snapshot("/quay"); kept != nil {
		test.Errorf("a project no server started in has the snapshot before %s", kept.Server)
	}
}
