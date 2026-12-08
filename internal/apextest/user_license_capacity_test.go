package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/typesys"
)

const userLicenseCapacityTestClass = "UserLicenseCapacityTest"

func userLicenseCapacityTestIndex(t *testing.T) typesys.Index {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(root, "force-app/main/default/classes", userLicenseCapacityTestClass+".cls")
	writeFile(t, path+"-meta.xml", `<ApexClass><apiVersion>68.0</apiVersion></ApexClass>`)
	writeFile(t, path, `
@IsTest
private class UserLicenseCapacityTest {
    private static Boolean hasSpareSeat(List<UserLicense> licenses) {
        Boolean spare = false;
        for (UserLicense license : licenses) {
            spare = spare || license.TotalLicenses > license.UsedLicenses;
        }
        return spare;
    }

    @IsTest static void defaultOrgHasSpareSeat() {
        Integer rows = 0;
        Boolean spare = false;
        for (UserLicense license : [
            SELECT Name, TotalLicenses, UsedLicenses FROM UserLicense WHERE Name = 'Salesforce'
        ]) {
            rows++;
            Assert.areEqual(2, license.TotalLicenses, 'The default Salesforce license total seats');
            Assert.areEqual(1, license.UsedLicenses, 'The default Salesforce license used seats');
            spare = spare || license.TotalLicenses > license.UsedLicenses;
        }
        System.debug('rows=' + rows + ' spare=' + spare);
        Assert.areEqual(1, rows, 'Default Salesforce UserLicense row count');
        Assert.isTrue(spare, 'The default Salesforce license must have a spare seat');
    }

    @IsTest static void compareExplicitCounts() {
        UserLicense available = (UserLicense) JSON.deserialize(
            '{"Name":"Salesforce","TotalLicenses":2,"UsedLicenses":1}', UserLicense.class);
        UserLicense full = (UserLicense) JSON.deserialize(
            '{"Name":"Salesforce","TotalLicenses":1,"UsedLicenses":1}', UserLicense.class);
        Assert.isTrue(hasSpareSeat(new List<UserLicense>{available}), '2 total, 1 used');
        Assert.isFalse(hasSpareSeat(new List<UserLicense>{full}), '1 total, 1 used');
        Assert.isFalse(hasSpareSeat(new List<UserLicense>()), 'no matching licenses');
    }
}
`)

	return loadTestIndex(t, root)
}

func TestSalesforceUserLicenseCapacity(t *testing.T) {
	run := Run(userLicenseCapacityTestIndex(t), Options{
		SelectedClasses: []string{userLicenseCapacityTestClass},
		NoDiskCache:     true,
		Parallelism:     1,
		debugSink: func(_, _ string, lines []string) {
			for _, line := range lines {
				t.Log(line)
			}
		},
	})
	if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
		t.Fatalf("summary = %+v, problem = %q", summary, firstRunProblem(run))
	}
}

func TestSalesforceUserLicenseCapacityRejectsStaleDiskCache(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	index := userLicenseCapacityTestIndex(t)
	run := func(stage string, wantHits uint64) {
		t.Helper()
		InvalidateRuntimeCaches()
		ResetPerfCounters()
		result := Run(index, Options{Parallelism: 1, PerfCounters: true})
		if summary := result.Summary(); summary.Total != 2 || summary.Passed != 2 {
			t.Fatalf("%s: summary = %+v, problem = %q", stage, summary, firstRunProblem(result))
		}
		if hits := SnapshotPerfCounters().Phases.DiskCacheHits; hits != wantHits {
			t.Fatalf("%s: disk cache hits = %d, want %d", stage, hits, wantHits)
		}
	}

	run("cold", 0)
	entry, err := startupcache.Read(index.Project.Root, startupcache.SubdirTest)
	if err != nil || entry == nil {
		t.Fatalf("read cold disk cache: found=%t err=%v", entry != nil, err)
	}
	// Version 16 predates the used-seat seed. The version alone must cause a miss.
	entry.Version = 16
	if err := startupcache.Write(entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	if _, ok := tryLoadDiskRuntime(index); ok {
		t.Error("plain cache reader accepted version 16")
	}
	run("after version 16", 0)
	run("after rebuild", 1)
}
