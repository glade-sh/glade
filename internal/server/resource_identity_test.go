package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The Bulk CSV reader retains both spellings of the same reference.
// NATIVE partial_insert_neighbors/org.tsv:2-5 resources and reverseResources
func TestBulkServiceResourceReferenceIdentity(t *testing.T) {
	for _, tc := range []struct {
		name string
		v2   bool
	}{{"v1", false}, {"v2", true}} {
		t.Run(tc.name, func(t *testing.T) {
			full := storage.DefaultUserID
			for _, ids := range [][2]string{{full, full[:15]}, {full[:15], full}} {
				org := testOrg()
				storage.EnsureDeterministicPlatformData(&org)
				storage.EnsureStandardObject(&org, "ServiceResource")
				s := New(&org)
				rows := [][]string{{"Name", "RelatedRecordId"}, {"First", ids[0]}, {"Second", ids[1]}}
				result, ok := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", nil), "insert", "ServiceResource", "", rows, tc.v2, nil)
				if !ok || len(result) != 2 || !result[0].Success || result[1].Success || result[1].StatusCode != "DUPLICATE_VALUE" {
					t.Fatalf("reference widths %d and %d: %+v", len(ids[0]), len(ids[1]), result)
				}
				if n := len(org.Objects["ServiceResource"].Records); n != 1 {
					t.Fatalf("stored %d resources, want 1", n)
				}
			}
		})
	}
}
