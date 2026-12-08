package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestFeedItemBodyEditClearsImportedEditorNull(t *testing.T) {
	testFeedItemBodyEditReplacesImportedEditor(t, storage.FixtureRecord{
		Fields:        map[string]storage.Value{"Body": storage.StringValue("Before")},
		ExplicitNulls: []string{"lasteditbyid"},
	})
}

func TestFeedItemBodyEditReplacesImportedEditorAlias(t *testing.T) {
	testFeedItemBodyEditReplacesImportedEditor(t, storage.FixtureRecord{
		Fields: map[string]storage.Value{
			"Body":         storage.StringValue("Before"),
			"lasteditbyid": storage.IDValue("005000000000099"),
		},
	})
}

func testFeedItemBodyEditReplacesImportedEditor(t *testing.T, post storage.FixtureRecord) {
	t.Helper()
	const id = "0D5000000000001"
	post.ID = id
	for _, api := range []string{"62.0", "67.0"} {
		for _, route := range []string{"apex", "engine"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				org := storage.NewOrgState()
				org.APIVersion = api
				storage.EnsureStandardObject(&org, "FeedItem")
				fixture := storage.NewFixture()
				fixture.Objects = []storage.FixtureObject{{Name: "FeedItem", Records: []storage.FixtureRecord{post}}}
				if err := storage.ApplyFixture(&org, fixture); err != nil {
					t.Fatal(err)
				}

				source := `Id feedId = '` + id + `';`
				if route == "apex" {
					source += `update new FeedItem(Id = feedId, Body = 'After');`
				} else {
					engine := dml.NewEngine(&org)
					update := storage.Record{
						Object: "FeedItem", ID: id,
						Fields: map[string]storage.Value{"Body": storage.StringValue("After")},
					}
					if result := engine.Update([]storage.Record{update})[0]; !result.Success {
						t.Fatal(result.Error)
					}
				}
				source += `
					FeedItem saved = [SELECT LastEditById FROM FeedItem WHERE Id = :feedId];
					System.assertEquals(UserInfo.getUserId(), saved.LastEditById);
				`
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				machine.SetOrg(&org)
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
				saved := org.Objects["FeedItem"].Records[id]
				if saved.HasExplicitNull("LastEditById") {
					t.Fatal("stored editor still has an explicit null marker")
				}
				canonical, canonicalOK := saved.GetField("LastEditById")
				lowercase, lowercaseOK := saved.GetField("lasteditbyid")
				if !canonicalOK || !lowercaseOK || canonical.Kind != lowercase.Kind || canonical.ID != lowercase.ID {
					t.Fatalf("stored editor disagrees across field spellings: %v and %v", canonical, lowercase)
				}
			})
		}
	}
}
