package apextest

import "testing"

func TestFieldServiceServiceAppointmentNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "service_appointment", "FieldServiceServiceAppointmentProbe")
}
