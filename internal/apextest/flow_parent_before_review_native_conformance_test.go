package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFlowParentBeforeReviewNativeConformance(t *testing.T) {
	const fixture = "flow_parent_before_review"
	runFlowCriteriaFixtureProjects(t, fixture, 38, nil, func(_ *testing.T, _, api string) (string, string) {
		base := filepath.Join("testdata", "conformance", fixture)
		switch api {
		case "62.0", "63.0", "67.0":
			return filepath.Join(base, "api"+strings.TrimSuffix(api, ".0")), ""
		default:
			root := t.TempDir()
			copyTree(t, filepath.Join(base, "api67"), root, api)
			return root, ""
		}
	})
}
