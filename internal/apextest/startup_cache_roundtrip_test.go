package apextest

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

// A project run that restores the on-disk startup cache must see the same
// standard schema as the cold run that wrote it. commerce_enabled_surface and
// commerce_extension_shapes capture WebStore.OptionsAutoFacetingEnabled as a
// non-nillable Boolean at APIs 62/67; before the fix the restored field lost
// its false nillable/defaultedOnCreate flags, so warm inserts failed with
// REQUIRED_FIELD_MISSING and describe reported isNillable() true.
func TestStartupDiskCacheColdWarmProjectRunsMatch(t *testing.T) {
	restore := EnableDiskCacheForTesting()
	defer restore()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/OwnedWarmCacheTest.cls"), `@IsTest
private class OwnedWarmCacheTest {
    @IsTest static void booleanDescribe() {
        Schema.DescribeFieldResult field = WebStore.OptionsAutoFacetingEnabled.getDescribe();
        System.assertEquals(false, field.isNillable(), 'Boolean nillability');
        System.assertEquals(true, field.isCreateable());
    }
    @IsTest static void insertStore() {
        WebStore store = new WebStore(Name='Owned warm store');
        insert store;
        System.assertNotEquals(null, store.Id);
    }
}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/OwnedWarmCacheTest.cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	index := loadTestIndex(t, root)
	opts := Options{Parallelism: 1, PerfCounters: true}
	outcomes := func(result testreport.Run) map[string]string {
		got := map[string]string{}
		for _, suite := range result.Suites {
			for _, c := range suite.Cases {
				message := ""
				if c.Problem != nil {
					message = c.Problem.Message
				}
				got[suite.Name+"."+c.MethodName] = string(c.Status) + " " + message
			}
		}
		return got
	}
	InvalidateRuntimeCaches()
	ResetPerfCounters()
	cold := outcomes(Run(index, opts))
	if SnapshotPerfCounters().Phases.DiskCacheHits != 0 {
		t.Fatal("cold run restored a disk cache")
	}
	InvalidateRuntimeCaches()
	ResetPerfCounters()
	warm := outcomes(Run(index, opts))
	if SnapshotPerfCounters().Phases.DiskCacheHits == 0 {
		t.Fatal("warm run did not restore the disk cache")
	}
	if len(cold) != 2 || !reflect.DeepEqual(cold, warm) {
		t.Fatalf("cold/warm outcomes differ:\ncold=%v\nwarm=%v", cold, warm)
	}
	for name, outcome := range cold {
		if !strings.HasPrefix(outcome, "pass") {
			t.Fatalf("%s: %s", name, outcome)
		}
	}
}

// A source-fresh cache from before application visibility still contains the
// app records, but lacks the org metadata that controls who can see them.
func TestStartupDiskCacheRebuildsApplicationMenuGrants(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(ResetPerfCounters)

	const api = "67.0"
	const fixture = "testdata/conformance/application_menu_visibility"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	md := filepath.Join(root, "force-app/main/default")
	copyTree(t, filepath.Join(fixture, "SampleDesk.app-meta.xml"), filepath.Join(md, "applications/SampleDesk.app-meta.xml"), api)
	copyTree(t, filepath.Join(fixture, "hidden.profile-meta.xml"), filepath.Join(md, "profiles/Standard.profile-meta.xml"), api)
	copyTree(t, filepath.Join(fixture, "app-and-tab.permissionset-meta.xml"), filepath.Join(md, "permissionsets/MenuProbeGrant.permissionset-meta.xml"), api)
	copyTree(t, filepath.Join(fixture, "MenuInventoryProbe.cls"), filepath.Join(md, "classes/MenuInventoryProbe.cls"), api)
	writeFile(t, filepath.Join(md, "classes/MenuInventoryProbe.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	index := loadTestIndex(t, root)
	opts := Options{SelectedClasses: []string{"MenuInventoryProbe"}, SelectedMethod: "hiddenApp", Parallelism: 1, PerfCounters: true}
	run := func(stage string, diskHits uint64) {
		t.Helper()
		InvalidateRuntimeCaches()
		ResetPerfCounters()
		result := Run(index, opts)
		if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
			t.Fatalf("%s: expected one named Apex test", stage)
		}
		observed := result.Suites[0].Cases[0].Problem
		const want = "OBS{absent;absent;absent}"
		if observed == nil || observed.Type != "MenuInventoryProbe.InventoryObservationException" || observed.Message != want {
			t.Fatalf("%s: native %s, Glade %+v", stage, want, observed)
		}
		if got := SnapshotPerfCounters().Phases.DiskCacheHits; got != diskHits {
			t.Fatalf("%s: disk cache hits=%d, want %d", stage, got, diskHits)
		}
	}

	run("cold", 0)
	entry, err := startupcache.Read(root, startupcache.SubdirTest)
	if err != nil || entry == nil || len(entry.Org.Metadata.ApplicationMenuGrants) != 1 {
		t.Fatalf("read cold disk cache with application menu grants: found=%t err=%v", entry != nil, err)
	}
	// Simulate the previous writer while preserving its source freshness proof.
	entry.Org.Metadata.ApplicationMenuGrants = nil
	entry.RuntimeKey = strings.Replace(entry.RuntimeKey, "|application-menu-grants-v4", "|application-menu-grants-v3", 1)
	if err := startupcache.Write(entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	run("after pre-fix cache", 0)
	run("after rebuild", 1)
}

// The SOSL compiler now preserves adjacent relationship paths at API 50.
// A source-fresh legacy key can still identify the previously compiled query.
func TestStartupDiskCacheRejectsLegacySOSLKey(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	index := flowCoreIndex(t, "50.0", map[string]string{
		"SavedSOSLHelper": `public class SavedSOSLHelper {
			public static List<List<SObject>> findContacts() {
				return [FIND 'Synthetic' IN ALL FIELDS RETURNING Contact(Id, Account.Name)];
			}
		}`,
		"SavedSOSLHelperTest": `@IsTest private class SavedSOSLHelperTest {
			@IsTest static void observe() {
				Account account = new Account(Name='Synthetic');
				insert account;
				Contact contact = new Contact(LastName='Synthetic', AccountId=account.Id);
				insert contact;
				Test.setFixedSearchResults(new Id[]{contact.Id});
				List<List<SObject>> results = SavedSOSLHelper.findContacts();
				System.assertEquals(1, results.size());
				System.assertEquals(1, results[0].size());
			}
		}`,
	}, nil)

	run := func(stage string, diskHits uint64) {
		t.Helper()
		InvalidateRuntimeCaches()
		ResetPerfCounters()
		result := Run(index, Options{Parallelism: 1, PerfCounters: true})
		if summary := result.Summary(); summary.Total != 1 || summary.Passed != 1 {
			t.Fatalf("%s: summary=%+v problem=%s", stage, summary, firstRunProblem(result))
		}
		if got := SnapshotPerfCounters().Phases.DiskCacheHits; got != diskHits {
			t.Fatalf("%s: disk cache hits=%d, want %d", stage, got, diskHits)
		}
	}

	run("cold", 0)
	entry, err := startupcache.Read(index.Project.Root, startupcache.SubdirTest)
	if err != nil || entry == nil {
		t.Fatalf("read cold disk cache: found=%t err=%v", entry != nil, err)
	}
	// Keep the current ABI and source stamps, and remove the SOSL key suffix.
	entry.RuntimeKey = string(runtimeKey(index))
	if err := startupcache.Write(entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	run("after legacy SOSL key", 0)
	run("after rebuild", 1)
	entry, err = startupcache.Read(index.Project.Root, startupcache.SubdirTest)
	if err != nil || entry == nil {
		t.Fatalf("read rebuilt disk cache: found=%t err=%v", entry != nil, err)
	}
	// v59 predates persisted picklist grouping metadata.
	entry.RuntimeABI = "apextest-runtime-v59"
	if err := startupcache.Write(entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	run("after v59 cache", 0)
	run("after v60 rebuild", 1)
}

// The startup cache must restore the org it persisted. Compare a real
// project org (generated standard schema plus project metadata) after a disk
// round trip. Nil and empty collections are equivalent; everything else,
// including pointer flags that point at zero values, must survive.
func TestStartupDiskCacheRecordTypeProfileKey(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/Owned.cls"), "public class Owned {}")
	index := loadTestIndex(t, root)
	key := runtimeKey(index)
	proof, err := startupcache.ValidateInputWithSourceDigests(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := diskRuntimeCacheKey(index, key, proof); got != string(key) {
		t.Fatalf("unexpected cache key change without a profile: %q", got)
	}

	writeFile(t, filepath.Join(root, "force-app/main/default/profiles/Admin.profile-meta.xml"),
		`<Profile><recordTypeVisibilities><recordType>Owned__c.Example</recordType><visible>true</visible></recordTypeVisibilities></Profile>`)
	proof, err = startupcache.ValidateInputWithSourceDigests(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := diskRuntimeCacheKey(index, key, proof); got == string(key) {
		t.Fatal("profile metadata still accepts the old disk cache key")
	}
}

// A v61 runtime could give the administrator a default declared only for
// Standard User, even with an otherwise fresh profile cache key.
func TestStartupDiskCacheRejectsLegacyRecordTypeDefaults(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(ResetPerfCounters)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	md := filepath.Join(root, "force-app/main/default")
	copyTree(t, "testdata/conformance/standard_recordtype_picklist_default/project/force-app/main/default/objects/X__c", filepath.Join(md, "objects/X__c"), "62.0")
	writeFile(t, filepath.Join(md, "profiles/Standard.profile-meta.xml"), `<Profile>
		<recordTypeVisibilities><recordType>X__c.RT</recordType><visible>true</visible><default>true</default></recordTypeVisibilities>
	</Profile>`)
	writeFile(t, filepath.Join(md, "classes/DefaultRecordTypeTest.cls-meta.xml"), `<ApexClass><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, filepath.Join(md, "classes/DefaultRecordTypeTest.cls"), `@IsTest private class DefaultRecordTypeTest {
		@IsTest static void checkDefault() {
			Schema.RecordTypeInfo info = X__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName().get('RT');
			System.assertEquals(false, info.isDefaultRecordTypeMapping());
		}
	}`)
	index := loadTestIndex(t, root)
	run := func(stage string, diskHits uint64) {
		t.Helper()
		InvalidateRuntimeCaches()
		ResetPerfCounters()
		result := Run(index, Options{Parallelism: 1, PerfCounters: true})
		if summary := result.Summary(); summary.Total != 1 || summary.Passed != 1 {
			t.Fatalf("%s: summary=%+v problem=%s", stage, summary, firstRunProblem(result))
		}
		if got := SnapshotPerfCounters().Phases.DiskCacheHits; got != diskHits {
			t.Fatalf("%s: disk cache hits=%d, want %d", stage, got, diskHits)
		}
	}

	run("cold", 0)
	entry, err := startupcache.Read(root, startupcache.SubdirTest)
	if err != nil || entry == nil {
		t.Fatalf("read cold cache: found=%t err=%v", entry != nil, err)
	}
	state := entry.Org.Objects["X__c"]
	for i := range state.Definition.RecordTypes {
		recordType := &state.Definition.RecordTypes[i]
		if recordType.DeveloperName == "RT" {
			recordType.Default = true
		}
	}
	entry.Org.Objects["X__c"] = state
	entry.RuntimeABI = "apextest-runtime-v61"
	if err := startupcache.Write(entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}

	run("after v61 cache", 0)
	run("after rebuild", 1)
}

func TestStartupDiskCacheOrgRoundTripPreservesSchema(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/Owned__c/Owned__c.object-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Owned</label><pluralLabel>Owned</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/Owned__c/fields/Flag__c.field-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Flag__c</fullName><label>Flag</label><type>Checkbox</type><defaultValue>false</defaultValue></CustomField>`)
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	if field := org.Objects["WebStore"].Definition.Fields["OptionsAutoFacetingEnabled"]; field.Nillable == nil || *field.Nillable {
		t.Fatalf("fixture lost its non-nillable Boolean before the round trip: %#v", field)
	}
	proof, err := startupcache.ValidateInputWithSourceDigests(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := startupcache.NewEntryWithValidatedInput(proof, org, startupcache.CompiledRuntime{})
	if err != nil {
		t.Fatal(err)
	}
	entry.RuntimeABI = "roundtrip-test"
	entry.RuntimeKey = "roundtrip-key"
	if _, err := startupcache.WriteWithStats(&entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	got, err := startupcache.ReadFreshRuntimeWithValidatedInput(root, startupcache.SubdirTest, startupcache.Version, entry.RuntimeABI, entry.RuntimeKey, proof)
	if err != nil || got == nil {
		t.Fatalf("fresh cache=%v err=%v", got, err)
	}
	var diffs []string
	compareCachedValue(reflect.ValueOf(org), reflect.ValueOf(got.Org), "Org", &diffs)
	if len(diffs) != 0 {
		if len(diffs) > 20 {
			diffs = append(diffs[:20], fmt.Sprintf("... %d more", len(diffs)-20))
		}
		t.Fatalf("startup cache round trip changed the org:\n%s", strings.Join(diffs, "\n"))
	}
}

func compareCachedValue(want, got reflect.Value, path string, diffs *[]string) {
	if len(*diffs) > 200 {
		return
	}
	if want.Kind() != got.Kind() {
		*diffs = append(*diffs, path+": kind "+want.Kind().String()+" != "+got.Kind().String())
		return
	}
	switch want.Kind() {
	case reflect.Pointer:
		if want.IsNil() != got.IsNil() {
			*diffs = append(*diffs, fmt.Sprintf("%s: nil=%t restored nil=%t", path, want.IsNil(), got.IsNil()))
			return
		}
		if !want.IsNil() {
			compareCachedValue(want.Elem(), got.Elem(), path, diffs)
		}
	case reflect.Interface:
		if want.IsNil() != got.IsNil() {
			*diffs = append(*diffs, path+": interface nil mismatch")
			return
		}
		if !want.IsNil() {
			compareCachedValue(want.Elem(), got.Elem(), path, diffs)
		}
	case reflect.Struct:
		typ := want.Type()
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			if !field.IsExported() {
				continue
			}
			compareCachedValue(want.Field(i), got.Field(i), path+"."+field.Name, diffs)
		}
	case reflect.Slice, reflect.Array:
		if want.Len() != got.Len() {
			*diffs = append(*diffs, fmt.Sprintf("%s: len %d != %d", path, want.Len(), got.Len()))
			return
		}
		for i := 0; i < want.Len(); i++ {
			compareCachedValue(want.Index(i), got.Index(i), fmt.Sprintf("%s[%d]", path, i), diffs)
		}
	case reflect.Map:
		if want.Len() != got.Len() {
			*diffs = append(*diffs, fmt.Sprintf("%s: len %d != %d", path, want.Len(), got.Len()))
			return
		}
		iter := want.MapRange()
		for iter.Next() {
			other := got.MapIndex(iter.Key())
			key := fmt.Sprint(iter.Key().Interface())
			if !other.IsValid() {
				*diffs = append(*diffs, path+"["+key+"]: missing")
				continue
			}
			compareCachedValue(iter.Value(), other, path+"["+key+"]", diffs)
		}
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
	default:
		if !want.Equal(got) {
			*diffs = append(*diffs, fmt.Sprintf("%s: %v != %v", path, want.Interface(), got.Interface()))
		}
	}
}

func TestStartupDiskCacheRejectsV64MissingClassSavedAPIVersion(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(root, "force-app/main/default/classes/LegacyChild.cls")
	writeFile(t, filepath.Join(filepath.Dir(path), "Parent.cls"), "public virtual class Parent {}")
	writeFile(t, path, "public class LegacyChild extends Parent {}")
	writeFile(t, path+"-meta.xml", `<ApexClass><apiVersion>21.0</apiVersion><status>Active</status></ApexClass>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	index, artifacts := typesys.BuildWithArtifacts(p, schema.Schema{})
	build := func() runtimeCacheKey {
		t.Helper()
		InvalidateRuntimeCaches()
		sources := newSourceCache()
		if err := sources.seedBuildArtifacts(index, &artifacts); err != nil {
			t.Fatal(err)
		}
		key, runtime, err := runtimeFromIndexWithSourceDigests(index, artifacts.SourceDigests, sources, true)
		if err != nil {
			t.Fatal(err)
		}
		if got := classNamed(runtime.Classes, "LegacyChild").SavedAPIVersion; got != "21.0" {
			t.Fatalf("compiled child saved API version = %q, want 21.0", got)
		}
		return key
	}

	key := build()
	old, err := startupcache.Read(root, startupcache.SubdirTest)
	if err != nil || old == nil {
		t.Fatalf("read cold cache: found=%t err=%v", old != nil, err)
	}
	old.RuntimeABI = "apextest-runtime-v64"
	for i := range old.Runtime.Classes {
		old.Runtime.Classes[i].SavedAPIVersion = ""
	}
	if err := startupcache.Write(old, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	if _, ok := tryLoadDiskRuntimeWithSourceDigests(index, artifacts.SourceDigests, key); ok {
		t.Fatal("restored v64 cache with missing class saved API")
	}
	key = build()
	restored, ok := tryLoadDiskRuntimeWithSourceDigests(index, artifacts.SourceDigests, key)
	if got := classNamed(restored.Classes, "LegacyChild").SavedAPIVersion; !ok || got != "21.0" {
		t.Fatalf("restored=%t child saved API version=%q, want 21.0", ok, got)
	}
}

func TestPackageLicenseNamedMessageFromDiskCache(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(ResetPerfCounters)

	const api = "62.0"
	dir := filepath.Join("testdata", "conformance", "setup_query_prerequisites")
	root := copyNativeBehaviorProject(t, filepath.Join(dir, "project"), api)
	index := loadTestIndex(t, root)
	opts := Options{SelectedClasses: []string{"SetupQueryPrerequisitesTest"}, SelectedMethod: "packageLicenses", Parallelism: 1, PerfCounters: true}
	Run(index, opts)
	entry, err := startupcache.Read(root, startupcache.SubdirTest)
	if err != nil || entry == nil {
		t.Fatalf("read cold startup cache: found=%t err=%v", entry != nil, err)
	}
	// Verify the persisted identities used by the pre-fix writer.
	licenses := entry.Org.Objects["PermissionSetLicense"].Records
	if licenses["0PL000000000001"].Fields["DeveloperName"].String != "SalesforceCPQ_CPQStandardPerm" ||
		licenses["0PL000000000002"].Fields["DeveloperName"].String != "SalesforceCPQ_CPQAAPerm" {
		t.Fatal("cold cache did not retain the original CPQ identities")
	}

	InvalidateRuntimeCaches()
	ResetPerfCounters()
	warm := Run(index, opts)
	if got := SnapshotPerfCounters().Phases.DiskCacheHits; got != 1 {
		t.Fatalf("warm run restored %d disk caches, want one", got)
	}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "named_test_messages", "org.tsv")) {
		if row["source_api"] == api && row["method"] == opts.SelectedMethod {
			if got := firstRunProblem(warm); got != row["message"] {
				t.Fatalf("warm assertion = %q, native = %q", got, row["message"])
			}
			return
		}
	}
	t.Fatal("missing native assertion")
}

// profile_permissions_system_administrator/org.tsv records this grant at API 51.
func TestStartupDiskCacheRebuildsDeveloperAdministratorGrants(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"51.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), profilePermissionRecaptureShape)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/GrantTest.cls"), `@IsTest private class GrantTest {
		@IsTest static void checkGrant() {
			Id pid = UserInfo.getProfileId();
			Profile p = Database.query('SELECT PermissionsWorkCalibrationUser FROM Profile WHERE Id = :pid');
			System.assertEquals(true, p.get('PermissionsWorkCalibrationUser'));
		}
	}`)
	index := loadTestIndex(t, root)
	run := func() {
		t.Helper()
		InvalidateRuntimeCaches()
		result := Run(index, Options{SelectedClasses: []string{"GrantTest"}, Parallelism: 1})
		if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 || result.Suites[0].Cases[0].Status != testreport.StatusPass {
			t.Fatalf("administrator probe: %+v", result.Suites)
		}
	}
	run()
	entry, err := startupcache.Read(root, startupcache.SubdirTest)
	if err != nil || entry == nil {
		t.Fatalf("read cold cache: found=%t err=%v", entry != nil, err)
	}
	entry.Version = startupcache.Version - 1
	for _, profile := range entry.Org.Objects["Profile"].Records {
		delete(profile.Fields, "PermissionsWorkCalibrationUser")
	}
	if err := startupcache.Write(entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	run()
}
