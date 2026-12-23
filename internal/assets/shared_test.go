package assets

import (
	"fmt"
	"sync"
	"testing"
)

// Several `mascut assets add` at once must not forget each other's files.
func TestLibrarySharedByProcesses(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	for i := range 12 {
		l, err := Open(dir) // all read the same, empty library
		if err != nil {
			t.Fatal(err)
		}
		wg.Go(func() {
			if err := l.Put(Entry{ID: fmt.Sprint("a", i), Title: "x"}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	l, err := Open(dir)
	if err != nil || len(l.Entries) != 12 {
		t.Fatalf("%d of 12 files left, %v", len(l.Entries), err)
	}
	other, _ := Open(dir)
	delete(l.Entries, "a3")
	if err := l.Save(); err != nil {
		t.Fatal(err)
	}
	if err := other.Put(Entry{ID: "b", Title: "y"}); err != nil {
		t.Fatal(err)
	}
	if now, _ := Open(dir); len(now.Entries) != 12 {
		t.Errorf("%d files, want 12 (a3 gone, b new)", len(now.Entries))
	}
}
