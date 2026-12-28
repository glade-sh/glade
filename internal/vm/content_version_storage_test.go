package vm

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestContentVersionEditAfterReopen(t *testing.T) {
	const create = `
ContentVersion file = new ContentVersion(Title='Initial', PathOnClient='file.bin',
    VersionData=EncodingUtil.convertFromHex('00ff8061476b3d'));
insert file;
`
	const edit = `
ContentVersion file = [SELECT Id, Title, VersionData FROM ContentVersion WHERE Title='Initial' LIMIT 1];
System.assertEquals('00ff8061476b3d',EncodingUtil.convertToHex(file.VersionData).toLowerCase());
file.Title = 'Edited';
update file;
`
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer SetBoundTier(tier == "bound")()
			org := testDataOrg()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "ContentVersion")
			storage.EnsureStandardObject(&org, "ContentDocument")
			storage.EnsureStandardObject(&org, "ContentDocumentLink")
			store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "files.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			run := func(source string) {
				t.Helper()
				runStoredMethod(t, &org, source, tier)
				if err := store.Save(org); err != nil {
					t.Fatal(err)
				}
				org, err = store.Load()
				if err != nil {
					t.Fatal(err)
				}
			}
			run(create)
			run(edit)
			rows := org.Objects["ContentVersion"].Records
			if len(rows) != 1 {
				t.Fatalf("saved %d versions", len(rows))
			}
			for _, row := range rows {
				if row.Fields["Title"].String != "Edited" || row.Fields["VersionData"].String != "\x00\xff\x80aGk=" {
					t.Error("saving the title changed the file bytes")
				}
			}
		})
	}
}
