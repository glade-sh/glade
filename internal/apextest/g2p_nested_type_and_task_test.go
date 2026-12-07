package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGateTwoNestedTypeAndTaskDescribe(t *testing.T) {
	const conformance = "testdata/conformance/"
	const taskBaseline = conformance + "task-what-reference-prefix"
	scratch := vmCoreNeighborSource(t, taskBaseline, "project-scratch-def.json")
	plain := map[string]string{}
	for _, r := range readVMCoreNativeTSV(t, taskBaseline+"/r3g5-5", "org.tsv")[1:] {
		targets := strings.Split(r[5], ",")
		if len(targets) <= 10 {
			t.Fatalf("short Task.WhatId native vector at %s", r[1])
		}
		plain[r[1]] = "(" + strings.Join(targets[:10], ", ") + ", ...)"
	}
	for _, fixture := range []struct {
		family, sources, class, helper, suffix string
		ids                                    []string
	}{
		{"g2p_nested_type", "type-lookup-namespace/r3g5-2", "G5Lookup", "G5LookupHelper", "Probe", []string{"R3G5-1", "R3G5-3"}},
		{"g2p_task_whatid", "g2p_task_whatid", "G5Task", "G5TaskHelper", "Version", []string{"R3G5-4", "R3G5-6"}},
	} {
		dir := conformance + fixture.family
		rows := readVMCoreNativeTSV(t, dir, "org.tsv")[1:]
		if len(rows) != len(fixture.ids) {
			t.Fatalf("%s: got %d native rows, want %d", dir, len(rows), len(fixture.ids))
		}
		sources := conformance + fixture.sources
		suite := vmCoreNeighborSource(t, sources, fixture.class+fixture.suffix+".cls")
		helper := vmCoreNeighborSource(t, sources, fixture.helper+fixture.suffix+".cls")
		for i, row := range rows {
			if len(row) != 4 || row[0] != fixture.ids[i] || row[1] != "istest" {
				t.Fatalf("invalid native row %q", row)
			}
			for _, api := range gateTwoReflectionAPIs(t, row[2]) {
				major := strings.TrimSuffix(api, ".0")
				class := fixture.class + major
				var methods []string
				outcome := row[3]
				switch row[0] {
				case "R3G5-1":
					methods = []string{"reserved"}
				case "R3G5-3":
					methods = []string{"token"}
					outcome = strings.ReplaceAll(outcome, "<major>", major)
				case "R3G5-4":
					methods = []string{"prefix"}
					outcome = strings.TrimPrefix(outcome, "Displayed prefix ")
				case "R3G5-6":
					methods = []string{"dynamicToken", "namedHelper"}
					if !strings.Contains(outcome, "Dynamic token and named helper match the direct displayed prefix in the plain shape") || plain[api] == "" {
						t.Fatalf("missing plain native comparison at %s", api)
					}
					outcome = plain[api]
				}
				names := strings.NewReplacer(fixture.class+fixture.suffix, class, fixture.helper+fixture.suffix, fixture.helper+major)
				for _, method := range methods {
					t.Run(row[0]+"/"+method+"/"+api, func(t *testing.T) {
						t.Logf("NATIVE %s %s/org.tsv:%d %s %s", method, dir, i+2, row[1], api)
						runVMCoreSavedTestWithProject(t, class+".cls", []byte(names.Replace(string(suite))), scratch, api, vmCoreNeighborAssert(method, "G5|", outcome), func(root string) {
							path := filepath.Join(root, "force-app/main/default/classes", fixture.helper+major+".cls")
							writeFile(t, path, names.Replace(string(helper)))
							writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
						})
					})
				}
			}
		}
	}
}

func gateTwoReflectionAPIs(t *testing.T, spec string) []string {
	t.Helper()
	var apis []string
	for _, part := range strings.Split(spec, ", ") {
		first, last, span := strings.Cut(part, "-")
		if !span {
			last = first
		}
		lo, errLo := strconv.Atoi(strings.TrimSuffix(first, ".0"))
		hi, errHi := strconv.Atoi(strings.TrimSuffix(last, ".0"))
		if errLo != nil || errHi != nil || lo < 50 || hi > 68 || lo > hi {
			t.Fatalf("invalid native API range %q", spec)
		}
		for n := lo; n <= hi; n++ {
			api := fmt.Sprintf("%d.0", n)
			if slices.Contains(apis, api) {
				t.Fatalf("duplicate native API in %q", spec)
			}
			apis = append(apis, api)
		}
	}
	return apis
}
