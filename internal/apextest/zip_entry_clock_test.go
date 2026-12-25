package apextest

import (
	"path/filepath"
	"testing"
)

// The archive must have the same bytes in every run, so an entry takes its time
// from the clock that Datetime.now() reads.
func TestZipEntryTakesTheTimeOfTheTestClock(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/ZipClockTest.cls"), `@IsTest private class ZipClockTest {
	@IsTest static void entryHasTheTimeOfTheClock() {
		Compression.ZipWriter writer = new Compression.ZipWriter();
		writer.addEntry('a.txt', Blob.valueOf('a'));
		System.assertEquals(Datetime.now().getTime() / 1000, writer.getEntry('a.txt').getLastModifiedTime().getTime() / 1000);
	}
	@IsTest static void entryKeepsATimeOfItsOwn() {
		Datetime stamp = Datetime.newInstanceGmt(2024, 2, 3, 4, 5, 6);
		Compression.ZipWriter writer = new Compression.ZipWriter();
		writer.addEntry('a.txt', 'note', stamp, Compression.Method.STORED, Blob.valueOf('a'));
		System.assertEquals(stamp, new Compression.ZipReader(writer.getArchive()).getEntry('a.txt').getLastModifiedTime());
	}
}`)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
	if got := run.Summary(); got.Passed != 2 {
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					t.Errorf("%s: %+v", c.MethodName, *c.Problem)
				}
			}
		}
		t.Fatalf("%+v", got)
	}
}
