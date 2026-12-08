package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestG2PAddressNativeConformance(t *testing.T) {
	const topic = "g2p_address"
	rows := g2pTopicRows(t, topic)
	retries := map[string]map[string]string{}
	for _, row := range g2pTopicRows(t, "g2p_address_followup") {
		retries[row["id"]+"@"+row["api"]] = row
	}
	if len(rows) != 684 {
		t.Fatalf("expected 36 Address cases at each of 19 APIs, got %d rows", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			index := loadTestIndex(t, g2pProject(t, topic, api))
			diagnostics := g2pIndexDiagnostics(index)
			seen := map[string]bool{}
			for line, row := range rows {
				if row["api"] != api {
					continue
				}
				id := row["id"]
				if seen[id] {
					t.Fatalf("duplicate Address case %s at API %s", id, api)
				}
				seen[id] = true
				t.Run(id, func(t *testing.T) {
					offset := strings.LastIndex(id, "_")
					class, route := "Pb_"+id[:offset], id[offset+1:]
					want := strings.ReplaceAll(row["outcome"], "&#124;", "|")
					cite := fmt.Sprintf("NATIVE %s testdata/conformance/%s/org.tsv:%d %s %s", id, topic, line+2, row["route"], api)
					if row["compiled"] == "" {
						retry := retries[id+"@"+api]
						if retry == nil || retry["route"] != row["route"] || retry["compiled"] == "" {
							t.Fatalf("%s has no native retry", cite)
						}
						want = retry["outcome"]
					}
					got := ""
					if route != "anon" {
						for _, diagnostic := range diagnostics {
							if strings.HasPrefix(diagnostic, class+": ") || strings.HasPrefix(diagnostic, class+"_T: ") {
								got = diagnostic
								break
							}
						}
					}
					if got == "" && route == "test" {
						got = g2pIsTestObservation(t, index, class+"_T")
					} else if got == "" {
						path := filepath.Join("testdata/conformance", topic, "project", fmt.Sprintf("%s__%d.apex", id, major))
						source, err := os.ReadFile(path)
						if err != nil {
							t.Fatal(err)
						}
						// Saved capture drivers reference a version-specific deployment
						// alias. The local class uses the same body and source version.
						body := strings.ReplaceAll(string(source), fmt.Sprintf("%s_%d.run()", class, major), class+".run()")
						got = g2pAnonSourceObservation(t, index, body, api)
					}
					if got != want {
						t.Errorf("%s\nGlade  %s\nnative %s", cite, got, want)
					}
				})
			}
			if len(seen) != 36 {
				t.Fatalf("expected 36 Address cases at API %s, got %d", api, len(seen))
			}
		})
	}
}

func TestG2PAddressFollowupNativeConformance(t *testing.T) {
	const topic = "g2p_address_followup"
	rows := g2pTopicRows(t, topic)
	apis := []string{"default"}
	for major := 50; major <= 68; major++ {
		apis = append(apis, fmt.Sprintf("%d.0", major))
	}
	for _, api := range apis {
		projectAPI, sourceAPI := api, api
		if api == "default" {
			projectAPI, sourceAPI = "68.0", ""
		}
		t.Run(api, func(t *testing.T) {
			index := loadTestIndex(t, g2pProject(t, topic, projectAPI))
			seen := map[string]bool{}
			for line, row := range rows {
				if row["api"] != api {
					continue
				}
				id := row["id"]
				if seen[id] {
					t.Fatalf("duplicate supplemental Address case %s at API %s", id, api)
				}
				seen[id] = true
				t.Run(id, func(t *testing.T) {
					var got string
					switch id {
					case "vec_test":
						got = g2pIsTestObservation(t, index, "AddrProbeVecTest")
					case "methods_test":
						got = g2pIsTestObservation(t, index, "AddrProbeMethodsTest")
					case "origins_test":
						got = g2pIsTestObservation(t, index, "AddrProbeOriginsTest")
					case "cmp_getState_anon":
						got = g2pAnonObservation(t, index, topic, "cmp_getState_anon__61.apex", sourceAPI)
					default:
						got = g2pAnonObservation(t, index, topic, id+".apex", sourceAPI)
					}
					if got != row["outcome"] {
						t.Errorf("NATIVE %s testdata/conformance/%s/org.tsv:%d %s %s\nGlade  %s\nnative %s", id, topic, line+2, row["route"], api, got, row["outcome"])
					}
				})
			}
			wantCount := 6
			switch api {
			case "default":
				wantCount = 2
			case "61.0":
				wantCount++ // Retry the previously unavailable anonymous observation.
			case "62.0":
				wantCount += 7 // Three clone controls, three field-token routes, and one options control.
			case "67.0":
				wantCount += 6 // Three clone controls and three field-token routes.
			case "68.0":
				wantCount += 5 // Two clone projection controls and three field-token routes.
			}
			if len(seen) != wantCount {
				t.Fatalf("expected %d supplemental Address cases at API %s, got %d", wantCount, api, len(seen))
			}
		})
	}
}

// Compare the complete stored observations for the existing record-origin and
// SObject method captures, including each write's previous value.
func TestG2PAddressExistingNativeConformance(t *testing.T) {
	for _, probe := range []string{"15", "16"} {
		fixture := filepath.Join("testdata/conformance/address_location_review", "r3g5-"+probe)
		source, err := os.ReadFile(filepath.Join(fixture, probe+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		for line, row := range readAddressLocationR3G5Rows(t, fixture) {
			t.Run(row[0]+"/"+row[1], func(t *testing.T) {
				root := newAddressLocationR3G5Project(t, row[1])
				body := string(source)
				switch row[2] {
				case "anonymous":
					body = strings.Replace(body, "return JSON.serialize(observations);", "System.debug('OBS|' + JSON.serialize(observations));", 1)
				case "saved":
					writeAddressLocationR3G5Class(t, root, row[1], body)
					body = "System.debug('OBS|' + NeighborAddressProbe.observe());"
				default:
					t.Fatalf("unknown native route %q", row[2])
				}
				index := loadTestIndex(t, root)
				raw := g2pAnonSourceObservation(t, index, body, row[1])
				gotText, ok := strings.CutPrefix(raw, "OBS|")
				var got, want map[string]any
				if !ok || json.Unmarshal([]byte(gotText), &got) != nil || json.Unmarshal([]byte(row[5]), &want) != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("NATIVE %s %s/org.tsv:%d %s %s\nGlade  %s\nnative %s", row[0], fixture, line+2, row[2], row[1], raw, row[5])
				}
			})
		}
	}
}
