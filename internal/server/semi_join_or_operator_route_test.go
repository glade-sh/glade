package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The Tooling executeAnonymous route reports the same semi-join OR and
// nested-group compile rejections as the anonymous Apex route.
//
// NATIVE semi-join-or semi_join_or_operator/child/org.tsv:4 anonymous 67.0
// NATIVE semi-join-or-group-nested semi_join_or_operator/root/org.tsv:4 anonymous 67.0
// NATIVE semi-join-or-group-nested child_semijoin_matrix/b/org.tsv:23 anonymous 67.0
// NATIVE semi-join-or-parenthesized-join semi_join_or_operator/placement/org.tsv:15 anonymous 67.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:3 anonymous 67.0
// NATIVE semi-join-or-group-and-nested semi_join_or_operator/group_shapes/org.tsv:9 anonymous 67.0
func TestSemiJoinOrOperatorExecuteAnonymousRoute(t *testing.T) {
	const base = "../apextest/testdata/conformance/"
	const orMessage = "Semi join sub-selects are not allowed with the 'OR' operator"
	const nestedMessage = "Semi join sub-selects are only allowed at the top level WHERE expressions and not in nested WHERE expressions."
	for _, tc := range []struct{ path, want string }{
		{"semi_join_or_operator/child/or_first.apex", orMessage},
		{"semi_join_or_operator/root/root_or_group_and.apex", nestedMessage},
		{"child_semijoin_matrix/sib2_conj_or.apex", nestedMessage},
		{"semi_join_or_operator/placement/parenthesized_join.apex", nestedMessage},
		{"semi_join_or_operator/group_shapes/top_or_paren_join_left.apex", orMessage},
		{"semi_join_or_operator/group_shapes/top_or_group_and.apex", nestedMessage},
	} {
		t.Run(tc.path, func(t *testing.T) {
			body, err := os.ReadFile(base + tc.path)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			for _, name := range []string{"Account", "Contact", "Opportunity", "OpportunityContactRole", "Case"} {
				storage.EnsureStandardObject(&org, name)
			}
			payload, err := json.Marshal(map[string]string{"anonymousBody": string(body)})
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v67.0/tooling/executeAnonymous", strings.NewReader(string(payload))))
			var result struct {
				Compiled       bool   `json:"compiled"`
				CompileProblem string `json:"compileProblem"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || result.Compiled || result.CompileProblem != tc.want {
				t.Fatalf("status=%d compiled=%v problem=%q, native %q", rec.Code, result.Compiled, result.CompileProblem, tc.want)
			}
		})
	}
}
