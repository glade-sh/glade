package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

const (
	gmSub    = "public class GmSub { public static Integer two() {\n  Integer x = 1;\n  return x + 1;\n} }"
	gmOther  = "public class GmOther { public static Integer three() {\n  Integer x = 2;\n  return x + 1;\n} }"
	gmPass   = "@IsTest private class GmSubTest { @IsTest static void passes() { System.assertEquals(2, GmSub.two()); } }"
	gmFail   = "@IsTest private class GmSubTest {\n  @IsTest static void passes() { System.assertEquals(2, GmSub.two()); }\n  @IsTest static void failsAssert() { System.assertEquals(3, GmSub.two(), 'gm expected'); }\n  @IsTest static void throwsError() { Integer[] a = new Integer[]{}; Integer b = a[0]; }\n}"
	gmOnly   = "@IsTest private class GmOnlyTest { @IsTest static void passes() {} }"
	gmPartOf = "public class GmPart { public static Integer f(Boolean b) {\n  Integer x = 0;\n  if (b) {\n    x = 1;\n    x = 2;\n    x = 3;\n  }\n  return x;\n} }"
)

// The package of each captured case (metadata_deploy_run_tests/org.tsv).
func deployRunTestPackage(name string) map[string]string {
	good := map[string]string{"GmSub": gmSub, "GmSubTest": gmPass}
	switch name {
	case "fail", "real_fail":
		return map[string]string{"GmSub": gmSub, "GmSubTest": gmFail}
	case "unselected":
		return map[string]string{"GmSub": gmSub, "GmSubTest": gmPass, "GmUnselectedTest": "@IsTest private class GmUnselectedTest { @IsTest static void mustNotRun() { System.assert(false, 'unselected'); } }"}
	case "one_uncovered":
		return map[string]string{"GmSub": gmSub, "GmOther": gmOther, "GmSubTest": gmPass}
	case "org_test_no_apex_in_package", "absent_no_apex", "orgfail_no_apex":
		return nil
	case "test_only_package":
		return map[string]string{"GmOnlyTest": gmOnly}
	case "compile_error":
		return map[string]string{"GmSub": "public class GmSub { public static Integer two() { return nope; } }", "GmSubTest": gmPass}
	case "partial":
		return map[string]string{"GmPart": gmPartOf, "GmPartTest": "@IsTest private class GmPartTest { @IsTest static void passes() { GmPart.f(false); } }"}
	case "mixed_one_low":
		big := "public class GmBig { public static Integer f() {\n"
		for i := range 30 {
			big += fmt.Sprintf("  Integer a%d = 0;\n", i)
		}
		return map[string]string{"GmSub": gmSub, "GmOther": gmOther, "GmBig": big + "  return 0;\n} }", "GmSubTest": "@IsTest private class GmSubTest { @IsTest static void passes() { GmSub.two(); GmBig.f(); } }"}
	case "two_named":
		return map[string]string{"GmSub": gmSub, "GmOther": gmOther, "GmSubTest": gmPass, "GmOtherTest": "@IsTest private class GmOtherTest { @IsTest static void passes() { GmOther.three(); } }"}
	case "fail_and_low":
		return map[string]string{"GmSub": gmSub, "GmOther": gmOther, "GmSubTest": gmFail}
	case "real_low":
		return map[string]string{"GmOther": gmOther, "GmOnlyTest": gmOnly}
	}
	return good
}

func deployRunTestBody(t *testing.T, api, options string, classes map[string]string) []byte {
	t.Helper()
	if len(classes) == 0 {
		return deployPackageBody(t, api, options, nil, nil, map[string]string{"GmRes": "x"})
	}
	return deployPackageBody(t, api, options, classes, nil, nil)
}

func deployPackageBody(t *testing.T, api, options string, classes, triggers, resources map[string]string, inactive ...string) []byte {
	t.Helper()
	const ns = "http://soap.sforce.com/2006/04/metadata"
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	write := func(name, content string) {
		file, err := zw.Create(name)
		if err == nil {
			_, err = file.Write([]byte(content))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	types := ""
	for _, group := range []struct {
		kind, dir, ext string
		files          map[string]string
	}{
		{"ApexClass", "classes", ".cls", classes},
		{"ApexTrigger", "triggers", ".trigger", triggers},
		{"StaticResource", "staticresources", ".resource", resources},
	} {
		if len(group.files) == 0 {
			continue
		}
		members := ""
		for name, source := range group.files {
			members += "<members>" + name + "</members>"
			file := group.dir + "/" + name + group.ext
			write(file, source)
			meta := "<apiVersion>" + api + "</apiVersion><status>Active</status>"
			if group.kind == "ApexTrigger" && slices.Contains(inactive, name) {
				meta = "<apiVersion>" + api + "</apiVersion><status>Inactive</status>"
			}
			if group.kind == "StaticResource" {
				meta = "<cacheControl>Private</cacheControl><contentType>text/plain</contentType>"
			}
			write(file+"-meta.xml", "<"+group.kind+` xmlns="`+ns+`">`+meta+"</"+group.kind+">")
		}
		types += "<types>" + members + "<name>" + group.kind + "</name></types>"
	}
	write("package.xml", `<Package xmlns="`+ns+`">`+types+`<version>`+api+`</version></Package>`)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	body.WriteString("--B\r\nContent-Disposition: form-data; name=\"json\"\r\nContent-Type: application/json\r\n\r\n{\"deployOptions\":" + options + "}")
	body.WriteString("\r\n--B\r\nContent-Disposition: form-data; name=\"file\"; filename=\"d.zip\"\r\nContent-Type: application/zip\r\n\r\n")
	body.Write(archive.Bytes())
	body.WriteString("\r\n--B--\r\n")
	return body.Bytes()
}

// The org of the capture already held these classes.
func deployRunTestServer(t *testing.T) *gatePageState {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	for name, source := range map[string]string{
		"GmOrgSubject":  "public class GmOrgSubject { public static Integer one() { return 1; } }",
		"GmOrgTest":     "@IsTest private class GmOrgTest { @IsTest static void orgPasses() { System.assertEquals(1, GmOrgSubject.one()); } }",
		"GmOrgFailTest": "@IsTest private class GmOrgFailTest { @IsTest static void orgFails() { System.assert(false, 'org'); } }",
	} {
		writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), source)
		writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"), `<ApexClass><apiVersion>62.0</apiVersion></ApexClass>`)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := schema.LoadProject(p); err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	s := &gatePageState{server: NewWithSource(&org, source)}
	t.Cleanup(func() { s.server.Close() })
	return s
}

// deployRunTestAnswer renders one answer in the columns of org.tsv.
func deployRunTestAnswer(t *testing.T, s *gatePageState, api string, body []byte) string {
	t.Helper()
	base := gateBase(strings.TrimSuffix(api, ".0")) + "metadata/deployRequest"
	post := s.send("POST", base, body, map[string]string{"Content-Type": "multipart/form-data; boundary=B"})
	columns := make([]string, 9) // http status tests successes failures coverage warnings componentErrors refusal
	columns[0] = fmt.Sprint(post.code)
	if post.code != 201 {
		var refusal []salesforceError
		if err := json.Unmarshal(post.raw, &refusal); err != nil || len(refusal) == 0 {
			t.Fatalf("HTTP %d %s", post.code, post.raw)
		}
		columns[8] = refusal[0].ErrorCode + ": " + refusal[0].Message
		return strings.Join(columns, "\t")
	}
	var created struct{ ID string }
	if err := json.Unmarshal(post.raw, &created); err != nil {
		t.Fatal(err)
	}
	get := s.send("GET", base+"/"+created.ID+"?includeDetails=true", nil, nil)
	type row struct {
		Name, MethodName, Message, StackTrace string
		NumLocations, NumLocationsNotCovered  int
	}
	var poll struct {
		DeployResult struct {
			Status                                                                          string
			NumberTestsTotal, NumberTestsCompleted, NumberTestErrors, NumberComponentErrors int
			Details                                                                         struct {
				RunTestResult struct {
					Successes, Failures, CodeCoverage, CodeCoverageWarnings []row
				}
			}
		}
	}
	if err := json.Unmarshal(get.raw, &poll); err != nil {
		t.Fatalf("poll HTTP %d %s", get.code, get.raw)
	}
	result := poll.DeployResult
	join := func(rows []row, text func(row) string) string {
		var out []string
		for _, r := range rows {
			out = append(out, text(r))
		}
		sort.Strings(out)
		return strings.Join(out, ";")
	}
	tests := result.Details.RunTestResult
	columns[1] = result.Status
	columns[2] = fmt.Sprintf("%d/%d/%d", result.NumberTestsTotal, result.NumberTestsCompleted, result.NumberTestErrors)
	columns[3] = join(tests.Successes, func(r row) string { return r.Name + "." + r.MethodName })
	columns[4] = join(tests.Failures, func(r row) string { return r.Name + "." + r.MethodName + "|" + r.Message + "|" + r.StackTrace })
	columns[5] = join(tests.CodeCoverage, func(r row) string {
		return fmt.Sprintf("%s:%d/%d", r.Name, r.NumLocationsNotCovered, r.NumLocations)
	})
	columns[6] = join(tests.CodeCoverageWarnings, func(r row) string { return r.Name + ": " + r.Message })
	columns[7] = fmt.Sprint(result.NumberComponentErrors)
	return strings.ReplaceAll(strings.Join(columns, "\x00"), "\n", "\\n")
}

// NATIVE Metadata REST deploy with named tests metadata_deploy_run_tests/org.tsv
func TestMetadataDeployRunTestsNative(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", "metadata_deploy_run_tests", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n")[1:] {
		fields := strings.Split(line, "\t")
		api, name, options := fields[0], fields[1], fields[2]
		t.Run(fmt.Sprintf("%s/%s", api, name), func(t *testing.T) {
			s := deployRunTestServer(t)
			got := strings.ReplaceAll(deployRunTestAnswer(t, s, api, deployRunTestBody(t, api, options, deployRunTestPackage(name))), "\x00", "\t")
			want := strings.Join(fields[3:], "\t")
			if got != want {
				t.Errorf("org.tsv:%d\n got %q\nwant %q", i+2, got, want)
			}
		})
	}
}
