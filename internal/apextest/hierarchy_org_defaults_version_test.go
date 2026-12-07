package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Salesforce Apex Reference, Custom Settings Methods: getOrgDefaults returns
// null for a missing organization row in Apex saved at API 21.0 or earlier.
func TestRunHierarchyOrgDefaultsBySourceVersion(t *testing.T) {
	for _, legacyAPI := range []string{"20.0", "v20.0"} {
		t.Run(legacyAPI, func(t *testing.T) {
			checkRunHierarchyOrgDefaultsBySourceVersion(t, legacyAPI)
		})
	}
}

func checkRunHierarchyOrgDefaultsBySourceVersion(t *testing.T, legacyAPI string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	base := filepath.Join(root, "force-app/main/default")
	object := filepath.Join(base, "objects/DemoSetting__c")
	writeFile(t, filepath.Join(object, "DemoSetting__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
    <customSettingsType>Hierarchy</customSettingsType>
    <label>Demo Setting</label>
    <visibility>Public</visibility>
</CustomObject>`)
	writeFile(t, filepath.Join(object, "fields/ProbeEnabled__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata">
    <fullName>ProbeEnabled__c</fullName>
    <defaultValue>false</defaultValue>
    <label>Probe Enabled</label>
    <type>Checkbox</type>
</CustomField>`)

	writeClass := func(name, api, source string) {
		if api == "20.0" {
			api = legacyAPI
		}
		path := filepath.Join(base, "classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	}
	for _, version := range []string{"20", "22"} {
		name := "OrgDefaultsBodiesAt" + version
		writeClass(name, version+".0", fmt.Sprintf(`public class %s {
    public DemoSetting__c getter { get { return DemoSetting__c.getOrgDefaults(); } }
    public DemoSetting__c setterResult;
    public Boolean setter { get; set { setterResult = DemoSetting__c.getOrgDefaults(); } }
    public DemoSetting__c fieldInit = DemoSetting__c.getOrgDefaults();
    public static DemoSetting__c staticFieldInit = DemoSetting__c.getOrgDefaults();
    public DemoSetting__c initBlock;
    public static DemoSetting__c staticBlock;
    public DemoSetting__c ctor;
    { initBlock = DemoSetting__c.getOrgDefaults(); }
    static { staticBlock = DemoSetting__c.getOrgDefaults(); }
    public %s() { ctor = DemoSetting__c.getOrgDefaults(); }
    public static OrgDefaultsBodiesAt20 newLegacy() { return new OrgDefaultsBodiesAt20(); }
    public static OrgDefaultsBodiesAt22 newModern() { return new OrgDefaultsBodiesAt22(); }
}`, name, name))
	}
	writeClass("LegacyOrgDefaultProbe", "20.0", `@IsTest private class LegacyOrgDefaultProbe {
    static testMethod void updatesAfterCreatingMissingDefault() {
        DemoSetting__c setting = DemoSetting__c.getOrgDefaults();
        System.assertEquals(null, setting);
        if (setting == null) {
            setting = new DemoSetting__c(SetupOwnerId = UserInfo.getOrganizationId());
            insert setting;
        }
        setting.ProbeEnabled__c = true;
        update setting;
        System.assertEquals(true, DemoSetting__c.getOrgDefaults().ProbeEnabled__c);
    }

    static testMethod void logsInitialValueAndUpdates() {
        DemoSetting__c setting = DemoSetting__c.getOrgDefaults();
        System.debug('Initial setting is null: ' + (setting == null));
        if (setting == null) {
            setting = new DemoSetting__c(SetupOwnerId = UserInfo.getOrganizationId());
            insert setting;
        }
        setting.ProbeEnabled__c = true;
        update setting;
        System.assertEquals(true, DemoSetting__c.getOrgDefaults().ProbeEnabled__c);
    }
}`)
	for _, version := range []string{"20", "21", "22", "67"} {
		name := "OrgDefaultsAt" + version
		writeClass(name, version+".0", fmt.Sprintf(`public class %s {
    public static DemoSetting__c read() { return DemoSetting__c.getOrgDefaults(); }
}`, name))
	}
	for _, version := range []string{"20", "22"} {
		name := "OrgDefaultsTriggerAt" + version
		path := filepath.Join(base, "triggers", name+".trigger")
		writeFile(t, path, fmt.Sprintf(`trigger %s on Account (before insert) {
    for (Account row : Trigger.new) {
        if (row.Name == '%s') {
            Boolean missing = DemoSetting__c.getOrgDefaults() == null;
            System.assertEquals(%t, missing, 'saved trigger API %s');
            row.Description = String.valueOf(missing);
        }
    }
}`, name, name, version == "20", version))
		comment := ""
		if version == "22" {
			comment = "<!-- previous <apiVersion>20.0</apiVersion> -->\n"
		}
		writeFile(t, path+"-meta.xml", fmt.Sprintf(`<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata">%s<apiVersion>%s.0</apiVersion><status>Active</status></ApexTrigger>`, comment, version))
	}
	writeClass("MixedOrgDefaultProbe", "67.0", `@IsTest private class MixedOrgDefaultProbe {
    static void assertPlaceholder(DemoSetting__c setting) {
        System.assertNotEquals(null, setting);
        System.assertEquals(null, setting.Id);
    }

    @IsTest static void legacyFirst() {
        System.assertEquals(null, OrgDefaultsAt20.read());
        assertPlaceholder(OrgDefaultsAt67.read());
    }

    @IsTest static void modernFirst() {
        assertPlaceholder(OrgDefaultsAt67.read());
        System.assertEquals(null, OrgDefaultsAt20.read());
    }

    @IsTest static void versionBoundary() {
        System.assertEquals(null, OrgDefaultsAt21.read());
        assertPlaceholder(OrgDefaultsAt22.read());
    }

    @IsTest static void seededRow() {
        DemoSetting__c seed = new DemoSetting__c(SetupOwnerId = UserInfo.getOrganizationId(), ProbeEnabled__c = true);
        insert seed;
        System.assertNotEquals(null, seed.Id);
        System.assertEquals(seed.Id, OrgDefaultsAt20.read().Id);
        System.assertEquals(seed.Id, OrgDefaultsAt67.read().Id);
    }

    @IsTest static void savedTriggers() {
        Account legacy = new Account(Name = 'OrgDefaultsTriggerAt20');
        Account modern = new Account(Name = 'OrgDefaultsTriggerAt22');
        insert new List<Account>{legacy, modern};
        System.assertEquals('true', [SELECT Description FROM Account WHERE Id = :legacy.Id].Description);
        System.assertEquals('false', [SELECT Description FROM Account WHERE Id = :modern.Id].Description);
    }

    @IsTest static void savedClassBodies() {
        OrgDefaultsBodiesAt20 legacy = new OrgDefaultsBodiesAt20();
        OrgDefaultsBodiesAt22 modern = new OrgDefaultsBodiesAt22();
        legacy.setter = true;
        modern.setter = true;
        System.assertEquals(null, legacy.getter, 'legacy getter');
        System.assertEquals(null, legacy.setterResult, 'legacy setter');
        assertPlaceholder(legacy.fieldInit);
        System.assertEquals(null, OrgDefaultsBodiesAt20.staticFieldInit, 'legacy static field initializer');
        assertPlaceholder(legacy.initBlock);
        System.assertEquals(null, OrgDefaultsBodiesAt20.staticBlock, 'legacy static initializer block');
        System.assertEquals(null, legacy.ctor, 'legacy constructor');
        assertPlaceholder(modern.getter);
        assertPlaceholder(modern.setterResult);
        assertPlaceholder(modern.fieldInit);
        assertPlaceholder(OrgDefaultsBodiesAt22.staticFieldInit);
        assertPlaceholder(modern.initBlock);
        assertPlaceholder(OrgDefaultsBodiesAt22.staticBlock);
        assertPlaceholder(modern.ctor);

        OrgDefaultsBodiesAt20 legacyFromLegacy = OrgDefaultsBodiesAt20.newLegacy();
        OrgDefaultsBodiesAt22 modernFromLegacy = OrgDefaultsBodiesAt20.newModern();
        System.assertEquals(null, legacyFromLegacy.fieldInit, 'legacy caller and legacy field initializer');
        System.assertEquals(null, legacyFromLegacy.initBlock, 'legacy caller and legacy initializer block');
        System.assertEquals(null, modernFromLegacy.fieldInit, 'legacy caller and modern field initializer');
        System.assertEquals(null, modernFromLegacy.initBlock, 'legacy caller and modern initializer block');
        assertPlaceholder(modernFromLegacy.ctor);
    }
}`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	releaseRuntimeCachesAfterTest(t)
	index, artifacts := typesys.BuildWithArtifacts(p, schema)
	t.Run("named method registration", func(t *testing.T) {
		const class = "LegacyOrgDefaultProbe"
		const name = "updatesAfterCreatingMissingDefault"
		machine := vm.New(nil)
		if err := RegisterTestMethodForRequest(machine, index, class, name); err != nil {
			t.Fatal(err)
		}
		method := machine.Methods[class+"."+name]
		if method.SavedAPIVersion != legacyAPI || method.APIVersion != "50.0" || method.Program.APIVersion != "20.0" {
			t.Fatalf("saved API %q, method API %q, program API %q; want %q, 50.0, 20.0",
				method.SavedAPIVersion, method.APIVersion, method.Program.APIVersion, legacyAPI)
		}
	})
	opts := Options{SelectedClasses: []string{"LegacyOrgDefaultProbe", "MixedOrgDefaultProbe"}, NoDiskCache: true}
	check := func(t *testing.T, opts Options) {
		t.Helper()
		run := Run(index, opts)
		if got := run.Summary(); got.Total != 8 || got.Passed != 8 {
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						t.Logf("%s.%s: %s", c.ClassName, c.MethodName, c.Problem.Message)
					}
				}
			}
			t.Fatalf("expected eight passing Apex methods, got %+v", got)
		}
	}
	t.Run("without artifacts", func(t *testing.T) {
		check(t, opts)
	})
	t.Run("with artifacts", func(t *testing.T) {
		opts.BuildArtifacts = &artifacts
		opts.SourceDigests = artifacts.SourceDigests
		check(t, opts)
	})
}
