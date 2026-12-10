package server

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSOAPApexSingleUnitProfileNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/native-capture/44626d86c3f1/"
	for _, major := range []string{"62", "67", "68"} {
		t.Run(major, func(t *testing.T) {
			p, err := project.Load(dir + "api" + major)
			if err != nil {
				t.Fatal(err)
			}
			org := testOrg()
			h := New(&org)
			defer h.Close()
			h.SetProjectIndex(typesys.Build(p, schema.Schema{}))
			for _, shape := range []string{"SINGLE", "CHAIN", "WRAPPER"} {
				t.Run(shape, func(t *testing.T) {
					data, err := os.ReadFile(dir + "anonymous" + major + "-" + shape + ".json")
					if err != nil {
						t.Fatal(err)
					}
					var capture struct {
						Result struct {
							Compiled, Success bool
							Logs              string
						}
					}
					if err := json.Unmarshal(data, &capture); err != nil {
						t.Fatal(err)
					}
					want, err := apexlog.Parse(strings.NewReader(capture.Result.Logs))
					if err != nil || !capture.Result.Compiled || !capture.Result.Success || want.AnonymousApex == "" || want.APIVersion != major+".0" {
						t.Fatal("invalid native profile capture")
					}
					raw := soapAnonymousDebugLog(t, h, want.APIVersion, "DEBUGONLY", want.AnonymousApex)
					got, err := apexlog.Parse(strings.NewReader(raw))
					if err != nil {
						t.Fatal(err)
					}
					debug := func(log apexlog.Log) []string {
						var entries []string
						for _, entry := range log.Entries {
							if entry.Kind == apexlog.EntryUserDebug {
								entries = append(entries, entry.Payload)
							}
						}
						return entries
					}
					if events := debug(want); len(events) != 1 || !slices.Equal(debug(got), events) {
						t.Errorf("SOAP debug entries = %v, want %v", debug(got), events)
					}
					if shape != "SINGLE" {
						return
					}
					for _, name := range []string{"Maximum CPU time", "Maximum heap size"} {
						i := slices.IndexFunc(want.Limits, func(l apexlog.LimitUsage) bool { return l.Name == name })
						if i < 0 || !slices.Contains(got.Limits, want.Limits[i]) {
							t.Errorf("SOAP %s differs from native SINGLE capture", name)
						}
					}
				})
			}
		})
	}
}

func TestSOAPApexDebugOnlyGovernorCounters(t *testing.T) {
	org := testOrg()
	const event, behavior = "ProfileProbe__e", "PublishImmediately"
	org.Objects[event] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: event, KeyPrefix: "e01", Metadata: map[string]string{"publishBehavior": behavior}},
		Records:    map[storage.ID]storage.Record{},
	}
	h := New(&org)
	defer h.Close()
	h.SetProjectIndex(typesys.Index{Objects: []schema.Object{{Name: event, PublishBehavior: behavior}}})
	h.LimitCaps, _ = vm.LimitCapsForProfile("default")
	h.LimitCaps.Queries, h.LimitCaps.SOSLQueries, h.LimitCaps.PublishImmediateDML = 7, 11, 13

	raw := soapAnonymousDebugLog(t, h, "68.0", "DEBUGONLY", `
		List<List<SObject>> hits = Search.query('FIND {probe} RETURNING Account(Id)');
		EventBus.publish(new ProfileProbe__e());
		System.assertEquals(1, Limits.getSoslQueries());
		System.assertEquals(11, Limits.getLimitSoslQueries());
		System.assertEquals(7, Limits.getLimitQueries());
		System.assertEquals(1, Limits.getPublishImmediateDML());
		System.assertEquals(13, Limits.getLimitPublishImmediateDML());
	`)
	for _, line := range []string{
		"Number of SOQL queries: 0 out of 7",
		"Number of SOSL queries: 1 out of 11",
		"Number of Publish Immediate DML: 1 out of 13",
	} {
		if !strings.Contains(raw, "\n  "+line+"\n") {
			t.Errorf("SOAP profile is missing %q", line)
		}
	}
}
