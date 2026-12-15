package apextest

import "testing"

func TestAssignmentSaveNativeConformanceAPIRoutes62RunnerSerialPart1of2(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "62.0", nil, 0, 2, assignmentSaveSerialRun)
}

func TestAssignmentSaveNativeConformanceAPIRoutes62RunnerSerialPart2of2(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "62.0", nil, 1, 2, assignmentSaveSerialRun)
}

func TestAssignmentSaveNativeConformanceAPIRoutes62RunnerParallel(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveFixture, "62.0", nil, assignmentSaveParallelRun)
}

func TestAssignmentSaveNativeConformanceAPIRoutes67RunnerSerialPart1of2(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "67.0", nil, 0, 2, assignmentSaveSerialRun)
}

func TestAssignmentSaveNativeConformanceAPIRoutes67RunnerSerialPart2of2(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "67.0", nil, 1, 2, assignmentSaveSerialRun)
}

func TestAssignmentSaveNativeConformanceAPIRoutes67RunnerParallel(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveFixture, "67.0", nil, assignmentSaveParallelRun)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes62RunnerSerial(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveUserFixture, "62.0", nil, assignmentSaveSerialRun)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes62RunnerParallel(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveUserFixture, "62.0", nil, assignmentSaveParallelRun)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes67RunnerSerial(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveUserFixture, "67.0", nil, assignmentSaveSerialRun)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes67RunnerParallel(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveUserFixture, "67.0", nil, assignmentSaveParallelRun)
}
