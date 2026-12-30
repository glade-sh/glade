package server

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const upsertParentDir = "testdata/conformance/upsert_single_parent/"

var (
	upsertParentAnswer = regexp.MustCompile(`^(HTTP \d+ )(.*)( stored \[.*\])$`)
	upsertParentShort  = regexp.MustCompile(`<(visible record|known record|known by id|known by key) as 15>`)
)

// A missing or hidden parent, and a hidden record, in an upsert by external Id,
// a composite request and a tree. The rows user.* are a standard user's, who
// sees only the records that the user owns.
func TestUpsertParentsNative(t *testing.T) {
	data, err := os.ReadFile(upsertParentDir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	h := newParentHost(t, upsertParentDir+"source")
	user := addUpsertParentUser(t, h)
	parent := func(name, more string) string {
		return storage.ID18(h.insert("CpPar__c", `"Name":"`+name+`"`+more))
	}
	mine := `,"OwnerId":"` + string(user) + `"`
	p1, p2, hidden, hidden2, visible := parent("good", ""), parent("good2", ""), parent("hidden", ""), parent("hidden2", ""), parent("mine", mine)
	labels := map[string]string{p1: "P1", p2: "P2", hidden: "hidden parent", hidden2: "hidden parent 2", visible: "visible parent"}
	missing := map[string]string{"deleted": h.missing["CpPar__c"]["deleted"], "never": storage.ID18(p1[:10] + "zZzZ9")}
	objects := map[string]string{"lookup": "CpRow__c", "fixed": "CpDet__c", "reparentable": "CpMov__c"}
	replayed := 0
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 7 {
			t.Fatalf("row %q", line)
		}
		id, api, want := row[0], row[1], row[5]
		parts := strings.Split(id, ".")
		older := api == "50.0" || api == "62.0"
		if older && (parts[0] == "tree" || strings.HasSuffix(id, ".get")) {
			continue // The local server has these routes from another version on.
		}
		replayed++
		object, tag := objects[parts[1]], fmt.Sprintf("cp%d-", i)
		masks := map[string]string{}
		path := "/services/data/v" + api + "/"
		sobjects := path + "sobjects/" + object
		known := func(name, parent, more, mask string) string {
			saved := h.insert(object, fmt.Sprintf(`"Name":"%s","Key__c":"%s","Par__c":"%s"%s`, tag+name, tag+name, parent, more))
			masks[storage.ID18(saved)] = mask
			return saved
		}
		named := func(name, parent string) string {
			if parent == "" {
				return `{"Name":"` + tag + name + `"}`
			}
			return `{"Name":"` + tag + name + `","Par__c":"` + parent + `"}`
		}
		var code int
		var body string
		switch parts[0] {
		case "single":
			sent, key, name := missing[parts[3]], "new", "new"
			if sent != "" {
				masks[sent] = "SENT"
			} else if sent = p2; parts[1] == "fixed" {
				sent = p1
			}
			if parts[2] == "known" {
				known("old", p1, "", "known record")
				key, name = "old", "old changed"
			}
			code, body = h.send("PATCH", sobjects+"/Key__c/"+tag+key, "application/json", named(name, sent))
		case "user":
			sent := map[string]string{"visibleParent": visible, "hiddenParent": hidden, "hiddenParent2": hidden2}[parts[3]]
			if bad := missing[parts[3]]; bad != "" {
				sent, masks[bad] = bad, "SENT"
			}
			method, target, text := "PATCH", sobjects+"/Key__c/"+tag, ""
			switch parts[2] {
			case "new":
				target, text = target+"new", named("new", sent)
			case "visibleRecord":
				holder, more := visible, ""
				if parts[1] == "lookup" {
					more = mine
					if missing[parts[3]] == "" {
						holder = hidden
					}
				}
				known("own", holder, more, "visible record")
				target, text = target+"own", named("own changed", sent)
			case "hiddenRecord":
				record := known("hid", hidden, "", "hidden record")
				target, text = target+"hid", named("hid changed", sent)
				switch parts[3] {
				case "get":
					method, text = "GET", ""
				case "patchById":
					target = sobjects + "/" + record
				case "postSameKey":
					method, target = "POST", sobjects
					text = fmt.Sprintf(`{"Name":"%sdup","Key__c":"%shid","Par__c":"%s"}`, tag, tag, visible)
				}
			}
			h.user = user
			code, body = h.send(method, target, "application/json", text)
			h.user = ""
		case "composite":
			sent := missing[parts[2]]
			masks[sent] = "SENT"
			full := func(name, parent string) string {
				return fmt.Sprintf(`{"Name":"%s","Key__c":"%s","Par__c":"%s"}`, tag+name, tag+name, parent)
			}
			kinds := []string{parts[3]}
			if parts[3] == "all" {
				kinds = []string{"post", "patchId", "patchNew", "patchKnown"}
			}
			requests := [][3]string{{"POST", sobjects, full("first", p1)}}
			for _, kind := range kinds {
				switch kind {
				case "post":
					requests = append(requests, [3]string{"POST", sobjects, full("post", sent)})
				case "patchNew":
					requests = append(requests, [3]string{"PATCH", sobjects + "/Key__c/" + tag + "new", named("new", sent)})
				case "patchId":
					requests = append(requests, [3]string{"PATCH", sobjects + "/" + known(kind, p1, "", "known by id"), named(kind+" changed", sent)})
				default:
					known(kind, p1, "", "known by key")
					requests = append(requests, [3]string{"PATCH", sobjects + "/Key__c/" + tag + kind, named(kind+" changed", sent)})
				}
			}
			requests = append(requests, [3]string{"POST", sobjects, full("last", p1)})
			var text []string
			for i, request := range requests {
				text = append(text, fmt.Sprintf(`{"method":"%s","url":"%s","body":%s,"referenceId":"r%d"}`, request[0], request[1], request[2], i))
			}
			code, body = h.send("POST", path+"composite", "application/json", fmt.Sprintf(`{"allOrNone":%t,"compositeRequest":[%s]}`, parts[4] == "all", strings.Join(text, ",")))
		case "tree":
			sent := missing[parts[2]]
			masks[sent] = "SENT"
			record := func(name, parent string) string {
				return fmt.Sprintf(`{"attributes":{"type":"%s","referenceId":"%s"},"Name":"%s","Key__c":"%s","Par__c":"%s"}`, object, name, tag+name, tag+name, parent)
			}
			records := []string{record("good", p1), record("bad", sent)}
			if parts[3] == "badFirst" {
				records[0], records[1] = records[1], records[0]
			}
			code, body = h.send("POST", path+"composite/tree/"+object, "application/json", `{"records":[`+strings.Join(records, ",")+`]}`)
		default:
			t.Fatalf("case %q", id)
		}
		_, query := h.send("GET", "/services/data/v67.0/query?q="+url.QueryEscape("SELECT Name, Par__c FROM "+object+" WHERE Key__c LIKE '"+tag+"%' ORDER BY Name"), "", "")
		var found struct {
			Records []struct{ Name, Par__c string }
		}
		if err := json.Unmarshal([]byte(query), &found); err != nil {
			t.Fatal(err)
		}
		var stored []string
		for _, record := range found.Records {
			stored = append(stored, strings.TrimPrefix(record.Name, tag)+" in "+labels[storage.ID18(record.Par__c)])
		}
		text := fmt.Sprintf("HTTP %d %s stored [%s]", code, strings.TrimSpace(body), strings.Join(stored, ", "))
		for _, names := range []map[string]string{masks, labels} {
			for id, name := range names {
				text = strings.ReplaceAll(strings.ReplaceAll(text, id, "<"+name+">"), id[:15], "<"+name+" as 15>")
			}
		}
		text = parentRecordID.ReplaceAllString(strings.ReplaceAll(text, tag, ""), "ID")
		// The local server gives the Id of a saved record 15 characters.
		if got, want := upsertParentText(upsertParentShort.ReplaceAllString(text, "<$1>")), upsertParentText(want); got != want {
			t.Errorf("%s %s:\n got %s\nwant %s", id, api, got, want)
		}
	}
	if replayed < 1000 {
		t.Errorf("only %d rows replayed", replayed)
	}
}

// upsertParentText writes the members of the answer's JSON in one order.
func upsertParentText(text string) string {
	part := upsertParentAnswer.FindStringSubmatch(text)
	var value any
	if part == nil || json.Unmarshal([]byte(part[2]), &value) != nil {
		return text
	}
	sorted, _ := json.Marshal(value)
	return part[1] + string(sorted) + part[3]
}

// addUpsertParentUser adds the standard user of the capture, who has the
// permission set CpUser.
func addUpsertParentUser(t *testing.T, h *collectionParentHost) storage.ID {
	t.Helper()
	org := h.server.Org
	const user, assignment = storage.ID("005000000000901"), storage.ID("0Pa000000000901")
	var profile, access storage.ID
	for id, row := range org.Objects["Profile"].Records {
		if storage.ProfileName(row) == "Standard User" {
			profile = id
		}
	}
	for id, row := range org.Objects["PermissionSet"].Records {
		if name, _ := row.GetField("Name"); name.String == "CpUser" {
			access = id
		}
	}
	if profile == "" || access == "" {
		t.Fatalf("profile %q, permission set %q", profile, access)
	}
	put := func(object string, id storage.ID, fields map[string]storage.Value) {
		storage.EnsureStandardObject(org, object)
		state := org.Objects[object]
		state.PutRecord(id, storage.Record{Object: object, ID: id, Fields: fields})
		org.Objects[object] = state
		storage.RebuildObjectIndexes(org, object)
	}
	put("User", user, map[string]storage.Value{"ProfileId": storage.IDValue(profile), "IsActive": storage.BooleanValue(true)})
	put("PermissionSetAssignment", assignment, map[string]storage.Value{"AssigneeId": storage.IDValue(user), "PermissionSetId": storage.IDValue(access)})
	return user
}
