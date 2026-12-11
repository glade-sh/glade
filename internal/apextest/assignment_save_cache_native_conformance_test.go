package apextest

import "testing"

func TestAssignmentSaveNativeConformanceAPIRoutes62CachePart1of4(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "62.0", nil, 0, 4, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveNativeConformanceAPIRoutes62CachePart2of4(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "62.0", nil, 1, 4, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveNativeConformanceAPIRoutes62CachePart3of4(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "62.0", nil, 2, 4, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveNativeConformanceAPIRoutes62CachePart4of4(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "62.0", nil, 3, 4, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveNativeConformanceAPIRoutes67CachePart1of4(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "67.0", nil, 0, 4, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveNativeConformanceAPIRoutes67CachePart2of4(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "67.0", nil, 1, 4, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveNativeConformanceAPIRoutes67CachePart3of4(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "67.0", nil, 2, 4, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveNativeConformanceAPIRoutes67CachePart4of4(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveFixture, "67.0", nil, 3, 4, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes62CachePart1of2(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveUserFixture, "62.0", nil, 0, 2, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes62CachePart2of2(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveUserFixture, "62.0", nil, 1, 2, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes67CachePart1of2(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveUserFixture, "67.0", nil, 0, 2, assignmentSaveCacheRuns...)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes67CachePart2of2(t *testing.T) {
	testAssignmentSaveNativeAPIPart(t, assignmentSaveUserFixture, "67.0", nil, 1, 2, assignmentSaveCacheRuns...)
}
