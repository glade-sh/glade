package sema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// These complete owned projects retain the declaring and caller component APIs.
// The declaring and caller versions both have to predate API 42.
// Runtime assertions stay in the versioned fixture; this gate checks compilation.
func TestStaticGetterExternalAssignmentComponentBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, fixture string
		floorWarnings int
		wantSuccess   bool
	}{
		{name: "static-getter-decl41-caller41-full-runtime", floorWarnings: 2, wantSuccess: true, fixture: `{
  "name": "static-getter-decl41-caller41-full-runtime",
  "apiVersion": "41.0",
  "project": {
    "sourceApiVersion": "41.0",
    "packageDirectories": [
      {
        "path": "force-app",
        "default": true
      }
    ]
  },
  "source": [
    {
      "path": "force-app/main/default/classes/GladeStaticFull41C41.cls",
      "content": "public class GladeStaticFull41C41 {\n public String marker;\n public static GladeStaticFull41C41 Instance { get { if (Instance == null) { Instance = new GladeStaticFull41C41(); } return Instance; } }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull41C41.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>41.0</apiVersion><status>Active</status></ApexClass>\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull41C41Proof.cls",
      "content": "@IsTest private class GladeStaticFull41C41Proof {\n @IsTest static void externalGetterAssignmentObserver() {\n  GladeStaticFull41C41 replacement = new GladeStaticFull41C41(); replacement.marker = 'owned-replacement';\n  GladeStaticFull41C41.Instance = replacement;\n  System.assertEquals('owned-replacement', GladeStaticFull41C41.Instance.marker); System.assert(GladeStaticFull41C41.Instance === replacement);\n }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull41C41Proof.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>41.0</apiVersion><status>Active</status></ApexClass>\n"
    }
  ],
  "command": {
    "kind": "test"
  },
  "expected": {
    "result": {
      "ok": true,
      "errors": 0,
      "failed": 0,
      "passed": 1,
      "total": 1
    }
  }
}
`},
		{name: "static-getter-decl24-caller41-full-runtime", floorWarnings: 2, wantSuccess: true, fixture: `{
  "name": "static-getter-decl24-caller41-full-runtime",
  "apiVersion": "41.0",
  "project": {
    "sourceApiVersion": "41.0",
    "packageDirectories": [
      {
        "path": "force-app",
        "default": true
      }
    ]
  },
  "source": [
    {
      "path": "force-app/main/default/classes/GladeStaticFull24C41.cls",
      "content": "public class GladeStaticFull24C41 {\n public String marker;\n public static GladeStaticFull24C41 Instance { get { if (Instance == null) { Instance = new GladeStaticFull24C41(); } return Instance; } }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull24C41.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>24.0</apiVersion><status>Active</status></ApexClass>\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull24C41Proof.cls",
      "content": "@IsTest private class GladeStaticFull24C41Proof {\n @IsTest static void externalGetterAssignmentObserver() {\n  GladeStaticFull24C41 replacement = new GladeStaticFull24C41(); replacement.marker = 'owned-replacement';\n  GladeStaticFull24C41.Instance = replacement;\n  System.assertEquals('owned-replacement', GladeStaticFull24C41.Instance.marker); System.assert(GladeStaticFull24C41.Instance === replacement);\n }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull24C41Proof.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>41.0</apiVersion><status>Active</status></ApexClass>\n"
    }
  ],
  "command": {
    "kind": "test"
  },
  "expected": {
    "result": {
      "ok": true,
      "errors": 0,
      "failed": 0,
      "passed": 1,
      "total": 1
    }
  }
}
`},
		{name: "static-getter-decl41-caller24-full-runtime", floorWarnings: 2, wantSuccess: true, fixture: `{
  "name": "static-getter-decl41-caller24-full-runtime",
  "apiVersion": "24.0",
  "project": {
    "sourceApiVersion": "24.0",
    "packageDirectories": [
      {
        "path": "force-app",
        "default": true
      }
    ]
  },
  "source": [
    {
      "path": "force-app/main/default/classes/GladeStaticFull41C24.cls",
      "content": "public class GladeStaticFull41C24 {\n public String marker;\n public static GladeStaticFull41C24 Instance { get { if (Instance == null) { Instance = new GladeStaticFull41C24(); } return Instance; } }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull41C24.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>41.0</apiVersion><status>Active</status></ApexClass>\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull41C24Proof.cls",
      "content": "@IsTest private class GladeStaticFull41C24Proof {\n @IsTest static void externalGetterAssignmentObserver() {\n  GladeStaticFull41C24 replacement = new GladeStaticFull41C24(); replacement.marker = 'owned-replacement';\n  GladeStaticFull41C24.Instance = replacement;\n  System.assertEquals('owned-replacement', GladeStaticFull41C24.Instance.marker); System.assert(GladeStaticFull41C24.Instance === replacement);\n }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticFull41C24Proof.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>24.0</apiVersion><status>Active</status></ApexClass>\n"
    }
  ],
  "command": {
    "kind": "test"
  },
  "expected": {
    "result": {
      "ok": true,
      "errors": 0,
      "failed": 0,
      "passed": 1,
      "total": 1
    }
  }
}
`},
		{name: "static-getter-decl24-caller42-external-only", floorWarnings: 2, fixture: `{
  "name": "static-getter-decl24-caller42-external-only",
  "apiVersion": "42.0",
  "project": {
    "sourceApiVersion": "42.0",
    "packageDirectories": [
      {
        "path": "force-app",
        "default": true
      }
    ]
  },
  "source": [
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary24C42.cls",
      "content": "public class GladeStaticBoundary24C42 {\n private static GladeStaticBoundary24C42 backing = new GladeStaticBoundary24C42();\n public static GladeStaticBoundary24C42 Instance { get { return backing; } }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary24C42.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>24.0</apiVersion><status>Active</status></ApexClass>\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary24C42Proof.cls",
      "content": "@IsTest private class GladeStaticBoundary24C42Proof {\n @IsTest static void externalAssignmentCompileObserver() {\n  GladeStaticBoundary24C42 replacement = new GladeStaticBoundary24C42();\n  GladeStaticBoundary24C42.Instance = replacement;\n }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary24C42Proof.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>42.0</apiVersion><status>Active</status></ApexClass>\n"
    }
  ],
  "command": {
    "kind": "check"
  },
  "expected": {
    "result": {
      "ok": true
    }
  }
}
`},
		{name: "static-getter-decl41-caller42-external-only", floorWarnings: 2, fixture: `{
  "name": "static-getter-decl41-caller42-external-only",
  "apiVersion": "42.0",
  "project": {
    "sourceApiVersion": "42.0",
    "packageDirectories": [
      {
        "path": "force-app",
        "default": true
      }
    ]
  },
  "source": [
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary41C42.cls",
      "content": "public class GladeStaticBoundary41C42 {\n private static GladeStaticBoundary41C42 backing = new GladeStaticBoundary41C42();\n public static GladeStaticBoundary41C42 Instance { get { return backing; } }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary41C42.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>41.0</apiVersion><status>Active</status></ApexClass>\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary41C42Proof.cls",
      "content": "@IsTest private class GladeStaticBoundary41C42Proof {\n @IsTest static void externalAssignmentCompileObserver() {\n  GladeStaticBoundary41C42 replacement = new GladeStaticBoundary41C42();\n  GladeStaticBoundary41C42.Instance = replacement;\n }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary41C42Proof.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>42.0</apiVersion><status>Active</status></ApexClass>\n"
    }
  ],
  "command": {
    "kind": "check"
  },
  "expected": {
    "result": {
      "ok": true
    }
  }
}
`},
		{name: "static-getter-decl42-caller24-external-only", floorWarnings: 2, fixture: `{
  "name": "static-getter-decl42-caller24-external-only",
  "apiVersion": "24.0",
  "project": {
    "sourceApiVersion": "24.0",
    "packageDirectories": [
      {
        "path": "force-app",
        "default": true
      }
    ]
  },
  "source": [
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C24.cls",
      "content": "public class GladeStaticBoundary42C24 {\n private static GladeStaticBoundary42C24 backing = new GladeStaticBoundary42C24();\n public static GladeStaticBoundary42C24 Instance { get { return backing; } }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C24.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>42.0</apiVersion><status>Active</status></ApexClass>\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C24Proof.cls",
      "content": "@IsTest private class GladeStaticBoundary42C24Proof {\n @IsTest static void externalAssignmentCompileObserver() {\n  GladeStaticBoundary42C24 replacement = new GladeStaticBoundary42C24();\n  GladeStaticBoundary42C24.Instance = replacement;\n }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C24Proof.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>24.0</apiVersion><status>Active</status></ApexClass>\n"
    }
  ],
  "command": {
    "kind": "check"
  },
  "expected": {
    "result": {
      "ok": true
    }
  }
}
`},
		{name: "static-getter-decl42-caller42-external-only", floorWarnings: 2, fixture: `{
  "name": "static-getter-decl42-caller42-external-only",
  "apiVersion": "42.0",
  "project": {
    "sourceApiVersion": "42.0",
    "packageDirectories": [
      {
        "path": "force-app",
        "default": true
      }
    ]
  },
  "source": [
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C42.cls",
      "content": "public class GladeStaticBoundary42C42 {\n private static GladeStaticBoundary42C42 backing = new GladeStaticBoundary42C42();\n public static GladeStaticBoundary42C42 Instance { get { return backing; } }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C42.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>42.0</apiVersion><status>Active</status></ApexClass>\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C42Proof.cls",
      "content": "@IsTest private class GladeStaticBoundary42C42Proof {\n @IsTest static void externalAssignmentCompileObserver() {\n  GladeStaticBoundary42C42 replacement = new GladeStaticBoundary42C42();\n  GladeStaticBoundary42C42.Instance = replacement;\n }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C42Proof.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>42.0</apiVersion><status>Active</status></ApexClass>\n"
    }
  ],
  "command": {
    "kind": "check"
  },
  "expected": {
    "result": {
      "ok": true
    }
  }
}
`},
		{name: "static-getter-decl42-caller41-external-only", floorWarnings: 2, fixture: `{
  "name": "static-getter-decl42-caller41-external-only",
  "apiVersion": "41.0",
  "project": {
    "sourceApiVersion": "41.0",
    "packageDirectories": [
      {
        "path": "force-app",
        "default": true
      }
    ]
  },
  "source": [
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C41.cls",
      "content": "public class GladeStaticBoundary42C41 {\n private static GladeStaticBoundary42C41 backing = new GladeStaticBoundary42C41();\n public static GladeStaticBoundary42C41 Instance { get { return backing; } }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C41.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>42.0</apiVersion><status>Active</status></ApexClass>\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C41Proof.cls",
      "content": "@IsTest private class GladeStaticBoundary42C41Proof {\n @IsTest static void externalAssignmentCompileObserver() {\n  GladeStaticBoundary42C41 replacement = new GladeStaticBoundary42C41();\n  GladeStaticBoundary42C41.Instance = replacement;\n }\n}\n"
    },
    {
      "path": "force-app/main/default/classes/GladeStaticBoundary42C41Proof.cls-meta.xml",
      "content": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>41.0</apiVersion><status>Active</status></ApexClass>\n"
    }
  ],
  "command": {
    "kind": "check"
  },
  "expected": {
    "result": {
      "ok": true
    }
  }
}
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var fixture struct {
				Project json.RawMessage                  `json:"project"`
				Source  []struct{ Path, Content string } `json:"source"`
			}
			if err := json.Unmarshal([]byte(tc.fixture), &fixture); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), string(fixture.Project))
			for _, file := range fixture.Source {
				path := filepath.Join(root, filepath.FromSlash(file.Path))
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				writeSemaFile(t, path, file.Content)
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			result := Analyze(typesys.Build(p, schema.Schema{}))
			setterRejects, floorWarnings := 0, 0
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA019" && strings.Contains(d.Message, "property has no setter") {
					setterRejects++
				}
				if d.Code == "GLADEVERSION001" {
					floorWarnings++
				}
			}
			wantRejects := 1
			if tc.wantSuccess {
				wantRejects = 0
			}
			if result.HasErrors() == tc.wantSuccess || setterRejects != wantRejects || floorWarnings != tc.floorWarnings {
				t.Fatalf("expected %d missing-setter diagnostics and %d floor warnings: %#v", wantRejects, tc.floorWarnings, result.Diagnostics)
			}
		})
	}
}

// The in-window control: at API 62.0 the same external assignment rejects
// with no floor warning (nothing clamped inside the checked window).
func TestStaticGetterExternalAssignmentInWindowControl(t *testing.T) {
	analyze := func(t *testing.T, declaringAPI, callerAPI string) Result {
		root := t.TempDir()
		classesDir := filepath.Join(root, "force-app/main/default/classes")
		if err := os.MkdirAll(classesDir, 0755); err != nil {
			t.Fatal(err)
		}
		writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+callerAPI+`","packageDirectories":[{"path":"force-app","default":true}]}`)
		writeSemaFile(t, filepath.Join(root, "force-app/main/default/classes/HolderControl.cls"), "public class HolderControl {\n private static HolderControl backing = new HolderControl();\n public static HolderControl Instance { get { return backing; } }\n}\n")
		writeSemaFile(t, filepath.Join(root, "force-app/main/default/classes/HolderControl.cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+declaringAPI+`</apiVersion><status>Active</status></ApexClass>`)
		writeSemaFile(t, filepath.Join(root, "force-app/main/default/classes/ProofControl.cls"), "@IsTest private class ProofControl {\n @IsTest static void externalAssignmentCompileObserver() {\n  HolderControl replacement = new HolderControl();\n  HolderControl.Instance = replacement;\n }\n}\n")
		writeSemaFile(t, filepath.Join(root, "force-app/main/default/classes/ProofControl.cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+callerAPI+`</apiVersion><status>Active</status></ApexClass>`)
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		return Analyze(typesys.Build(p, schema.Schema{}))
	}
	t.Run("decl62-caller62-rejects-without-floor-warnings", func(t *testing.T) {
		result := analyze(t, "62.0", "62.0")
		setterRejects, floorWarnings := 0, 0
		for _, d := range result.Diagnostics {
			if d.Code == "GLADESEMA019" && strings.Contains(d.Message, "property has no setter") {
				setterRejects++
			}
			if d.Code == "GLADEVERSION001" {
				floorWarnings++
			}
		}
		if setterRejects != 1 || floorWarnings != 0 {
			t.Fatalf("expected the missing-setter rejection and no floor warnings: %#v", result.Diagnostics)
		}
	})
}

// These local guard regressions preserve the existing receiver restrictions;
// they do not extend the admitted class-qualified version contract.
func TestStaticGetterExternalAssignmentReceiverGuards(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"instance receiver", "Holder instance = new Holder(); instance.value = 'changed';"},
		{"chained instance receiver", "Holder.instance.value = 'changed';"},
		{"local shadows type name", "Holder Holder = new Holder(); Holder.value = 'changed';"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Holder.cls": "public class Holder { public static Holder instance = new Holder(); public static String value { get { return 'ready'; } } }",
				"Caller.cls": "public class Caller { public static void run() { " + tc.body + " } }",
			}, "41.0")
			for _, diagnostic := range result.Diagnostics {
				if diagnostic.Code == "GLADESEMA019" && strings.Contains(diagnostic.Message, "property has no setter") {
					return
				}
			}
			t.Fatalf("non-type receiver no longer preserves missing-setter rejection: %#v", result.Diagnostics)
		})
	}
}

// The simple getter returns a literal and never assigns its own backing value.
func TestHistoricalExternalGetterNativeConformance(t *testing.T) {
	for _, row := range readLegacyGetterRows(t, "historical_static_external_getter") {
		shape, declaringAPI, callerAPI, route, want := row[0], row[1], row[2], row[3], row[4]
		if shape == "original" || want == "unsupported-api" {
			continue // The complete original projects are replayed above.
		}
		t.Run(declaringAPI+"/"+callerAPI+"/"+route, func(t *testing.T) {
			const assignment = "Holder.value = 'changed';"
			root := t.TempDir()
			holder := filepath.Join(root, "Holder.cls")
			writeSemaFile(t, holder, "public class Holder { public static String value { get { return 'original'; } } }")
			writeSemaFile(t, holder+"-meta.xml", "<ApexClass><apiVersion>"+declaringAPI+"</apiVersion></ApexClass>")
			p := project.Project{Root: root, ApexFiles: []string{holder}, SourceAPIVersion: callerAPI}
			var result Result
			if route == "anonymous" {
				result = AnalyzeAnonymous(typesys.Build(p, schema.Schema{}), assignment, callerAPI)
			} else {
				caller := filepath.Join(root, "Caller.cls")
				source := "public class Caller { public static void verify() { " + assignment + " } }"
				if route == "isTest" {
					source = "@IsTest private class Caller { @IsTest static void verify() { " + assignment + " } }"
				}
				writeSemaFile(t, caller, source)
				p.ApexFiles = append(p.ApexFiles, caller)
				result = Analyze(typesys.Build(p, schema.Schema{}))
			}
			wantReject := want == "variable-not-visible"
			if result.HasErrors() != wantReject {
				t.Fatalf("native compile = %q: %#v", want, result.Diagnostics)
			}
			if wantReject {
				for _, d := range result.Diagnostics {
					if d.Code == "GLADESEMA019" && d.NativeMessage == "Variable is not visible: Holder.value" {
						return
					}
				}
				t.Fatalf("missing native visibility diagnostic: %#v", result.Diagnostics)
			}
		})
	}
}
