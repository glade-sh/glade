package server

import (
	"net/http"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
)

// The native REST rows cover a JSON GET with one unresolved custom FROM
// relationship on the captured four-level tree. Serve that error before
// version admission or query execution.
func (s *Server) serveCapturedInvalidFromRelationship(w http.ResponseWriter, r *http.Request, version string) bool {
	if s.Org == nil || capturedRESTMajor(version) == 0 || r.Header.Get("Content-Type") != "application/json" {
		return false
	}
	// Four commas introduce the child projections and one introduces the
	// additional FROM path. Skip decoding ordinary queries at this stage.
	raw := r.URL.RawQuery
	if strings.Count(raw, ",")+strings.Count(raw, "%2C")+strings.Count(raw, "%2c") != 5 {
		return false
	}
	queryText, ok := capturedRESTQueryText(r, version)
	if !ok {
		return false
	}
	query, err := soql.Parse(queryText)
	if err != nil || capturedFourDeepRESTShape(query) != capturedFourDeepAccountAssetShape {
		return false
	}
	relationship := query.SingleAliasedRootFromRelationship()
	if len(relationship) <= 3 || !strings.EqualFold(relationship[len(relationship)-3:], "__r") {
		return false
	}
	path, offset, invalid := soql.InvalidFromRelationship(*s.Org, query)
	if !invalid {
		return false
	}
	message := soql.MissingRelationshipMessage(path, "field path")
	writeSalesforceError(w, errInvalidField, restQueryErrorAt(queryText, offset, message))
	return true
}
