package apextest

import "testing"

func TestFieldServiceAppointmentTopicNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "appointment_topic", "FieldServiceAppointmentTopicProbe")
}
