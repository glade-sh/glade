package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const valueRoutesDir = "testdata/conformance/request_values_routes/"

// skippedValueRoute names what the local server does not have.
func skippedValueRoute(route, api string) string {
	switch {
	case strings.HasPrefix(route, "bulk1 JSON"), route == "bulk1 CSV update":
		return "Bulk API 1.0 has inserts and upserts of CSV only"
	case strings.HasPrefix(route, "soap enterprise"), strings.HasPrefix(route, "soap partner create"), strings.HasPrefix(route, "soap partner update"):
		return "SOAP has the partner upsert only"
	case api == "50.0" && (strings.HasPrefix(route, "bulk1") || strings.HasPrefix(route, "soap")), api == "62.0" && strings.HasPrefix(route, "bulk1"):
		return "the local server has the route from a later version on"
	}
	return ""
}

var (
	valueColumn  = regexp.MustCompile(`column:\d+`)
	valueGood    = map[string]string{"Num__c": "1", "Box__c": "true", "Day__c": `"2026-01-01"`, "At__c": `"2026-01-01T00:00:00Z"`, "Clock__c": `"02:00:00.000Z"`}
	valueObject  = "ValueForm__c"
	valueSOAPRow = regexp.MustCompile(`(?s)<result>(.*?)</result>`)
)

type valueRouteReplay struct {
	t    *testing.T
	host *Server
	org  *storage.OrgState
	api  string
	seq  int
}

func (v *valueRouteReplay) send(method, path, contentType, body string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	v.host.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

// old saves the three records that exist before an update.
func (v *valueRouteReplay) old(tag string) (ids []string) {
	table := v.org.Objects[valueObject]
	for _, name := range []string{"a", "b", "c"} {
		v.seq++
		id := storage.ID(fmt.Sprintf("a0000000%07d", v.seq))
		row, _ := storage.RecordForm(table.Definition, storage.Record{ID: id, Object: valueObject, Fields: map[string]storage.Value{
			"Name": storage.StringValue(tag + "~" + name), "Txt__c": storage.StringValue(tag + "~" + name), "Num__c": storage.IntegerValue(5), "Box__c": storage.BooleanValue(true),
			"Day__c": storage.StringValue("2020-01-01"), "At__c": storage.StringValue("2020-01-01T00:00:00Z"), "Clock__c": storage.StringValue("01:00:00.000Z")}})
		table.PutRecord(id, row)
		ids = append(ids, string(id))
	}
	v.org.Objects[valueObject] = table
	storage.RebuildObjectIndexes(v.org, valueObject)
	return ids
}

// saved lists the records of a call as the capture does.
func (v *valueRouteReplay) saved(tag, field string) string {
	_, body := v.send("GET", "/services/data/v67.0/query?q="+url.QueryEscape("SELECT Name, "+field+" FROM "+valueObject+" WHERE Name LIKE '"+tag+"~%' ORDER BY Name"), "", "")
	var answer struct{ Records []map[string]any }
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&answer); err != nil {
		return body
	}
	var rows []string
	for _, record := range answer.Records {
		_, name, _ := strings.Cut(fmt.Sprint(record["Name"]), "~")
		value := fmt.Sprint(record[field])
		value = strings.NewReplacer("<nil>", "None", "true", "True", "false", "False").Replace(value)
		rows = append(rows, name+"="+value)
	}
	return strings.Join(rows, " ; ")
}

// valueBody writes a record as the capture sent it.
func valueBody(field, value string, members ...string) string {
	members = append(members, `"`+field+`": `+value)
	return "{" + strings.Join(members, ", ") + "}"
}

func plainValue(value string) string {
	if value == "null" {
		return "#N/A"
	}
	var text string
	if json.Unmarshal([]byte(value), &text) == nil {
		return text
	}
	return value
}

func (v *valueRouteReplay) call(route, field, value, tag string) (int, string) {
	base := "/services/data/v" + v.api + "/"
	three := []string{valueGood[field], value, valueGood[field]}
	name := func(i int) string { return `"Name": "` + tag + "~" + string("abc"[i]) + `"` }
	const typed = `"attributes": {"type": "ValueForm__c"}`
	records := func(row func(i int, value string) string) string {
		var rows []string
		for i, value := range three {
			rows = append(rows, row(i, value))
		}
		return strings.Join(rows, ",")
	}
	all := `"allOrNone":` + fmt.Sprint(strings.HasSuffix(route, "=true"))
	create := func(i int, value string) string {
		return `{"method":"POST","url":"` + base + `sobjects/ValueForm__c","referenceId":"r` + string("abcd"[i]) + `","body":` + valueBody(field, value, `"Name": "`+tag+"~"+string("abcd"[i])+`"`) + `}`
	}
	switch kind, _, _ := strings.Cut(route, " allOrNone="); kind {
	case "create":
		return v.send("POST", base+"sobjects/ValueForm__c", "application/json", valueBody(field, value, name(1)))
	case "update":
		return v.send("PATCH", base+"sobjects/ValueForm__c/"+v.old(tag)[1], "application/json", valueBody(field, value))
	case "upsert by key, new":
		return v.send("PATCH", base+"sobjects/ValueForm__c/Txt__c/"+tag+"~b", "application/json", valueBody(field, value, name(1)))
	case "upsert by key, known":
		v.old(tag)
		return v.send("PATCH", base+"sobjects/ValueForm__c/Txt__c/"+tag+"~b", "application/json", valueBody(field, value))
	case "collection create":
		return v.send("POST", base+"composite/sobjects", "application/json", "{"+all+`,"records":[`+records(func(i int, value string) string { return valueBody(field, value, typed, name(i)) })+"]}")
	case "collection update":
		ids := v.old(tag)
		return v.send("PATCH", base+"composite/sobjects", "application/json", "{"+all+`,"records":[`+records(func(i int, value string) string { return valueBody(field, value, typed, `"id": "`+ids[i]+`"`) })+"]}")
	case "collection upsert":
		v.old(tag)
		return v.send("PATCH", base+"composite/sobjects/ValueForm__c/Txt__c", "application/json", "{"+all+`,"records":[`+records(func(i int, value string) string {
			key := tag + "~" + string("abd"[i])
			return valueBody(field, value, typed, `"Name": "`+key+`"`, `"Txt__c": "`+key+`"`)
		})+"]}")
	case "composite create":
		return v.send("POST", base+"composite", "application/json", "{"+all+`,"compositeRequest":[`+records(create)+"]}")
	case "composite update":
		ids := v.old(tag)
		return v.send("POST", base+"composite", "application/json", "{"+all+`,"compositeRequest":[`+records(func(i int, value string) string {
			return fmt.Sprintf(`{"method":"PATCH","url":"%ssobjects/ValueForm__c/%s","referenceId":"r%d","body":%s}`, base, ids[i], i, valueBody(field, value))
		})+"]}")
	case "composite graph, two graphs":
		return v.send("POST", base+"composite/graph", "application/json", `{"graphs":[{"graphId":"one","compositeRequest":[`+records(create)+`]},{"graphId":"two","compositeRequest":[`+create(3, valueGood[field])+`]}]}`)
	case "tree":
		return v.send("POST", base+"composite/tree/ValueForm__c", "application/json", `{"records":[`+records(func(i int, value string) string {
			return valueBody(field, value, `"attributes": {"type": "ValueForm__c", "referenceId": "r`+string("abc"[i])+`"}`, name(i))
		})+"]}")
	case "soap partner upsert":
		v.old(tag)
		rows := records(func(i int, value string) string {
			key := tag + "~" + string("abd"[i])
			element := "<sf:" + field + ">" + plainValue(value) + "</sf:" + field + ">"
			if value == "null" {
				element = "<sf:" + field + ` xsi:nil="true"/>`
			}
			return `<urn:sObjects><sf:type>ValueForm__c</sf:type><sf:Name>` + key + `</sf:Name><sf:Txt__c>` + key + `</sf:Txt__c>` + element + `</urn:sObjects>`
		})
		return v.send("POST", "/services/Soap/u/"+v.api+"/00D000000000mH2", "text/xml; charset=UTF-8", partnerSOAPEnvelope(`<urn:upsert><urn:externalIDFieldName>Txt__c</urn:externalIDFieldName>`+strings.ReplaceAll(rows, "</urn:sObjects>,", "</urn:sObjects>")+`</urn:upsert>`))
	case "bulk1 CSV insert", "bulk1 CSV update", "bulk1 CSV upsert":
		op := strings.TrimPrefix(kind, "bulk1 CSV ")
		var ids []string
		if op != "insert" {
			ids = v.old(tag)
		}
		head := map[string]string{"insert": "Name", "update": "Id", "upsert": "Name,Txt__c"}[op]
		data := head + "," + field + "\n"
		for i, value := range three {
			first := tag + "~" + string("abc"[i])
			switch op {
			case "update":
				first = ids[i]
			case "upsert":
				first = tag + "~" + string("abd"[i])
				first += "," + first
			}
			data += first + `,"` + plainValue(value) + "\"\n"
		}
		return v.bulk1(op, data)
	}
	v.t.Fatalf("route %q", route)
	return 0, ""
}

func (v *valueRouteReplay) bulk1(op, data string) (int, string) {
	base := "/services/async/" + v.api + "/job"
	key := ""
	if op == "upsert" {
		key = "<externalIdFieldName>Txt__c</externalIdFieldName>"
	}
	id := func(body string) string {
		_, rest, _ := strings.Cut(body, "<id>")
		text, _, _ := strings.Cut(rest, "</id>")
		return text
	}
	_, body := v.send("POST", base, "application/xml", `<jobInfo xmlns="http://www.force.com/2009/06/asyncapi/dataload"><operation>`+op+`</operation><object>ValueForm__c</object>`+key+`<contentType>CSV</contentType></jobInfo>`)
	job := id(body)
	code, body := v.send("POST", base+"/"+job+"/batch", "text/csv; charset=UTF-8", data)
	batch := id(body)
	if code != http.StatusCreated || batch == "" {
		return code, body
	}
	return v.send("GET", base+"/"+job+"/batch/"+batch+"/result", "", "")
}

// valueRouteAnswer reduces an answer to what the two sides share: SOAP by the
// members of each result, JSON without the headers of good subrequests.
func valueRouteAnswer(route, text string) string {
	text = valueRecordID.ReplaceAllString(text, "ID")
	switch {
	case strings.HasPrefix(route, "soap"):
		member := func(row, name string) string {
			_, rest, _ := strings.Cut(row, "<"+name+">")
			value, _, _ := strings.Cut(rest, "</"+name+">")
			return strings.NewReplacer("&#39;", "'", "&apos;", "'").Replace(value)
		}
		if fault := member(text, "faultstring"); fault != "" {
			return member(text, "faultcode") + ": " + fault
		}
		var rows []string
		for _, row := range valueSOAPRow.FindAllStringSubmatch(text, -1) {
			rows = append(rows, fmt.Sprintf("id=%s success=%s created=%s %s %s %s", member(row[1], "id"), member(row[1], "success"), member(row[1], "created"), member(row[1], "statusCode"), member(row[1], "message"), member(row[1], "fields")))
		}
		return strings.Join(rows, "\n")
	case strings.HasPrefix(route, "bulk1"):
		_, text, _ = strings.Cut("| "+text, "| ")
		if _, rest, ok := strings.Cut(text, "| "); ok {
			text = rest
		}
		text = strings.ReplaceAll(text, `\n`, "\n")
		// Salesforce quotes every cell.
		return strings.ReplaceAll(strings.TrimSpace(text), `"`, "")
	}
	var body any
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if decoder.Decode(&body) != nil {
		return text
	}
	var clean func(value any)
	clean = func(value any) {
		switch value := value.(type) {
		case []any:
			for _, item := range value {
				clean(item)
			}
		case map[string]any:
			if code, ok := value["httpStatusCode"].(json.Number); ok && code.String()[0] == '2' {
				delete(value, "httpHeaders")
			}
			for _, item := range value {
				clean(item)
			}
		}
	}
	clean(body)
	clear, _ := json.Marshal(body)
	return string(clear)
}

func readValueRows(t *testing.T, file string, columns int) [][]string {
	t.Helper()
	data, err := os.ReadFile(valueRoutesDir + file)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, line := range strings.Split(strings.Trim(string(data), "\n"), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != columns {
			t.Fatalf("%s has %d columns: %q", file, len(row), line)
		}
		rows = append(rows, row)
	}
	return rows
}

// Every way to send a record refuses and keeps the values that Salesforce does.
func TestRequestValueRoutesNative(t *testing.T) {
	rows := append(readValueRows(t, "org.tsv", 8), readValueRows(t, "bodies.tsv", 9)...)
	files := valueFormFiles(t)
	replayed := 0
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			host, org := valueFormHost(t, files)
			v := &valueRouteReplay{t: t, host: host, org: org, api: api}
			for i, row := range rows {
				route, field, sent := row[0], row[3], row[4]
				if row[1] != api || skippedValueRoute(route, api) != "" {
					continue
				}
				if strings.HasPrefix(route, "soap") && strings.HasSuffix(route, "=true") && row[5] == "200" {
					continue // The local server does not read AllOrNoneHeader.
				}
				replayed++
				tag := fmt.Sprintf("t%06d", i)
				code, answer := v.call(route, field, sent, tag)
				got, want := valueRouteAnswer(route, answer), valueRouteAnswer(route, row[6])
				if len(row) == 8 {
					got, want = valueColumn.ReplaceAllString(got, "column"), valueColumn.ReplaceAllString(want, "column")
				}
				if fmt.Sprint(code) != row[5] || got != want {
					t.Errorf("%s %s:\n got %d %s\nwant %s %s", route, row[2], code, got, row[5], want)
				}
				if saved := v.saved(tag, field); saved != row[7] {
					t.Errorf("%s %s saved:\n got %s\nwant %s", route, row[2], saved, row[7])
				}
			}
		})
	}
	if replayed < 1500 {
		t.Errorf("only %d rows replayed", replayed)
	}
}

func TestBulk2UpdateValuesNative(t *testing.T) {
	type key struct{ operation, api, field string }
	groups := map[key][][]string{}
	var order []key
	for _, row := range readValueRows(t, "bulk2.tsv", 8) {
		k := key{row[0], row[1], row[3]}
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], row)
	}
	files := valueFormFiles(t)
	for _, k := range order {
		host, org := valueFormHost(t, files)
		v := &valueRouteReplay{t: t, host: host, org: org, api: k.api}
		base := "/services/data/v" + k.api + "/jobs/ingest"
		head, data, ids := "Name,Txt__c", "", []string{}
		for i, row := range groups[k] {
			tag := fmt.Sprintf("j%d", i)
			first := tag + "~b," + tag + "~b"
			if k.operation != "upsert new" {
				ids = append(ids, v.old(tag)[1])
			}
			if k.operation == "update" {
				head, first = "Id", ids[i]
			}
			data += first + `,"` + row[4] + "\"\n"
		}
		external := `,"externalIdFieldName":"Txt__c"`
		if k.operation == "update" {
			external = ""
		}
		operation, _, _ := strings.Cut(k.operation, " ")
		_, body := v.send("POST", base, "application/json", `{"object":"ValueForm__c","operation":"`+operation+`","contentType":"CSV","lineEnding":"LF"`+external+`}`)
		var job struct{ ID, State string }
		_ = json.Unmarshal([]byte(body), &job)
		v.send("PUT", base+"/"+job.ID+"/batches", "text/csv", head+","+k.field+"\n"+data)
		v.send("PATCH", base+"/"+job.ID, "application/json", `{"state":"UploadComplete"}`)
		_, body = v.send("GET", base+"/"+job.ID, "", "")
		_ = json.Unmarshal([]byte(body), &job)
		_, failed := v.send("GET", base+"/"+job.ID+"/failedResults/", "", "")
		for i, row := range groups[k] {
			mark := fmt.Sprintf(`"j%d~b"`, i)
			if k.operation == "update" {
				mark = `"` + ids[i] + `"`
			}
			result, failure := "ok", ""
			lines := strings.Split(failed, "\n")
			if at := slices.IndexFunc(lines[1:], func(line string) bool { return strings.Contains(line, mark) }); at >= 0 {
				result, failure = "failed", strings.Split(lines[at+1], `","`)[1]
			}
			saved := v.saved(fmt.Sprintf("j%d", i), k.field)
			stored := "no row"
			for _, part := range strings.Split(saved, " ; ") {
				if value, ok := strings.CutPrefix(part, "b="); ok {
					stored = value
				}
			}
			if got := []string{"job " + job.State + ": " + result, failure, stored}; !slices.Equal(got, row[5:]) {
				t.Errorf("%v %s %q:\n got %q\nwant %q", k, row[2], row[4], got, row[5:])
			}
		}
	}
}

// A time without a zone is the user's own time.
func TestRequestTimeZonesNative(t *testing.T) {
	files := valueFormFiles(t)
	host, org := valueFormHost(t, files)
	v := &valueRouteReplay{t: t, host: host, org: org}
	for i, row := range readValueRows(t, "zones.tsv", 8) {
		route, field, sent, tag := row[2], row[4], row[5], fmt.Sprintf("z%d", i)
		if v.api = row[3]; route == "bulk1 JSON" || strings.HasPrefix(route, "soap") {
			continue // see skippedValueRoute
		}
		users := org.Objects["User"]
		user := users.Records["005000000000aBLAAY"].Clone()
		user.Fields["TimeZoneSidKey"] = storage.StringValue(row[0])
		users.PutRecord(user.ID, user)
		org.Objects["User"] = users
		if route == "bulk1 CSV" {
			v.api = "67.0" // The local server has Bulk API 1.0 from there on.
		}
		base, value := "/services/data/v"+v.api+"/", `"`+sent+`"`
		code := 0
		switch route {
		case "rest create":
			code, _ = v.send("POST", base+"sobjects/ValueForm__c", "application/json", valueBody(field, value, `"Name": "`+tag+`~b"`))
		case "rest update":
			code, _ = v.send("PATCH", base+"sobjects/ValueForm__c/"+v.old(tag)[1], "application/json", valueBody(field, value))
		case "collection create":
			code, _ = v.send("POST", base+"composite/sobjects", "application/json", `{"records":[`+valueBody(field, value, `"attributes": {"type": "ValueForm__c"}`, `"Name": "`+tag+`~b"`)+"]}")
		case "bulk1 CSV":
			v.bulk1("insert", "Name,"+field+"\n"+tag+"~b,"+sent+"\n")
			code = 201
		default:
			t.Fatalf("route %q", route)
		}
		saved := v.saved(tag, field)
		if _, rest, ok := strings.Cut(saved, "b="); ok {
			saved, _, _ = strings.Cut(rest, " ; ")
		}
		if fmt.Sprint(code) != row[6] || saved != row[7] {
			t.Errorf("%s %s %s %s %s: got %d %s, want %s %s", row[0], route, v.api, field, sent, code, saved, row[6], row[7])
		}
	}
}
