//go:build darwin && cgo

package gladecli

/*
#include <errno.h>
#include <stdlib.h>
#include <sys/acl.h>

static int glade_listener_acl_check(const char *path, int private_directory) {
	acl_t acl = acl_get_link_np(path, ACL_TYPE_EXTENDED);
	if (acl == NULL) {
		// macOS reports ENOENT when the existing directory has no ACL.
		return errno == ENOENT ? 0 : errno;
	}
	const acl_perm_t write_permissions[] = {
		ACL_ADD_FILE, ACL_ADD_SUBDIRECTORY, ACL_DELETE, ACL_DELETE_CHILD,
		ACL_WRITE_ATTRIBUTES, ACL_WRITE_EXTATTRIBUTES, ACL_WRITE_SECURITY, ACL_CHANGE_OWNER,
	};
	int result = 0;
	acl_entry_t entry;
	int which = ACL_FIRST_ENTRY;
	while (acl_get_entry(acl, which, &entry) == 0) {
		which = ACL_NEXT_ENTRY;
		acl_tag_t tag;
		if (acl_get_tag_type(entry, &tag) != 0) {
			result = errno;
			break;
		}
		if (tag == ACL_EXTENDED_DENY) {
			continue;
		}
		if (private_directory || tag != ACL_EXTENDED_ALLOW) {
			result = EACCES;
			break;
		}
		acl_permset_t permissions;
		if (acl_get_permset(entry, &permissions) != 0) {
			result = errno;
			break;
		}
		for (size_t i = 0; i < sizeof(write_permissions) / sizeof(write_permissions[0]); i++) {
			int permitted = acl_get_perm_np(permissions, write_permissions[i]);
			if (permitted != 0) {
				result = permitted > 0 ? EACCES : errno;
				break;
			}
		}
		if (result != 0) {
			break;
		}
	}
	// EINVAL marks the end of macOS's ACL entry list, including an empty one.
	if (result == 0 && errno != EINVAL) {
		result = errno;
	}
	acl_free(acl);
	return result;
}
*/
import "C"

import (
	"fmt"
	"syscall"
	"unsafe"
)

func validateListenerDirectoryACL(path string, private bool) error {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var privateDirectory C.int
	if private {
		privateDirectory = 1
	}
	if code := C.glade_listener_acl_check(cpath, privateDirectory); code != 0 {
		return fmt.Errorf("untrusted listener credentials ACL at %s: %w", path, syscall.Errno(code))
	}
	return nil
}
