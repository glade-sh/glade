package apextest

import (
	"path/filepath"
	"testing"
)

func TestG2PServiceAppointmentNativeConformance(t *testing.T) {
	// NATIVE explicit null parent with omitted dates internal/apextest/testdata/conformance/g2p_service_appointment/org.tsv:2 istest 62.0
	// NATIVE explicit null parent with omitted dates internal/apextest/testdata/conformance/g2p_service_appointment/org.tsv:3 istest 67.0
	const fixture = "testdata/conformance/g2p_service_appointment"
	const probe = "G2pServiceAppointment"
	classes := map[string]string{probe + "Test": readSavedApexFixture(t, filepath.Join(fixture, probe+"Test.cls"))}
	runSavedApexNativeMatrix(t, fixture, probe, 19, "", classes)
}
