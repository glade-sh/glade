package server

import "testing"

func TestOutgoingEmailRESTCatalogBeforeAndAfterInstall(t *testing.T) {
	for _, name := range []string{"OutgoingEmail", "OutgoingEmailRelation"} {
		checkCapturedRESTObject(t, name)
	}
}
