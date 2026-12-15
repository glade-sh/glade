package apextest

import (
	"encoding/binary"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/typesys"
	"golang.org/x/sys/unix"
)

func TestAnonymousScratchCountryAndLocaleUseOneDefinitionRead(t *testing.T) {
	root := t.TempDir()
	definition := filepath.Join(root, "config", "project-scratch-def.json")
	writeFile(t, definition, `{"edition":"Developer","country":"GB"}`)
	org := orgFromIndexLazy(typesys.Index{})
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = unix.Close(fd) })
	if _, err := unix.InotifyAddWatch(fd, definition, unix.IN_OPEN|unix.IN_CLOSE_NOWRITE); err != nil {
		t.Fatal(err)
	}

	ApplyScratchCountryAnonymousOrg(&org, project.Project{Root: root})

	buf := make([]byte, 16*unix.SizeofInotifyEvent)
	n, err := unix.Read(fd, buf)
	if err != nil {
		t.Fatal(err)
	}
	if n%unix.SizeofInotifyEvent != 0 || n == len(buf) {
		t.Fatalf("unexpected inotify event buffer length %d", n)
	}
	opens := 0
	for offset := 0; offset < n; offset += unix.SizeofInotifyEvent {
		mask := binary.NativeEndian.Uint32(buf[offset+4:])
		if mask&unix.IN_OPEN != 0 {
			opens++
		}
	}
	if opens != 1 {
		t.Fatalf("scratch definition opened %d times, want one", opens)
	}
}
