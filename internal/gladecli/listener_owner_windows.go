package gladecli

import (
	"errors"
	"fmt"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

const windowsTrustedInstallerSID = "S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464"

func privateListenerDirectory(create bool) (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	sid := user.User.Sid
	if err := validateWindowsListenerAncestors(base, sid); err != nil {
		return "", err
	}
	dir := filepath.Join(base, "GladeListenerAuth")
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return "", err
	}
	if create {
		descriptor, err := windows.SecurityDescriptorFromString(fmt.Sprintf("O:%sD:P(A;OICI;FA;;;%s)", sid.String(), sid.String()))
		if err != nil {
			return "", err
		}
		attributes := windows.SecurityAttributes{SecurityDescriptor: descriptor}
		attributes.Length = uint32(unsafe.Sizeof(attributes))
		if err := windows.CreateDirectory(path, &attributes); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			return "", err
		}
	}
	actual, err := windowsListenerDirectorySecurity(dir, false)
	if err != nil {
		return "", err
	}
	owner, _, err := actual.Owner()
	if err != nil || owner == nil || !sid.Equals(owner) {
		return "", errors.New("owner credentials directory is owned by a different user")
	}
	control, _, err := actual.Control()
	if err != nil || control&windows.SE_DACL_PROTECTED == 0 {
		return "", errors.New("owner credentials directory must have a protected ACL")
	}
	acl, _, err := actual.DACL()
	if err != nil || acl == nil || acl.AceCount != 1 {
		return "", errors.New("owner credentials directory must have an owner-only ACL")
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err := windows.GetAce(acl, 0, &ace); err != nil {
		return "", err
	}
	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE || ace.Header.AceFlags != windows.OBJECT_INHERIT_ACE|windows.CONTAINER_INHERIT_ACE || !sid.Equals((*windows.SID)(unsafe.Pointer(&ace.SidStart))) {
		return "", errors.New("owner credentials directory must pass its ACL only to the owner's files")
	}
	return dir, nil
}

func validateWindowsListenerAncestors(dir string, user *windows.SID) error {
	volume := filepath.VolumeName(dir)
	if !filepath.IsAbs(dir) || len(volume) != 2 || volume[1] != ':' {
		return errors.New("owner credentials must be stored on a local drive")
	}
	root := volume + `\`
	rootPath, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return err
	}
	if windows.GetDriveType(rootPath) == windows.DRIVE_REMOTE {
		return errors.New("owner credentials must be stored on a local drive")
	}
	installer, err := windows.StringToSid(windowsTrustedInstallerSID)
	if err != nil {
		return err
	}
	var ancestors []string
	for ancestor := filepath.Clean(dir); ; ancestor = filepath.Dir(ancestor) {
		ancestors = append(ancestors, ancestor)
		if ancestor == root {
			break
		}
	}
	// Check from the volume root down so each parent is protected before resolving its child.
	for i := len(ancestors) - 1; i >= 0; i-- {
		ancestor := ancestors[i]
		descriptor, err := windowsListenerDirectorySecurity(ancestor, ancestor == root)
		if err != nil {
			return fmt.Errorf("check owner credentials ancestor %q: %w", ancestor, err)
		}
		if err := validateWindowsListenerAncestorACL(descriptor, user, installer); err != nil {
			return fmt.Errorf("check owner credentials ancestor %q: %w", ancestor, err)
		}
	}
	return nil
}

func windowsListenerDirectorySecurity(dir string, volumeRoot bool) (*windows.SECURITY_DESCRIPTOR, error) {
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(path, windows.READ_CONTROL|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(handle)
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return nil, err
	}
	if info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return nil, errors.New("owner credentials path contains a non-directory or reparse point")
	}
	if volumeRoot {
		const volumeNameNone = 0x4
		var normalized [2]uint16
		n, err := windows.GetFinalPathNameByHandle(handle, &normalized[0], uint32(len(normalized)), volumeNameNone)
		if err != nil {
			return nil, err
		}
		if n != 1 || normalized[0] != '\\' {
			return nil, errors.New("owner credentials drive does not resolve to a volume root")
		}
	}
	return windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
}

func validateWindowsListenerAncestorACL(descriptor *windows.SECURITY_DESCRIPTOR, user, installer *windows.SID) error {
	trusted := func(sid *windows.SID) bool {
		return sid != nil && (sid.Equals(user) || sid.Equals(installer) || sid.IsWellKnown(windows.WinLocalSystemSid) || sid.IsWellKnown(windows.WinBuiltinAdministratorsSid))
	}
	owner, _, err := descriptor.Owner()
	if err != nil || !trusted(owner) {
		return errors.New("ancestor directory has an untrusted owner")
	}
	acl, _, err := descriptor.DACL()
	if err != nil || acl == nil {
		return errors.New("ancestor directory must have a discretionary ACL")
	}
	const fileDeleteChild = 0x40
	const mutationRights = windows.DELETE | windows.WRITE_DAC | windows.WRITE_OWNER |
		windows.GENERIC_WRITE | windows.GENERIC_ALL | fileDeleteChild |
		windows.FILE_WRITE_DATA | windows.FILE_WRITE_EA | windows.FILE_WRITE_ATTRIBUTES
	for i := uint32(0); i < uint32(acl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, i, &ace); err != nil {
			return err
		}
		if ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 || ace.Header.AceType == windows.ACCESS_DENIED_ACE_TYPE {
			continue
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			return errors.New("ancestor directory ACL contains an unsupported entry")
		}
		// FILE_ADD_SUBDIRECTORY alone cannot replace an existing child. Children
		// with inherited permissions are checked individually.
		if ace.Mask&mutationRights != 0 && !trusted((*windows.SID)(unsafe.Pointer(&ace.SidStart))) {
			return errors.New("ancestor directory grants modification rights to an untrusted principal")
		}
	}
	return nil
}

func listenerReadDirectories() ([]string, error) {
	dir, err := privateListenerDirectory(false)
	if err != nil {
		return nil, err
	}
	return []string{dir}, nil
}
