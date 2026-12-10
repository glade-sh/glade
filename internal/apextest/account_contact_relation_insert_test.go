package apextest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/gladecli"
	"github.com/glade-sh/glade/internal/testreport"
)

type accountContactRelationProbe struct {
	name   string
	prefix string
	api    string
}

func TestAccountContactRelationInsertNativeRoutes(t *testing.T) {
	runAccountContactRelationNativeRoutes(t, []string{"project"}, []accountContactRelationProbe{
		{name: "probe", prefix: "ACR|"},
		{name: "timing", prefix: "OBS "},
		{name: "partial", prefix: "OBS "},
		{name: "upsert", prefix: "OBS "},
		{name: "RelationAccountTest.observe"},
	})
}

func TestAccountContactRelationReviewNativeRoutes(t *testing.T) {
	runAccountContactRelationNativeRoutes(t, []string{"review_project"}, []accountContactRelationProbe{
		{name: "lifecycle", prefix: "ACRLIFE "},
		{name: "limits", prefix: "ACRLIMIT "},
		{name: "transitions", prefix: "ACRTRANS "},
		{name: "failure", prefix: "ACRFAIL "},
		{name: "inactive", prefix: "ACRINACTIVE ", api: "68.0"},
		{name: "ACRLifecycleTest.observe"},
		{name: "ACRLifecycleTest.limits"},
		{name: "ACRReviewNativeTest.transitions"},
		{name: "ACRReviewNativeTest.failure"},
	})
	runAccountContactRelationNativeRoutes(t, []string{"review_project", "review_validation"}, []accountContactRelationProbe{
		{name: "validation", prefix: "ACRVAL "},
		{name: "ACRValidationTest.observe"},
	})
}

func TestGeneratedAccountContactRelationPrimaryPairNativeConformance(t *testing.T) {
	runAccountContactRelationNativeRoutes(t, []string{"direct_project"}, []accountContactRelationProbe{
		{name: "direct", prefix: "ACRDIRECT "},
		{name: "GeneratedRelationTest.observe"},
	})
}

func runAccountContactRelationNativeRoutes(t *testing.T, projects []string, probes []accountContactRelationProbe) {
	t.Helper()
	const fixture = "testdata/conformance/account_contact_relation_insert"
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	rows := strings.Split(strings.TrimSpace(read(filepath.Join(fixture, "org.tsv"))), "\n")
	if rows[0] != "api\troute\tprobe\tobservation" {
		t.Fatal("unexpected native account relation header")
	}
	observations := make(map[[2]string][]string)
	for _, row := range rows[1:] {
		fields := strings.Split(row, "\t")
		if len(fields) != 4 {
			t.Fatalf("invalid native account relation row %q", row)
		}
		api, probe := fields[0], fields[2]
		key := [2]string{api, probe}
		observations[key] = append(observations[key], fields[3])
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		root := t.TempDir()
		for _, project := range projects {
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, project))); err != nil {
				t.Fatal(err)
			}
		}
		if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			if strings.HasSuffix(path, "-meta.xml") || entry.Name() == "sfdx-project.json" {
				source := strings.NewReplacer("68.0", api, "67.0", api).Replace(read(path))
				return os.WriteFile(path, []byte(source), 0644)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		for _, probe := range probes {
			if probe.api != "" && api != probe.api {
				continue
			}
			t.Run(api+"/"+probe.name, func(t *testing.T) {
				want := observations[[2]string{api, probe.name}]
				if len(want) == 0 {
					t.Fatal("missing native rows")
				}
				var stdout, stderr bytes.Buffer
				if class, method, named := strings.Cut(probe.name, "."); named {
					args := []string{"test", "--project", root, "--class", class, "--method", method, "--no-serve", "--no-cache", "--limit-mode", "strict", "--json"}
					if code := gladecli.Run(context.Background(), args, &stdout, &stderr); code != 0 {
						t.Fatalf("named test: %s %s", &stdout, &stderr)
					}
					var run struct {
						Data testreport.Run `json:"data"`
					}
					err := json.Unmarshal(stdout.Bytes(), &run)
					if err != nil || run.Data.Summary().Passed != 1 || run.Data.Summary().Total != 1 || !slices.Equal(want, []string{"Passed"}) {
						t.Fatalf("named test: %v %s", err, &stdout)
					}
					return
				}
				source := read(filepath.Join(fixture, probe.name+".apex"))
				args := []string{"exec", "--project", root, "--dry-run", "--limit-mode", "strict", source}
				if code := gladecli.Run(context.Background(), args, &stdout, &stderr); code != 0 {
					t.Fatalf("anonymous Apex: %s %s", &stdout, &stderr)
				}
				prefix := "USER_DEBUG " + probe.prefix
				var got []string
				for line := range strings.SplitSeq(stdout.String(), "\n") {
					if v, ok := strings.CutPrefix(strings.TrimSpace(line), prefix); ok {
						got = append(got, v)
					}
				}
				if probe.name == "probe" {
					// The relationship query has no ordering clause.
					slices.Sort(want)
					slices.Sort(got)
				}
				if !slices.Equal(got, want) {
					t.Fatalf("got %q\nwant %q", got, want)
				}
			})
		}
	}
}
