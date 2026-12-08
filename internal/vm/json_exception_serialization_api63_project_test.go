package vm_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Apex versioned behavior changes, Version 63.0: "In API version 63.0 and
// later, JSON serialization of custom exceptions and most built-in exceptions
// isn't supported. Attempting to serialize an exception throws an error: Type
// unsupported in JSON: MyException." The gate reads the saved class API of the
// method that calls JSON.serialize. The 62.0 side is the legacy behavior the
// same page implies for earlier versions; a native capture can still refine
// it later. A plain map round-trip is the control at both versions.
func TestExceptionJSONSerializationAPI63BoundaryProject(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	for _, lane := range []struct {
		api    string
		expect string
	}{
		{api: "62.0", expect: "SERIALIZED"},
		{api: "63.0", expect: "JSON_EXCEPTION:Type unsupported in JSON: ProbeException"},
	} {
		t.Run(lane.api, func(t *testing.T) {
			root := t.TempDir()
			probe := fmt.Sprintf(`@IsTest
private class GladeJsonExceptionBoundaryProbe {
 @IsTest static void serializeOutcome() {
  String observed;
  try {
   String encoded = JSON.serialize(new ProbeException('fixture-only'));
   observed = String.isBlank(encoded) ? 'EMPTY' : 'SERIALIZED';
  } catch (System.JSONException e) {
   observed = 'JSON_EXCEPTION:' + e.getMessage();
  }
  System.assertEquals('%s', observed);
 }
 @IsTest static void plainMapControl() {
  String encoded = JSON.serialize(new Map<String, String>{'message'=>'fixture-only'});
  Map<String, Object> decoded = (Map<String, Object>) JSON.deserializeUntyped(encoded);
  System.assertEquals('fixture-only', decoded.get('message'));
 }
}`, lane.expect)
			files := map[string]string{
				"sfdx-project.json": fmt.Sprintf(`{"namespace":"","sourceApiVersion":"%s","packageDirectories":[{"path":"force-app","default":true}]}`, lane.api),
				"force-app/main/default/classes/ProbeException.cls":                           "public class ProbeException extends Exception {}",
				"force-app/main/default/classes/ProbeException.cls-meta.xml":                  fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, lane.api),
				"force-app/main/default/classes/GladeJsonExceptionBoundaryProbe.cls":          probe,
				"force-app/main/default/classes/GladeJsonExceptionBoundaryProbe.cls-meta.xml": fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, lane.api),
			}
			for name, content := range files {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			r := apextest.Run(typesys.Build(p, s), apextest.Options{NoDiskCache: true})
			if got := r.Summary(); got.Total != 2 || got.Passed != 2 || got.Errors != 0 {
				t.Fatalf("exception serialization boundary at %s: %+v; failures: %+v", lane.api, got, r)
			}
		})
	}
}
