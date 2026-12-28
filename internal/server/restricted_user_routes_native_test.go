package server

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
)

// TestRestrictedUserRoutesNativeConformance replays the access of users of four
// standard profiles and one deployed profile outside Apex tests: describe flags
// of an object and its fields, queries in both modes and a custom permission, by
// Apex REST, a Visualforce page, anonymous Apex and the REST resources. Each row
// names the routes and API versions that answered the same. routes.tsv holds the
// other verbs, page postbacks, SOAP anonymous Apex and queued jobs that answered
// as such a row does; more.tsv adds writes, stripInaccessible, custom settings,
// events and two more profiles. gaps.tsv lists the facts Glade does not match
// yet; a listed fact that starts to match fails the test.
func TestRestrictedUserRoutesNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "restricted_user_routes")
	read := func(name, header string) [][]string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
		if lines[0] != header {
			t.Fatalf("unexpected header of %s: %s", name, lines[0])
		}
		var rows [][]string
		for _, line := range lines[1:] {
			row := strings.Split(line, "\t")
			if len(row) != strings.Count(header, "\t")+1 {
				t.Fatalf("invalid row of %s: %s", name, line)
			}
			rows = append(rows, row)
		}
		return rows
	}
	const header = "profile\tstate\tkind\troutes\tapis\tobservation_json"
	// A row gets its source, and the route and state whose gaps it shares.
	source := func(name string, lines [][]string) [][]string {
		for i := range lines {
			lines[i] = append(lines[i], fmt.Sprintf("%s:%d", name, i+2), "", lines[i][1])
		}
		return lines
	}
	rows := source("org.tsv", read("org.tsv", header))
	rows = append(rows, source("more.tsv", read("more.tsv", header))...)
	recorded := len(rows)
	// routes.tsv names the routes that answered as a row of org.tsv does.
	for line, same := range read("routes.tsv", "profile\tstate\tkinds\troutes\tapis\tanswers_as") {
		route, state, _ := strings.Cut(same[5], " ")
		for _, kind := range strings.Fields(same[2]) {
			for _, api := range strings.Fields(same[4]) {
				found := false
				for _, row := range rows[:recorded] {
					if row[0] == same[0] && row[1] == state && row[2] == kind && slices.Contains(strings.Fields(row[3]), route) && slices.Contains(strings.Fields(row[4]), api) {
						found = true
						rows = append(rows, []string{row[0], same[1], kind, same[3], api, row[5], fmt.Sprintf("routes.tsv:%d, %s", line+2, row[6]), route, state})
					}
				}
				if !found {
					t.Fatalf("no row answers as %v", same)
				}
			}
		}
	}
	const gapHeader = "routes\tprofiles\tstates\tkind\tfacts\tapis"
	expand := func(row []string, visit func(string)) {
		for _, route := range strings.Fields(row[0]) {
			for _, profile := range strings.Split(row[1], ";") {
				for _, state := range strings.Fields(row[2]) {
					for _, fact := range strings.Fields(row[4]) {
						for _, api := range strings.Fields(row[5]) {
							visit(strings.Join([]string{route, profile, state, row[3], fact, api}, "|"))
						}
					}
				}
			}
		}
	}
	gaps := map[string]bool{}
	for _, row := range read("gaps.tsv", gapHeader) {
		expand(row, func(key string) { gaps[key] = true })
	}
	// The newly served REST describes return some additional standard fields.
	// Pin the actual create/update flags as well as the native omissions.
	gapAnswers := map[string]string{}
	for _, row := range read("rest-gap-answers.tsv", gapHeader+"\tglade") {
		expand(row, func(key string) {
			if !gaps[key] || row[6] == "" {
				t.Fatalf("missing gap or answer for %s", key)
			}
			gapAnswers[key] = row[6]
		})
	}
	probe, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	more, err := os.ReadFile(filepath.Join(fixture, "anonymous-more.apex"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	// A field only one side has is a matter of the schema, not of access.
	native := map[string]map[string]bool{}
	profiles := []string{}
	for _, row := range rows {
		if !slices.Contains(profiles, row[0]) {
			profiles = append(profiles, row[0])
		}
		if strings.HasPrefix(row[3], "istest") {
			for _, api := range strings.Fields(row[4]) {
				if native[row[2]+api] == nil {
					native[row[2]+api] = map[string]bool{}
				}
				for _, names := range restrictedUserFacts(t, row[5]).Fields {
					for _, name := range strings.Fields(names) {
						native[row[2]+api][name] = true
					}
				}
			}
		}
	}
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			t.Parallel()
			replayRestrictedUserRoutes(t, profile, rows, gaps, gapAnswers, native, string(probe), string(more), index, SourceMetadata{Project: p})
		})
	}
}

type restrictedUserObservation struct {
	Facts  map[string]string
	Fields map[string]string // flags to space separated field names
}

func restrictedUserFacts(t *testing.T, raw string) restrictedUserObservation {
	t.Helper()
	var held restrictedUserObservation
	if err := json.Unmarshal([]byte(raw), &held); err != nil {
		t.Fatal(err)
	}
	return held
}

func replayRestrictedUserRoutes(t *testing.T, only string, rows [][]string, gaps map[string]bool, gapAnswers map[string]string, native map[string]map[string]bool, source, more string, index typesys.Index, metadata SourceMetadata) {
	const evidence = "internal/apextest/testdata/conformance/restricted_user_routes"
	org := apextest.OrgFromIndex(index)
	// Each request copies and compares the org: leave out what holds no record.
	keep := strings.Fields("Account Contact Case Task PermissionSetAssignment AsyncApexJob RtPlain__c RtSet__c RtMd__mdt RtEv__e RtLog__c " +
		"Opportunity Campaign Lead Product2 Pricebook2 Contract Order Asset Solution Event Document Idea Individual ContentVersion")
	for name, object := range org.Objects {
		if len(object.Records) == 0 && !slices.Contains(keep, name) {
			delete(org.Objects, name)
		}
	}
	handler := NewWithSource(&org, metadata)
	if err := handler.SetProjectIndex(index); err != nil {
		t.Fatal(err)
	}
	modeled := map[string]map[string]bool{}
	id := func(object, field, value string) string {
		t.Helper()
		for key, record := range org.Objects[object].Records {
			if record.Fields[field].String == value && !record.System.IsDeleted {
				return string(key)
			}
		}
		t.Fatalf("no %s with %s %s", object, field, value)
		return ""
	}
	create := func(object string, body map[string]any) string {
		t.Helper()
		data, _ := json.Marshal(body)
		request := httptest.NewRequest(http.MethodPost, "/services/data/v62.0/sobjects/"+object, strings.NewReader(string(data)))
		request.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, request)
		var made struct{ ID string }
		if err := json.Unmarshal(rec.Body.Bytes(), &made); err != nil || made.ID == "" {
			t.Fatalf("create %s: HTTP %d %s", object, rec.Code, rec.Body)
		}
		return made.ID
	}
	assigned := map[string]string{"base": "", "off": "RtOff", "on": "RtOn", "on-activated": "RtOn", "std": "CommerceUser"}
	users := map[string]string{}
	userFor := func(profile, state string) string {
		key := profile + "/" + state
		if users[key] != "" {
			return users[key]
		}
		user := create("User", map[string]any{
			"Username": fmt.Sprintf("rt%d@example.invalid", len(users)), "Alias": "rt", "Email": "rt@example.invalid", "LastName": "Rt",
			"ProfileId": id("Profile", "Name", profile), "TimeZoneSidKey": "America/Los_Angeles", "LocaleSidKey": "en_US",
			"EmailEncodingKey": "UTF-8", "LanguageLocaleKey": "en_US",
		})
		for _, set := range []string{"RtHelp", assigned[state]} {
			if set != "" {
				create("PermissionSetAssignment", map[string]any{"AssigneeId": user, "PermissionSetId": id("PermissionSet", "Name", set)})
			}
		}
		if state == "on-activated" {
			// Salesforce fills UserId from the activated session, which the local
			// server does not hold.
			activation := storage.Record{ID: "0SP000000000001", Object: "SessionPermSetActivation", Fields: map[string]storage.Value{
				"UserId":          storage.IDValue(storage.ID(user)),
				"PermissionSetId": storage.IDValue(storage.ID(id("PermissionSet", "Name", "RtOn"))),
			}}
			state := org.Objects["SessionPermSetActivation"]
			state.Records = map[storage.ID]storage.Record{activation.ID: activation}
			org.Objects["SessionPermSetActivation"] = state
		}
		users[key] = user
		return user
	}
	send := func(method, target, contentType, body, user string) string {
		request := httptest.NewRequest(method, target, strings.NewReader(body))
		request.Header.Set("X-GLADE-User-Id", user)
		if contentType != "" {
			request.Header.Set("Content-Type", contentType)
			request.Header.Set("SOAPAction", `""`)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, request)
		return rec.Body.String()
	}
	get := func(target, user string) (int, string) {
		return 0, send(http.MethodGet, target, "", "", user)
	}
	post := func(target string, ajax bool, user string) string {
		first := send(http.MethodGet, target, "", "", user)
		form := url.Values{
			visualforce.ViewStateFormFieldName():   {extractHTMLInput(first, visualforce.ViewStateFormFieldName())},
			visualforce.ViewStateActionFieldName(): {"{!act}"},
			"__vf_csrf":                            {extractHTMLInput(first, "__vf_csrf")},
		}
		if ajax {
			form.Set("__vf_ajax", "1")
			form.Set("__vf_rerender", "f:o")
		}
		return send(http.MethodPost, target, "application/x-www-form-urlencoded", form.Encode(), user)
	}
	// observeAll asks RtMore, which answers for every object at once. A job
	// writes its answer to a record.
	answers := map[string]map[string]map[string]string{}
	observeAll := func(route, api, user string) map[string]map[string]string {
		t.Helper()
		key := strings.Join([]string{route, api, user}, "|")
		if answers[key] != nil {
			return answers[key]
		}
		version := strings.TrimSuffix(api, ".0")
		target, page, raw := "/services/apexrest/rtm"+version+"/x", "/apex/RtMore"+version, ""
		handler.VisualforceHTMLUserID = storage.ID(user)
		mark := func(text, name string) string {
			_, text, _ = strings.Cut(text, "@@"+name)
			text, _, _ = strings.Cut(text, "@@")
			return text
		}
		tag := "t" + fmt.Sprint(len(answers))
		if plan, ok := strings.CutPrefix(route, "job:"); ok {
			job := send(http.MethodGet, "/services/apexrest/rtf"+version+"/x?plan="+plan+"&tag="+tag, "", "", user)
			if strings.TrimSpace(job) != `"queued"` {
				t.Fatalf("%s: %.300s", key, job)
			}
			route = "job"
		}
		job := ""
		switch route {
		case "apexrest":
			raw = send(http.MethodGet, target, "", "", user)
		case "post", "put", "patch", "delete":
			raw = send(strings.ToUpper(route), target, "application/json", "{}", user)
		case "visualforce":
			raw = mark(send(http.MethodGet, page, "", "", user), "GET")
		case "postback":
			raw = mark(post(page, false, user), "ACT")
		case "ajax":
			var partial struct{ Targets map[string]string }
			body := post(page, true, user)
			if err := json.Unmarshal([]byte(body), &partial); err != nil {
				t.Fatalf("%s: %v: %.300s", key, err, body)
			}
			for _, update := range partial.Targets {
				raw += html.UnescapeString(mark(update, "ACT"))
			}
		case "queueable", "future":
			job = tag
			send(http.MethodGet, target+"?job="+route+"&tag="+tag, "", "", user)
		case "page-future", "page-queueable":
			job = tag + "|" + route
			send(http.MethodGet, page+"?tag="+tag, "", "", user)
		case "postback-future", "postback-queueable":
			job = tag + "|" + route
			post(page+"?tag="+tag, false, user)
		case "queueable-chained":
			job = tag
			send(http.MethodGet, target+"?job=chain&tag="+tag, "", "", user)
		case "job":
			job = tag
		case "batch":
			job = tag + "|finish"
			send(http.MethodGet, target+"?job=batch&tag="+tag, "", "", user)
		default:
			t.Fatalf("unknown route %s", route)
		}
		if job != "" {
			for _, record := range org.Objects["RtLog__c"].Records {
				if record.Fields["Name"].String == job {
					raw = record.Fields["Text__c"].String
				}
			}
		}
		var text string
		if json.Unmarshal([]byte(raw), &text) == nil {
			raw = text
		}
		answer := map[string]map[string]string{}
		if err := json.Unmarshal([]byte(raw), &answer); err != nil {
			t.Fatalf("%s: %v: %.300q", key, err, raw)
		}
		for kind := range answer {
			answer[kind] = restrictedUserFieldFacts(answer[kind])
		}
		answers[key] = answer
		return answer
	}
	// waitingJob schedules a job the local server leaves waiting and names what ran.
	waited := 0
	waitingJob := func(route, api, user string) string {
		t.Helper()
		waited++
		version, tag := strings.TrimSuffix(api, ".0"), fmt.Sprintf("w%d", waited)
		plan, _ := strings.CutPrefix(route, "job:")
		if raw := send(http.MethodGet, "/services/apexrest/rtf"+version+"/x?plan="+plan+"&tag="+tag, "", "", user); strings.TrimSpace(raw) != `"queued"` {
			t.Fatalf("%s %s: %.300s", route, api, raw)
		}
		for _, record := range org.Objects["RtLog__c"].Records {
			if name := record.Fields["Name"].String; name == tag || name == tag+"|"+route {
				return name
			}
		}
		return ""
	}
	exceptionMessage := regexp.MustCompile(`(?s)<exceptionMessage[^>]*>(.*?)</exceptionMessage>`)
	flags := func(values ...bool) string {
		text := ""
		for _, value := range values {
			text += map[bool]string{true: "1", false: "0"}[value]
		}
		return text
	}
	granted := map[string]string{"Account": "Phone", "RtPlain__c": "Note__c"}
	withheld := map[string]string{"Account": "Fax", "RtPlain__c": "Open__c"}
	observe := func(route, api, kind, user string) map[string]string {
		t.Helper()
		if kind == "more" && !strings.HasPrefix(route, "soap") && route != "anonymous" {
			return observeAll(route, api, user)[kind]
		}
		version := strings.TrimSuffix(api, ".0")
		facts := map[string]string{}
		body := strings.ReplaceAll(source, "__KIND__", kind)
		if kind == "more" {
			body = strings.ReplaceAll(more, "__UID__", "'"+user+"'")
		}
		switch route {
		case "soap", "soap-debug":
			envelope := nativeApexSOAPEnvelope("<apex:executeAnonymous><apex:String>" + html.EscapeString(body) + "</apex:String></apex:executeAnonymous>")
			if route == "soap-debug" {
				envelope = strings.Replace(envelope, "<soapenv:Body>", "<soapenv:Header><apex:DebuggingHeader><apex:debugLevel>Debugonly</apex:debugLevel></apex:DebuggingHeader></soapenv:Header><soapenv:Body>", 1)
			}
			raw := send(http.MethodPost, "/services/Soap/s/"+api, "text/xml", envelope, user)
			found := exceptionMessage.FindStringSubmatch(raw)
			if found == nil {
				return map[string]string{"error": raw}
			}
			_, answer, _ := strings.Cut(html.UnescapeString(found[1]), "RT|")
			for _, part := range strings.Split(answer, "~~") {
				if name, value, ok := strings.Cut(part, "="); ok {
					facts[name] = value
				}
			}
		case "rest":
			base := "/services/data/v" + api
			failure := func(raw string) (string, bool) {
				var faults []struct{ ErrorCode, Message string }
				if json.Unmarshal([]byte(raw), &faults) != nil || len(faults) == 0 {
					return "", false
				}
				return faults[0].ErrorCode + "|" + faults[0].Message, true
			}
			_, raw := get(base+"/sobjects/"+kind+"/describe", user)
			if fault, failed := failure(raw); failed {
				facts["describe"] = fault
			} else {
				var described struct {
					Queryable, Createable, Updateable, Deletable bool
					Fields                                       []struct {
						Name                   string
						Createable, Updateable bool
					}
				}
				if err := json.Unmarshal([]byte(raw), &described); err != nil {
					t.Fatal(err)
				}
				facts["d"] = flags(described.Queryable, described.Createable, described.Updateable, described.Deletable)
				for _, field := range described.Fields {
					facts["f."+field.Name] = flags(field.Createable, field.Updateable)
				}
			}
			for name, query := range map[string]string{
				"query-i": "SELECT Id FROM " + kind + " LIMIT 1", "query-um": "SELECT Id FROM " + kind + " WITH USER_MODE LIMIT 1",
				"query-se": "SELECT Id FROM " + kind + " WITH SECURITY_ENFORCED LIMIT 1",
				"query-g":  "SELECT Id," + granted[kind] + " FROM " + kind + " LIMIT 1", "query-x": "SELECT Id," + withheld[kind] + " FROM " + kind + " LIMIT 1",
			} {
				if granted[kind] == "" && (name == "query-g" || name == "query-x") {
					continue
				}
				facts[name] = "ok"
				if _, raw := get(base+"/query?q="+url.QueryEscape(query), user); !strings.Contains(raw, `"totalSize"`) {
					fault, _ := failure(raw)
					facts[name] = fault
				}
			}
			return facts
		case "anonymous":
			_, raw := get("/services/data/v"+api+"/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(body), user)
			var result struct{ ExceptionMessage, CompileProblem string }
			if err := json.Unmarshal([]byte(raw), &result); err != nil {
				t.Fatalf("%s %s: %v: %s", route, api, err, raw)
			}
			_, answer, ok := strings.Cut(result.ExceptionMessage, "RT|")
			if !ok {
				return map[string]string{"error": result.ExceptionMessage + result.CompileProblem}
			}
			for _, part := range strings.Split(answer, "~~") {
				if name, value, ok := strings.Cut(part, "="); ok {
					facts[name] = value
				}
			}
		default:
			if route != "apexrest" && route != "visualforce" {
				return observeAll(route, api, user)[kind]
			}
			target := "/services/apexrest/rt" + version + "/x?kind=" + kind
			if route == "visualforce" {
				handler.VisualforceHTMLUserID = storage.ID(user)
				target = "/apex/RtPage" + version + "?kind=" + kind
			}
			_, raw := get(target, user)
			var text string
			if json.Unmarshal([]byte(raw), &text) == nil {
				raw = text
			}
			if route == "visualforce" {
				// The local server adds its own scripts to the page.
				for from := strings.Index(raw, `{"`); from >= 0; {
					var part map[string]string
					if json.NewDecoder(strings.NewReader(raw[from:])).Decode(&part) == nil && part["perm"] != "" {
						return restrictedUserFieldFacts(part)
					}
					next := strings.Index(raw[from+1:], `{"`)
					if next < 0 {
						break
					}
					from += 1 + next
				}
			}
			if err := json.Unmarshal([]byte(raw), &facts); err != nil {
				return map[string]string{"error": raw}
			}
		}
		return restrictedUserFieldFacts(facts)
	}
	for _, row := range rows {
		profile, state, kind := row[0], row[1], row[2]
		if profile != only {
			continue
		}
		held := restrictedUserFacts(t, row[5])
		want := held.Facts
		for flags, names := range held.Fields {
			for _, name := range strings.Fields(names) {
				want["f."+name] = flags
			}
		}
		user := userFor(profile, state)
		for n, route := range strings.Fields(row[3]) {
			if route == "istest" {
				continue // the access of tests has its own fixtures
			}
			waits := strings.Contains(route, "schedule")
			if waits && kind != "more" {
				continue // one request asks for every object
			}
			for _, api := range strings.Fields(row[4]) {
				// The routes after the first capture answer alike: each state asks
				// a third of them at one API, and GLADE_ROUTES_ALL all at every API.
				if row[7] != "" || strings.HasPrefix(row[6], "more.tsv") && route != "apexrest" {
					at := slices.Index([]string{"50.0", "62.0", "67.0", "68.0"}, api)
					if os.Getenv("GLADE_ROUTES_ALL") == "" && (n+len(state)+len(profile))%12 != at {
						continue
					}
				}
				if waits {
					// The local server does not run a scheduled job at once.
					// When it does, its rows must be replayed.
					if ran := waitingJob(route, api, user); ran != "" {
						t.Errorf("%s %s ran the job %s: replay %s", route, api, ran, row[6])
					}
					continue
				}
				got := observe(route, api, kind, user)
				if kind != "more" && modeled[kind] == nil {
					modeled[kind] = map[string]bool{}
					for name := range observe("apexrest", api, kind, user) {
						modeled[kind][name] = true
					}
				}
				names := map[string]bool{}
				for name := range want {
					names[name] = true
				}
				for name := range got {
					names[name] = true
				}
				// A denied describe can now omit the object flags and fields on
				// both sides. Compare those omissions against the gap list too.
				if route == "rest" {
					names["d"] = true
					names["describe"] = true
					for name := range modeled[kind] {
						if strings.HasPrefix(name, "f.") {
							names[name] = true
						}
					}
				}
				for name := range names {
					if field, ok := strings.CutPrefix(name, "f."); ok && kind != "more" && !(native[kind+api][field] && modeled[kind][name]) {
						continue
					}
					expected, held := want[name]
					actual, present := got[name]
					match := held == present && expected == actual
					key := strings.Join([]string{route, profile, state, kind, name, api}, "|")
					known := key
					if row[7] != "" { // the gaps of the row it answers as
						known = strings.Join([]string{row[7], profile, row[8], kind, name, api}, "|")
					}
					switch {
					case gaps[key] && match:
						t.Errorf("gap closed, remove it: %s", key)
					case gapAnswers[key] != "" && (!present || gapAnswers[key] != actual):
						t.Errorf("REST describe changed for %s: got %q, recorded %q", key, actual, gapAnswers[key])
					case !gaps[known] && !match:
						t.Errorf("NATIVE restricted_user_routes %s/%s %s = %q, want %q", evidence, row[6], key, actual, expected)
					}
				}
			}
		}
	}
}

// restrictedUserFieldFacts replaces the "name:flags" list of a probe by one fact
// for each field.
func restrictedUserFieldFacts(facts map[string]string) map[string]string {
	for _, field := range strings.Split(facts["f"], ",") {
		if name, flags, ok := strings.Cut(field, ":"); ok {
			facts["f."+name] = flags
		}
	}
	delete(facts, "f")
	return facts
}
