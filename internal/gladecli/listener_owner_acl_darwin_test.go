//go:build darwin && cgo

package gladecli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestListenerOwnerDarwinPreservesDenyOnlyHomeACL(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	setListenerTestACL(t, home, "everyone deny delete")
	if _, err := privateListenerDirectory(true); err != nil {
		t.Fatalf("deny-only home ACL prevented creating a private directory: %v", err)
	}
}

func TestListenerOwnerDarwinRejectsInheritedAllowACL(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	setListenerTestACL(t, home, "everyone allow list,search,directory_inherit,file_inherit")
	if _, err := privateListenerDirectory(true); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected inherited allow ACL rejection, got %v", err)
	}
	info, err := os.Stat(filepath.Join(home, ".glade-listener-auth"))
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("fixture did not retain the owner-only POSIX mode: %v", err)
	}
}

func setListenerTestACL(t *testing.T, path, entry string) {
	t.Helper()
	if output, err := exec.Command("/bin/chmod", "+a", entry, path).CombinedOutput(); err != nil {
		t.Fatalf("set directory ACL: %v (%s)", err, output)
	}
	t.Cleanup(func() {
		if output, err := exec.Command("/bin/chmod", "-N", path).CombinedOutput(); err != nil {
			t.Errorf("remove test directory ACL: %v (%s)", err, output)
		}
	})
}
