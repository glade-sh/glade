package gladecli

import (
	"bytes"
	"path/filepath"
	"testing"
)

// Native NV007 in pending_notification_permissions/org.tsv completes after
// resolving the project's deployed notification type in anonymous Apex.
func TestExecFreshNotificationTypeRow(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"),
				`{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/notificationtypes/DesktopNotice.notiftype-meta.xml"),
				`<CustomNotificationType><masterLabel>Desktop Notice</masterLabel><desktop>true</desktop><mobile>false</mobile></CustomNotificationType>`)
			const source = `CustomNotificationType notice = [
    SELECT Id, DeveloperName, MasterLabel FROM CustomNotificationType WHERE DeveloperName = 'DesktopNotice'
];
System.assertNotEquals(null, notice.Id);
System.assertEquals('DesktopNotice', notice.DeveloperName);
System.assertEquals('Desktop Notice', notice.MasterLabel);`
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), []string{"exec", "--project", root, source}, &stdout, &stderr); code != 0 {
				t.Fatalf("deployed notification type query returned exit %d, stderr=%s", code, stderr.String())
			}
		})
	}
}
