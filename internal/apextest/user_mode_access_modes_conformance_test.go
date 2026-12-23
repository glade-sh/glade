package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// Access checks of queries by a System.runAs user who cannot read some fields:
// aggregate functions, every clause position and the USER_MODE, SYSTEM_MODE,
// SECURITY_ENFORCED and default modes, through static SOQL, Database.query,
// Database.countQuery and the AccessLevel forms. Ag7Text runs the 104 query
// shapes of user_mode_inaccessible_shapes as Database.query with WITH USER_MODE
// in the text. See testdata/conformance/user_mode_access_modes/RUN-FACTS.txt.
func TestUserModeAccessModesNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "user_mode_access_modes")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "apis,class,case,observation")
	for _, api := range []string{"50.0", "56.0", "57.0", "60.0", "61.0", "62.0", "63.0", "67.0", "68.0"} {
		major := strings.TrimSuffix(api, ".0")
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			want := map[string]map[string]string{}
			for _, row := range rows {
				for _, v := range strings.Split(row[0], " ") {
					if _, err := strconv.Atoi(v); err != nil {
						t.Fatalf("bad API list %q", row[0])
					}
					if v != major {
						continue
					}
					if want[row[1]] == nil {
						want[row[1]] = map[string]string{}
					}
					want[row[1]][row[2]] = row[3]
				}
			}
			for _, class := range userModeAccessClasses {
				if !strings.Contains(userModeAccessCaptured[class], major) {
					continue
				}
				cases := want[class]
				if len(cases) == 0 {
					t.Fatalf("no native rows for %s at %s", class, api)
				}
				t.Run(class, func(t *testing.T) {
					root := inaccessibleShapesProject(t, dir, api)
					// A class not captured at this version is left out: static
					// WITH SECURITY_ENFORCED does not compile at 67 and 68.
					for _, other := range userModeAccessClasses {
						if strings.Contains(userModeAccessCaptured[other], major) {
							continue
						}
						for _, suffix := range []string{".cls", ".cls-meta.xml"} {
							if err := os.Remove(filepath.Join(root, "force-app", "main", "default", "classes", other+suffix)); err != nil {
								t.Fatal(err)
							}
						}
					}
					index := loadTestIndex(t, root)
					if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
						t.Fatalf("native source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
					}
					report := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
					if len(report.Suites) != 1 {
						t.Fatalf("expected fixture class: %+v", report.Summary())
					}
					got := map[string]string{}
					for _, c := range report.Suites[0].Cases {
						if c.Problem == nil {
							t.Fatalf("%s: missing capture assertion", c.MethodName)
						}
						_, body, found := strings.Cut(c.Problem.Message, "CAPTURE\n")
						if !found {
							t.Fatalf("%s: %s: %s", c.MethodName, c.Problem.Type, c.Problem.Message)
						}
						for _, line := range strings.Split(body, "\n") {
							if key, value, ok := strings.Cut(line, "="); ok {
								got[key] = value
							}
						}
					}
					var diff []string
					for key, value := range cases {
						// The record owner's name differs between orgs.
						if key == "own_max_eq" && got[key] == "ok 1 t=System User" {
							continue
						}
						if slices.Contains(userModeAccessOpen[class], key) {
							continue
						}
						if got[key] != value {
							diff = append(diff, fmt.Sprintf("%s\n  native=%s\n  Glade =%s", key, value, got[key]))
						}
					}
					if len(diff) != 0 {
						t.Fatalf("%d of %d differ:\n%s", len(diff), len(cases), strings.Join(diff, "\n"))
					}
				})
			}
		})
	}
}

var userModeAccessClasses = []string{"Ag7Text", "Ag7Agg", "Ag7Mode", "Ag7Binds", "Ag7Loc", "Ag7LocA", "Ag7Admin", "Ag7AdminPs",
	"Ag7Se", "Ag7SeAgg", "Ag7Dot", "Ag7SeB", "Ag7SeAd", "Ag7Poly", "Ag7Np", "Ag7Lab", "Ag7Path", "Ag7PathS", "Ag7Mc", "Ag7McS"}

// userModeAccessCaptured lists the major API versions captured for each class.
var userModeAccessCaptured = map[string]string{
	"Ag7Text": "50 56 60 61 62 67 68", "Ag7Agg": "50 56 60 61 62 67 68", "Ag7Mode": "50 56 60 61 62 67 68",
	"Ag7Binds": "50 57 60 61 62", "Ag7Loc": "50 57 60 61 62 63 67 68", "Ag7LocA": "50 57 60 61 62 63 67 68",
	"Ag7Admin": "50 57 60 61 62", "Ag7AdminPs": "50 57 60 61 62",
	"Ag7Se": "50 56 60 61 62", "Ag7SeAgg": "50 56 60 61 62 67 68",
	"Ag7Dot": "50 61 62 68", "Ag7SeB": "50 61 62 68", "Ag7SeAd": "50 61 62 68", "Ag7Poly": "50 61 62", "Ag7Np": "50 61 62 67 68", "Ag7Lab": "50 61 62 67 68",
	"Ag7Path": "50 61 62 67 68", "Ag7PathS": "50 61 62 67 68", "Ag7Mc": "50 61 62 67 68", "Ag7McS": "50 61 62 67 68",
}

// userModeAccessOpen names captured cases that differ for a reason other than
// an access check; most differ WITH SYSTEM_MODE too. convertCurrency answers in an org
// without multiple currencies (c_*), FORMAT and convertCurrency do not take an
// aggregate (f_max*, c_max*, c_fmtmax*), a group that is not selected appears
// in the result (d_*grp*, g_seldl), and d_tz holds the day of the capture.
var userModeAccessOpen = map[string][]string{
	"Ag7Path":  {"c_cur_u", "c_curok_u", "c_dl_u", "c_max_u", "f_maxok_u"},
	"Ag7PathS": {"c_cur_s", "c_curok_s", "c_dl_s", "c_max_s", "f_max_s", "f_maxok_s", "f_maxown_s", "d_grponly_s", "g_seldl_s"},
	"Ag7Mc":    {"c_max_u", "c_fmtmax_u", "d_tz_u"},
	"Ag7McS":   {"c_max_s", "c_fmtmax_s", "d_tz_s", "d_owngrp_s"},
}
