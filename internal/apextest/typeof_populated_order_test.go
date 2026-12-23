package apextest_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
)

func TestSavedStandardTypeofPopulatedOrder(t *testing.T) {
	cases := []struct {
		family, class, marker, method string
	}{
		// C lines 171255–171273 cover the direct projection.
		{"soql_identity_c14", "DootSoqlQ7TestB1031", "Q7.valid", "valid"},
		// C lines 87173–87191 cover FORMAT(CreatedDate).
		{"soql_identity_c14", "DootSoqlQ7TestB1031", "Q7.formatFunction", "formatFunction"},
		// C lines 83031–83049 and 79060–79078 cover an unselected ELSE.
		{"soql_locale_c14", "DootSoqlQ6TestB1031", "Q6.canonical", "canonical"},
		{"soql_locale_c14", "DootSoqlQ6TestB1031", "Q6.lowercase", "lowercase"},
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, tc := range cases {
			t.Run(api+"/"+tc.method, func(t *testing.T) {
				fixture := filepath.Join("testdata", "conformance", tc.family, "project", "force-app", "main", "default", "classes", tc.class+".cls")
				root := t.TempDir()
				c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api)))
				classPath := filepath.Join(root, "force-app", "main", "default", "classes", tc.class+".cls")
				c12WriteFile(t, classPath, c12Read(t, fixture))
				c12WriteFile(t, classPath+"-meta.xml", []byte(fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api)))
				index := c12LoadIndex(t, root)
				c12VerifyContext(t, index, tc.class, "", api)
				report := apextest.Run(index, apextest.Options{SelectedClasses: []string{tc.class}, SelectedMethod: tc.method, NoDiskCache: true, Parallelism: 1})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
					t.Fatal("expected one saved Apex test")
				}
				raw, err := c12CapturePayload(report.Suites[0].Cases[0], tc.class, tc.method, tc.marker)
				if err != nil {
					t.Fatal(err)
				}
				var capture struct {
					Status string
					Rows   []json.RawMessage
				}
				if err := json.Unmarshal(raw, &capture); err != nil || capture.Status != "observed" || len(capture.Rows) != 1 {
					t.Fatal("expected one observed TYPEOF row")
				}
				var row struct {
					ID, WhatID  string
					What        struct{ ID string }
					CreatedDate string
				}
				if err := json.Unmarshal(capture.Rows[0], &row); err != nil || !originalValid18(row.ID) ||
					!originalValid18(row.WhatID) || row.WhatID != row.What.ID || row.WhatID == row.ID {
					t.Fatal("invalid Task or Account identity")
				}
				formatted := ""
				if tc.method == "formatFunction" {
					if row.CreatedDate == "" {
						t.Fatal("missing formatted CreatedDate")
					}
					formatted = fmt.Sprintf(`,"CreatedDate":%q`, row.CreatedDate)
				}
				want := fmt.Sprintf(`{"What":{"Phone":"555","Id":%q},"WhatId":%q%s,"Id":%q}`, row.WhatID, row.WhatID, formatted, row.ID)
				if string(capture.Rows[0]) != want {
					t.Fatal("expected What, WhatId, optional CreatedDate, and Id, with Phone before the parent Id")
				}
			})
		}
	}
}
