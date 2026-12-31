package server

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
)

// meetHost serves a project with the object Meet__c. files adds files below
// force-app/main/default. read gives what a class of the project reads.
func meetHost(t *testing.T, files map[string]string) (h *Server, read func(name, expression string) string) {
	t.Helper()
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata"`
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	write := func(name, body string) { writeServerTestFile(t, filepath.Join(base, name), body) }
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	write("objects/Meet__c/Meet__c.object-meta.xml", `<CustomObject`+ns+`><label>Meet</label><pluralLabel>Meets</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	for name, kind := range map[string]string{"At__c": `<type>DateTime</type>`, "Clock__c": `<type>Time</type>`, "Day__c": `<type>Date</type>`, "Amount__c": `<type>Currency</type><precision>12</precision><scale>2</scale>`} {
		write("objects/Meet__c/fields/"+name+".field-meta.xml", `<CustomField`+ns+`><fullName>`+name+`</fullName><label>`+strings.TrimSuffix(name, "__c")+`</label>`+kind+`</CustomField>`)
	}
	write("classes/Probe.cls", `public without sharing class Probe {
	static Meet__c load(String name) { return [SELECT At__c, Clock__c FROM Meet__c WHERE Name = :name]; }
	public static String read(String name, String what) {
		try {
			if (what == 'gmt') return load(name).At__c.formatGmt('yyyy-MM-dd HH:mm:ss');
			if (what == 'add') return load(name).At__c.addHours(1).formatGmt('yyyy-MM-dd HH:mm:ss');
			if (what == 'assign') { Datetime d = load(name).At__c; return d == null ? 'null' : String.valueOf(d.getTime()); }
			if (what == 'hour') return String.valueOf(load(name).Clock__c.hour()) + ':' + String.valueOf(load(name).Clock__c.minute());
		} catch (Exception e) { return 'caught ' + e.getTypeName() + ': ' + e.getMessage(); }
		return '?';
	}
}`)
	write("classes/Probe.cls-meta.xml", `<ApexClass`+ns+`><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	for name, body := range files {
		write(name, body)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	shape, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, shape)
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(index)
	h = NewWithSource(&org, source)
	h.SetProjectIndex(index)
	t.Cleanup(func() { h.ResetLightningCache(); h.Close() })
	if h.runtimeErr != nil {
		t.Fatal(h.runtimeErr)
	}
	return h, func(name, what string) string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/services/data/v62.0/tooling/executeAnonymous?anonymousBody="+url.QueryEscape("System.assert(false, Probe.read('"+name+"', '"+what+"'));"), nil))
		var out struct{ ExceptionMessage, CompileProblem string }
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			return w.Body.String()
		}
		return strings.TrimPrefix(out.ExceptionMessage+out.CompileProblem, "System.AssertException: Assertion Failed: ")
	}
}

func meetRecord(h *Server, name string) (record storage.Record) {
	for id, row := range h.Org.Objects["Meet__c"].Records {
		if row.Fields["Name"].String == name && !row.System.IsDeleted {
			record, record.ID = row, id
		}
	}
	return record
}

// Whatever a page sends for a datetime or a time, the record holds it in the
// form of the field, and Apex can work with it. Other text is refused. The user
// lives in Los Angeles.
func TestPagesStoreTimesInTheirForm(t *testing.T) {
	h, read := meetHost(t, nil)
	send := func(method, path, body string) string {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Body.String()
	}
	const page = "/services/data/v65.0/glade/db-manager/objects/Meet__c/records"
	descriptor := visualforce.RemoteObjectsDescriptor{Models: []visualforce.RemoteObjectModelDescriptor{{Name: "Meet__c", JSName: "Meet", Fields: []visualforce.RemoteObjectFieldDescriptor{{Name: "Name", JSName: "Name"}, {Name: "At__c", JSName: "At__c"}, {Name: "Clock__c", JSName: "Clock__c"}}}}}
	remote := func(operation, id string, fields map[string]any) string {
		data := visualforce.RemoteObjectData{Org: h.Org, Zone: userZone(storage.Record{}, h.Org), Engine: func() visualforce.RemoteObjectEngine { return plainDML(h.Org) }}
		answer, _ := json.Marshal(data.Dispatch(descriptor, visualforce.RemoteObjectCRUDRequest{Operation: operation, ObjectName: "Meet__c", IDs: []string{id}, Fields: fields}))
		return string(answer)
	}
	routes := map[string]func(name, id, field, text string) string{
		"wire create": func(name, _, field, text string) string {
			return send("POST", "/lightning/wire/createRecord", `{"apiName":"Meet__c","fields":{"Name":"`+name+`","`+field+`":"`+text+`"}}`)
		},
		"wire update": func(_, id, field, text string) string {
			return send("POST", "/lightning/wire/updateRecord", `{"fields":{"Id":"`+id+`","`+field+`":"`+text+`"}}`)
		},
		"ui api": func(name, _, field, text string) string {
			return send("POST", "/services/data/v65.0/ui-api/records", `{"apiName":"Meet__c","fields":{"Name":"`+name+`","`+field+`":"`+text+`"}}`)
		},
		"database create": func(name, _, field, text string) string {
			return send("POST", page, `{"fields":{"Name":{"state":"value","value":"`+name+`"},"`+field+`":{"state":"value","value":"`+text+`"}}}`)
		},
		"database update": func(_, id, field, text string) string {
			return send("PATCH", page+"/"+id, `{"fields":{"`+field+`":{"state":"value","value":"`+text+`"}}}`)
		},
		"remote create": func(name, _, field, text string) string {
			return remote("create", "", map[string]any{"Name": name, field: text})
		},
		"remote update": func(_, id, field, text string) string { return remote("update", id, map[string]any{field: text}) },
	}
	for route, save := range routes {
		for _, tc := range []struct {
			field, text string
			stored      storage.Value
			what, apex  string
		}{
			{"At__c", "2026-12-28T10:11:00.000Z", storage.DateTimeValue("2026-12-28T10:11:00Z"), "add", "2026-12-28 11:11:00"},
			{"At__c", "2026-12-28T10:11:00+02:00", storage.DateTimeValue("2026-12-28T08:11:00Z"), "gmt", "2026-12-28 08:11:00"},
			{"At__c", "2026-12-28T10:11", storage.DateTimeValue("2026-12-28T18:11:00Z"), "gmt", "2026-12-28 18:11:00"},
			{"At__c", "2026-07-01T10:11", storage.DateTimeValue("2026-07-01T17:11:00Z"), "gmt", "2026-07-01 17:11:00"},
			{"At__c", "", storage.Value{}, "assign", "null"},
			{"At__c", "Dec 29, 2026", storage.Value{}, "", "Dec 29, 2026"},
			{"At__c", "12/29/2026, 9:30 AM", storage.Value{}, "", "12/29/2026, 9:30 AM"},
			{"Clock__c", "09:30", storage.StringValue("09:30:00.000Z"), "hour", "9:30"},
			{"Clock__c", "9:30 PM", storage.StringValue("21:30:00.000Z"), "hour", "21:30"},
			{"Clock__c", "10:11:12.000Z", storage.StringValue("10:11:12.000Z"), "hour", "10:11"},
			{"Clock__c", "soon", storage.Value{}, "", "soon"},
		} {
			name := route + " " + tc.field + " <" + tc.text + ">"
			id, before := "", storage.Record{}
			if strings.HasSuffix(route, "update") {
				var saved struct{ ID string }
				if err := json.Unmarshal([]byte(send("POST", "/services/data/v67.0/sobjects/Meet__c", `{"Name":"`+name+`","At__c":"2026-01-02T03:04:05Z","Clock__c":"01:02:03.000Z"}`)), &saved); err != nil || saved.ID == "" {
					t.Fatal(name, err)
				}
				id, before = saved.ID, meetRecord(h, name)
			}
			answer := save(name, id, tc.field, tc.text)
			record := meetRecord(h, name)
			if tc.what == "" {
				if !strings.Contains(answer, tc.apex) || record.ID != before.ID || !reflect.DeepEqual(record.Fields[tc.field], before.Fields[tc.field]) {
					t.Errorf("%s: not refused: %+v, %s", name, record.Fields, answer)
				}
				continue
			}
			if got := record.Fields[tc.field]; record.ID == "" || got.Kind != tc.stored.Kind && got.Kind != storage.ValueNull || got.String != tc.stored.String {
				t.Errorf("%s: stored %+v, want %+v: %s", name, got, tc.stored, answer)
			}
			if got := read(name, tc.what); got != tc.apex {
				t.Errorf("%s: Apex reads %q, want %q", name, got, tc.apex)
			}
		}
	}
}
