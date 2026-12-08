package apextest

import "testing"

func TestListCastParameterIdentityNativeConformance(t *testing.T) {
	replaySavedProjectNativeRows(t, "list-cast-parameter-identity")
}
