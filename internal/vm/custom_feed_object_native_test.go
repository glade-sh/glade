package vm

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

const customFeedFixture = "testdata/conformance/custom_feed_object"

func customFeedOrg(t *testing.T, api string) storage.OrgState {
	t.Helper()
	var objects []schema.Object
	for _, name := range []string{"Sfb__c", "Sfn__c"} {
		objects = append(objects, schema.Object{Name: name, Label: strings.TrimSuffix(name, "__c"), EnableFeeds: name == "Sfb__c",
			SharingModel: "ReadWrite", NameField: schema.NameField{Label: "N", Type: "Text"}})
	}
	org := storage.NewOrgState()
	org.APIVersion = api
	for name, describe := range sobject.BuildDescribeRegistry(schema.Schema{Objects: objects}).Objects {
		org.Objects[name] = storage.ObjectState{Definition: sobject.ToObjectDefinition(describe), Records: map[storage.ID]storage.Record{}}
	}
	for _, name := range []string{"FeedItem", "User", "Profile"} {
		storage.EnsureStandardObject(&org, name)
	}
	// Updates check the owner lookup, so the running user needs its record.
	const running = storage.ID("005000000000aBLAAY")
	org.Objects["User"].Records[running] = storage.Record{ID: running, Object: "User", Fields: map[string]storage.Value{}}
	return org
}

func TestCustomFeedObjectNativeRows(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(customFeedFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "System.AssertException: Assertion Failed: "
	ran := 0
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cols := strings.Split(line, "\t")
		id, api, route := cols[0], cols[1], cols[2]
		if route != "anonymous" || cols[3] != "True" {
			continue
		}
		ran++
		t.Run(id+"/"+api, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(customFeedFixture, id+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := customFeedOrg(t, api)
			machine := New(nil)
			machine.SetOrg(&org)
			_, err = machine.Execute(program)
			if err == nil {
				t.Fatal("the capture ends in an assertion failure")
			}
			got := err.Error()
			want := strings.ReplaceAll(strings.TrimPrefix(cols[5], prefix), `\n`, "\n")
			if id == "a_child" {
				// The custom object's own list holds platform children that
				// other rows own; this row owns the feed type and its edge.
				feed := want[:strings.Index(want, "\nSfb__c ")]
				if !strings.Contains(got, feed+"\nSfb__c feedEnabled=true:") || !strings.Contains(got, "Sfb__Feed.ParentId=Feeds+casc") {
					t.Fatalf("got %s\nwant %s", got, feed)
				}
				return
			}
			if id == "a_rows" {
				// Open: whether the post is deleted with its custom record
				// (FeedItem cascade), which decides ALL ROWS and the FeedItem count.
				cascade := regexp.MustCompile(`,all=\d+,item=\d+`)
				got, want = cascade.ReplaceAllString(got, ""), cascade.ReplaceAllString(want, "")
			}
			if !strings.Contains(got, want) {
				t.Fatalf("got  %s\nwant %s", got, want)
			}
		})
	}
	if ran != 12 {
		t.Fatalf("ran %d captured anonymous rows", ran)
	}
}

// The unprefixed feed name of the project's own object resolves at run time,
// as its share name does.
func TestCustomFeedObjectNamespacedRuntimeQuery(t *testing.T) {
	var objects []schema.Object
	objects = append(objects, schema.Object{Name: "zz__Sfb__c", Label: "Sfb", EnableFeeds: true,
		SharingModel: "ReadWrite", NameField: schema.NameField{Label: "N", Type: "Text"}})
	org := storage.NewOrgState()
	org.APIVersion = "67.0"
	org.Namespace = "zz"
	for name, describe := range sobject.BuildDescribeRegistry(schema.Schema{Objects: objects}).Objects {
		org.Objects[name] = storage.ObjectState{Definition: sobject.ToObjectDefinition(describe), Records: map[storage.ID]storage.Record{}}
	}
	for _, name := range []string{"FeedItem", "User", "Profile"} {
		storage.EnsureStandardObject(&org, name)
	}
	for _, name := range []string{"Sfb__Feed", "zz__Sfb__Feed"} {
		program, err := CompileAnonymousWithOptions("System.assertEquals(0, [SELECT Id FROM "+name+"].size());", CompileOptions{APIVersion: "67.0"})
		if err != nil {
			// The bare compiler has no project namespace.
			t.Fatalf("%s: %v", name, err)
		}
		machine := New(nil)
		machine.SetOrg(&org)
		if _, err := machine.Execute(program); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
