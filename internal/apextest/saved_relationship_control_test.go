package apextest

import (
	"strings"
	"testing"
)

const plainLookupOrg = `{"edition":"Developer"}`

func checkLookupBoundary(t *testing.T, api, org, annotation, body string, helpers ...string) {
	t.Helper()
	const class = "RelationshipControl"
	source := "@IsTest" + annotation + " private class " + class + " {\n" +
		strings.Join(helpers, "\n") + "\n@IsTest static void probe() { /* saved control */ " + body + "}\n}"
	if _, problem := runTier2SavedProbeWithShape(t, api, map[string]string{class: source, "RelationshipSupport": "public class RelationshipSupport {}"}, class, "probe", org); problem != nil {
		t.Fatalf("%+v", problem)
	}
}
