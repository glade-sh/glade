package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// The inputs of the local pages in a real browser. The user lives in Los Angeles
// and the browser in Tokyo. An input shows and takes the user's time, the page
// sends UTC, and a save without a change changes nothing.
func TestPageTimesInBrowser(t *testing.T) {
	repo, playwright := l08BrowserEnvironment(t)
	const page = `import { LightningElement } from 'lwc';
import { updateRecord } from 'lightning/uiRecordApi';
const query = new URLSearchParams(window.location.search);
export default class Page extends LightningElement {
  recordId = query.get('id'); field = query.get('field'); type = query.get('type'); value = query.get('value');
  fields = ['At__c', 'Clock__c', 'Day__c', 'Amount__c'];
  note(event) { (window.pageEvents ||= []).push(event.type + ' ' + JSON.stringify(event.detail.fields || event.detail.value)); }
  keep(event) { this.next = event.detail.value; this.note(event); }
  save() { if (this.next !== undefined) updateRecord({ fields: { Id: this.recordId, [this.field]: this.next } }); }
}`
	files := map[string]string{}
	for name, body := range map[string]string{
		"meetForm":  `<lightning-record-form record-id={recordId} object-api-name="Meet__c" fields={fields} mode="edit" onsubmit={note}></lightning-record-form>`,
		"meetEdit":  `<lightning-record-edit-form record-id={recordId} object-api-name="Meet__c" onsubmit={note}><lightning-input-field field-name={field} onchange={note}></lightning-input-field><lightning-button type="submit" label="Save"></lightning-button></lightning-record-edit-form>`,
		"meetInput": `<lightning-input type={type} label="Value" value={value} onchange={keep}></lightning-input><lightning-button label="Save" onclick={save}></lightning-button>`,
	} {
		files["lwc/"+name+"/"+name+".html"] = `<template>` + body + `</template>`
		files["lwc/"+name+"/"+name+".js"] = page
		files["lwc/"+name+"/"+name+".js-meta.xml"] = `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><isExposed>true</isExposed></LightningComponentBundle>`
	}
	h, read := meetHost(t, files)
	const at, clock, day = "2026-12-28T10:11:12Z", "10:11:12.000Z", "2026-12-28"
	add := func(name, at string) string {
		var saved struct{ ID string }
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/services/data/v67.0/sobjects/Meet__c", strings.NewReader(`{"Name":"`+name+`","Clock__c":"`+clock+`","Day__c":"`+day+`","Amount__c":1234.5}`)))
		if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil || saved.ID == "" {
			t.Fatalf("create: %s", w.Body)
		}
		state := h.Org.Objects["Meet__c"]
		row := state.Records[storage.ID(saved.ID)]
		row.Fields["At__c"] = storage.DateTimeValue(at)
		state.PutRecord(storage.ID(saved.ID), row)
		h.Org.Objects["Meet__c"] = state
		return saved.ID
	}
	type step struct {
		Selector string  `json:"selector,omitempty"`
		Nth      int     `json:"nth,omitempty"`
		Button   string  `json:"button,omitempty"`
		Value    *string `json:"value,omitempty"`
	}
	type browserCase struct {
		ID     string `json:"id"`
		Path   string `json:"path"`
		Inputs string `json:"inputs"`
		Open   []step `json:"open,omitempty"`
		Steps  []step `json:"steps"`
	}
	type outcome struct {
		before, after       []string
		at, clock, day      string
		sent, event, answer string
	}
	const inputs = "main input:visible"
	type typed map[int]string
	fill := func(selector string, values typed) (steps []step) {
		for i := 0; i < 5; i++ {
			if value, ok := values[i]; ok {
				steps = append(steps, step{Selector: selector, Nth: i, Value: &value})
			}
		}
		return steps
	}
	save := step{Button: "Save"}
	var cases []browserCase
	want := map[string]outcome{}
	shown := []string{"Dec 28, 2026", "2:11 AM", "10:11 AM", "Dec 28, 2026", "1234.5"}
	component := func(id, name, query, stored string, values typed, result outcome) {
		cases = append(cases, browserCase{ID: id, Path: "/lwc/preview/component/c/" + name + "?id=" + add(id, stored) + query, Inputs: inputs, Steps: append(fill(inputs, values), save)})
		want[id] = result
	}
	component("form unchanged", "meetForm", "", at, nil, outcome{before: shown, after: shown, at: at, clock: clock, day: day, sent: `{"fields":{"Id":`})
	component("form changed", "meetForm", "", at, typed{0: "Jul 1, 2026", 1: "9:30 PM", 2: "11:45 PM", 3: "Jan 5, 2027"},
		outcome{before: shown, after: []string{"Jul 1, 2026", "9:30 PM", "11:45 PM", "Jan 5, 2027", "1234.5"}, at: "2026-07-02T04:30:00Z", clock: "23:45:00.000Z", day: "2027-01-05", sent: `"At__c":"2026-07-02T04:30:00.000Z"`})
	component("form with old text", "meetForm", "", "2026-12-28T10:11", nil,
		outcome{before: []string{"2026-12-28T10:11", "", "10:11 AM", "Dec 28, 2026", "1234.5"}, after: []string{"2026-12-28T10:11", "", "10:11 AM", "Dec 28, 2026", "1234.5"}, at: "2026-12-28T10:11", clock: clock, day: day})
	component("field changed", "meetEdit", "&field=At__c", at, typed{1: "09:30"}, outcome{before: shown[:2], after: []string{"Dec 28, 2026", "9:30 AM"}, at: "2026-12-28T17:30:00Z", clock: clock, day: day, event: `change "2026-12-28T17:30:00.000Z"`})
	component("field unreadable", "meetEdit", "&field=At__c", at, typed{1: "soon"}, outcome{before: shown[:2], after: shown[:2], at: at, clock: clock, day: day, event: "change null", answer: "does not match the allowed format"})
	component("field emptied", "meetEdit", "&field=At__c", at, typed{0: "", 1: ""}, outcome{before: shown[:2], after: []string{"", ""}, clock: clock, day: day, sent: `"At__c":null`})
	component("input datetime", "meetInput", "&field=At__c&type=datetime&value=2026-12-28T10:11:12.000Z", at, typed{0: "Dec 29, 2026"}, outcome{before: shown[:2], after: shown[:2], at: "2026-12-29T10:11:12Z", clock: clock, day: day, event: `change "2026-12-29T10:11:12.000Z"`})
	component("input unreadable", "meetInput", "&field=At__c&type=datetime&value=2026-12-28T10:11:12.000Z", at, typed{1: "soon"}, outcome{before: shown[:2], after: shown[:2], at: at, clock: clock, day: day, answer: "does not match the allowed format"})
	component("input time", "meetInput", "&field=Clock__c&type=time&value=10:11:12.000", at, typed{0: "9:30 PM"}, outcome{before: shown[2:3], after: shown[2:3], at: at, clock: "21:30:00.000Z", day: day, event: `change "21:30:00.000"`})
	component("input date", "meetInput", "&field=Day__c&type=date&value=2026-12-28", at, typed{0: "Jan 5, 2027"}, outcome{before: shown[3:4], after: shown[3:4], at: at, clock: clock, day: "2027-01-05", event: `change "2027-01-05"`})
	for _, tc := range []struct {
		id     string
		values typed
		result outcome
	}{
		{"database unchanged", nil, outcome{before: []string{"2026-12-28T02:11"}, after: []string{"2026-12-28T02:11"}, at: at, clock: clock, day: day}},
		{"database changed", typed{0: "2026-07-01T09:30"}, outcome{before: []string{"2026-12-28T02:11"}, after: []string{"2026-07-01T09:30"}, at: "2026-07-01T16:30:00Z", clock: clock, day: day}},
	} {
		const input = `[data-field="At__c"]`
		record := add(tc.id, at)
		cases = append(cases, browserCase{ID: tc.id, Path: "/db/", Inputs: input,
			Open:  []step{{Selector: `[data-action="select-object"][data-object="Meet__c"]`}, {Selector: `[data-action="edit-record"][data-record-id="` + record + `"] td`}},
			Steps: append(fill(input, tc.values), step{Selector: `[data-action="save-record"]`})})
		want[tc.id] = tc.result
	}
	host := httptest.NewServer(h)
	defer host.Close()
	config, err := json.Marshal(map[string]any{"url": host.URL, "cases": cases, "browserZone": "Asia/Tokyo", "playwrightModule": playwright, "executablePath": os.Getenv("GLADE_LWC_BROWSER_EXECUTABLE")})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", filepath.Join(repo, "internal/server/testdata/page_times_browser.mjs"))
	cmd.Stdin = bytes.NewReader(config)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("browser: %v: %s", err, stderr.String())
	}
	var got map[string]struct {
		Before, After, Errors, Events []string
		Sent, Text                    string
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, item := range cases {
		page, expected, record := got[item.ID], want[item.ID], meetRecord(h, item.ID)
		stored := [3]string{record.Fields["At__c"].String, record.Fields["Clock__c"].String, record.Fields["Day__c"].String}
		events := strings.Join(page.Events, "\n")
		if len(page.Errors) != 0 || !reflect.DeepEqual(page.Before, expected.before) || !reflect.DeepEqual(page.After, expected.after) || stored != [3]string{expected.at, expected.clock, expected.day} ||
			!strings.Contains(page.Sent, expected.sent) || !strings.Contains(events, expected.event) || !strings.Contains(page.Text, expected.answer) || record.Fields["Amount__c"].Decimal != "1234.5" {
			t.Errorf("%s: stored %q\n page %+v\n want %+v", item.ID, stored, page, expected)
		}
		if instant, err := time.Parse(time.RFC3339, expected.at); err == nil {
			if apex := read(item.ID, "gmt"); apex != instant.Format("2006-01-02 15:04:05") {
				t.Errorf("%s: Apex reads %q", item.ID, apex)
			}
		}
	}
}
