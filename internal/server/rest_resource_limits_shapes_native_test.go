package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// The retained native lists contain only the first 40 sorted keys. Compare
// within that observed range, without treating omitted hosted services as local
// capabilities or inventing values for native limits.
func TestRESTResourceLimitsNativeShapes(t *testing.T) {
	for _, row := range readRESTShapeRows(t, "rest_resource_limits_shapes", "resources", "limits") {
		name := row[0] + "/" + row[1]
		t.Run(name, func(t *testing.T) {
			var native restRouteAnswer
			if err := json.Unmarshal([]byte(row[2]), &native); err != nil {
				t.Fatal(err)
			}
			if native.Status != http.StatusOK || len(native.Keys) != 40 || !slices.IsSorted(native.Keys) {
				t.Fatal("native row must contain the captured 200 and first 40 sorted keys")
			}
			path := "/services/data/v" + row[0]
			if row[1] == "limits" {
				path += "/limits"
			}
			org := testOrg()
			handler := New(&org)
			// Repeat through the same handler, with and without a trailing slash.
			for pass := range 2 {
				for _, suffix := range []string{"", "/"} {
					rec := httptest.NewRecorder()
					req := httptest.NewRequest(http.MethodGet, path+suffix, nil)
					// The native 64.0 limits response was also captured with
					// the JSON content type from the older endpoint-window test.
					if pass == 1 && name == "64.0/limits" {
						req.Header.Set("Content-Type", "application/json")
					}
					handler.ServeHTTP(rec, req)
					if rec.Code != native.Status {
						t.Fatalf("%s: status=%d native=%d body=%s", path+suffix, rec.Code, native.Status, rec.Body.String())
					}
					if row[1] == "resources" {
						var links map[string]string
						if err := json.Unmarshal(rec.Body.Bytes(), &links); err != nil {
							t.Fatal(err)
						}
						var recent []map[string]any
						getDiscoveryLink(t, handler, links["recent"], "", &recent)
					}
					keys := restRouteKeys(rec.Body.Bytes())
					if len(keys) == 0 {
						t.Fatal("expected a nonempty JSON object")
					}
					for _, key := range keys {
						if key <= native.Keys[len(native.Keys)-1] && !slices.Contains(native.Keys, key) {
							t.Errorf("%s: nonnative key %q; captured native keys %v", path+suffix, key, native.Keys)
						}
					}
				}
			}
		})
	}
}
