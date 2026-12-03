package gladecli

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsListenerAncestorACL(t *testing.T) {
	const userSID = "S-1-5-21-111-222-333-1001"
	user, err := windows.StringToSid(userSID)
	if err != nil {
		t.Fatal(err)
	}
	installer, err := windows.StringToSid(windowsTrustedInstallerSID)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		descriptor string
		wantError  bool
	}{
		{"volume root", "O:SYD:(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FRFX;;;BU)(A;;0x4;;;AU)(A;OICIIO;FW;;;AU)", false},
		{"system directory", "O:" + windowsTrustedInstallerSID + "D:(A;;FA;;;" + windowsTrustedInstallerSID + ")(A;;FA;;;SY)(A;;FA;;;BA)(A;;FRFX;;;BU)", false},
		{"profile directory", "O:" + userSID + "D:(A;OICI;FA;;;" + userSID + ")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)", false},
		{"untrusted owner", "O:BUD:(A;;FA;;;SY)", true},
		{"missing discretionary ACL", "O:SY", true},
		{"no discretionary ACL", "O:SYD:NO_ACCESS_CONTROL", true},
		{"delete child", "O:SYD:(A;;0x40;;;BU)", true},
		{"delete directory", "O:SYD:(A;;SD;;;BU)", true},
		{"write ACL", "O:SYD:(A;;WD;;;BU)", true},
		{"write owner", "O:SYD:(A;;WO;;;BU)", true},
		{"write attributes", "O:SYD:(A;;0x100;;;BU)", true},
		{"generic write", "O:SYD:(A;;GW;;;BU)", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			descriptor, err := windows.SecurityDescriptorFromString(test.descriptor)
			if err != nil {
				t.Fatal(err)
			}
			if err := validateWindowsListenerAncestorACL(descriptor, user, installer); (err != nil) != test.wantError {
				t.Fatalf("validateWindowsListenerAncestorACL() error = %v, want error %t", err, test.wantError)
			}
		})
	}
}

func TestWindowsListenerDirectorySecurityRequiresDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := windowsListenerDirectorySecurity(dir, false); err != nil {
		t.Fatalf("read the directory security descriptor: %v", err)
	}
	file := filepath.Join(dir, "regular-file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := windowsListenerDirectorySecurity(file, false); err == nil {
		t.Fatal("accepted a regular file as a credentials directory")
	}
}
