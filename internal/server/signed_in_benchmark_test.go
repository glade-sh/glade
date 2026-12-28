package server

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func addLinkedFiles(t testing.TB, f signedInFixture, n int) storage.ID {
	t.Helper()
	org := f.s.Org
	for _, name := range []string{"ContentDocument", "ContentDocumentLink"} {
		storage.EnsureStandardObject(org, name)
	}
	docs, links := org.Objects["ContentDocument"], org.Objects["ContentDocumentLink"]
	gen := storage.NewRuntimeIDGeneratorForOrg(org)
	var first storage.ID
	for i := 0; i < n; i++ {
		id, err := gen.Next("ContentDocument")
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = id
		}
		link, err := gen.Next("ContentDocumentLink")
		if err != nil {
			t.Fatal(err)
		}
		docs.PutRecord(id, storage.Record{ID: id, Object: "ContentDocument", System: storage.SystemFields{OwnerID: defaultLocalUserID}, Fields: map[string]storage.Value{"Title": storage.StringValue("Report")}})
		links.PutRecord(link, storage.Record{ID: link, Object: "ContentDocumentLink", Fields: map[string]storage.Value{"ContentDocumentId": storage.IDValue(id), "LinkedEntityId": storage.IDValue(f.visible), "Visibility": storage.StringValue("AllUsers"), "ShareType": storage.StringValue("V")}})
	}
	org.Objects["ContentDocument"], org.Objects["ContentDocumentLink"] = docs, links
	return first
}

func BenchmarkSignedInReads(b *testing.B) {
	f := signedInServer(b, "Standard User", "68.0", 9999)
	file := addLinkedFiles(b, f, 10000)
	for _, role := range []string{"Admin", "Restricted"} {
		reader := f
		if role == "Admin" {
			reader.actor = ""
		}
		for _, op := range []struct{ name, method, path, body, want string }{
			{"GET", "GET", "sobjects/Entry__c/" + string(f.visible) + "?fields=Name", "", "Visible"},
			{"LDS", "POST", "/lightning/wire/getRecord", fmt.Sprintf(`{"recordId":%q,"fields":["Entry__c.Name"]}`, f.visible), "Visible"},
			{"File", "GET", "sobjects/ContentDocument/" + string(file) + "?fields=Title", "", "Report"},
			{"Files", "POST", "/lightning/wire/recordPickerSearch", `{"objectApiName":"ContentDocument","fields":["Title"],"pageSize":7}`, "Report"},
		} {
			b.Run(role+"/"+op.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					w := reader.request(op.method, op.path, op.body)
					body := w.Body.String()
					if w.Code != 200 || !strings.Contains(body, op.want) || op.name == "Files" && strings.Count(body, `"id":`) != 7 {
						b.Fatalf("%s: unexpected response (%d)", op.name, w.Code)
					}
				}
			})
		}
	}
}
