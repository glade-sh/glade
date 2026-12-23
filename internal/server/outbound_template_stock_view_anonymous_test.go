package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Execute Anonymous reads the stock template view from API 63.0. At 62.0 the
// view is not a supported object. Database.countQuery without an
// AccessLevel argument throws ExternalObjectException, as in a SeeAllData
// test. AccessLevel.USER_MODE and WITH USER_MODE throw the same.
// AccessLevel.SYSTEM_MODE (at every version, before the object is looked up)
// and WITH SYSTEM_MODE throw SecurityException. WHERE
// Id with bound values applies and LIMIT does not cut. A stock Id names the
// view, and so does any Id with the view's key prefix. A WITH SYSTEM_MODE
// read, API 62.0 and relays have no anonymous row and keep merge-base
// behavior.
//
// NATIVE anonymous system mode internal/apextest/testdata/conformance/anonymous_system_mode/org.tsv:72 anonymous 50.0,58.0,66.0,67.0,68.0
// NATIVE stock template anonymous internal/apextest/testdata/conformance/outbound_template_stock_view/org.tsv:27 anonymous 62.0
// NATIVE stock template anonymous internal/apextest/testdata/conformance/outbound_template_stock_view/org.tsv:28 anonymous 63.0
// NATIVE stock template anonymous internal/apextest/testdata/conformance/outbound_template_stock_view/org.tsv:29 anonymous 68.0
// NATIVE stock template anonymous where count internal/apextest/testdata/conformance/outbound_template_stock_view_plain/org.tsv:6 anonymous 63.0
// NATIVE stock template anonymous where count internal/apextest/testdata/conformance/outbound_template_stock_view_plain/org.tsv:7 anonymous 68.0
// NATIVE stock template anonymous id shape count access internal/apextest/testdata/conformance/outbound_template_stock_view_plain/org.tsv:8 anonymous 63.0
// NATIVE stock template anonymous id shape count access internal/apextest/testdata/conformance/outbound_template_stock_view_plain/org.tsv:9 anonymous 68.0
// NATIVE stock template anonymous id prefix count access mode internal/apextest/testdata/conformance/outbound_template_stock_view_range/org.tsv:2 anonymous 63.0
// NATIVE stock template anonymous id prefix count access mode internal/apextest/testdata/conformance/outbound_template_stock_view_range/org.tsv:3 anonymous 64.0
// NATIVE stock template anonymous id prefix count access mode internal/apextest/testdata/conformance/outbound_template_stock_view_range/org.tsv:4 anonymous 65.0
// NATIVE stock template anonymous id prefix count access mode internal/apextest/testdata/conformance/outbound_template_stock_view_range/org.tsv:5 anonymous 66.0
// NATIVE stock template anonymous id prefix count access mode internal/apextest/testdata/conformance/outbound_template_stock_view_range/org.tsv:6 anonymous 67.0
// NATIVE stock template anonymous id prefix count access mode internal/apextest/testdata/conformance/outbound_template_stock_view_range/org.tsv:7 anonymous 68.0
func TestOutboundTemplateStockViewAnonymous(t *testing.T) {
	handler := anonymousObservationServer(t, "../apextest/testdata/conformance", "")
	t.Cleanup(func() { handler.Close() })
	const read = "String out; try { out = 'rows:' + Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1').size(); } catch (Exception e) { out = e.getTypeName(); } System.assert(false, 'AXIS|' + out);"
	const count = "String out; try { out = 'count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView'); } catch (Exception e) { out = e.getTypeName(); } System.assert(false, 'AXIS|' + out);"
	const prefix = "System.AssertException: Assertion Failed: AXIS|"
	const plainDir = "../apextest/testdata/conformance/outbound_template_stock_view_plain"
	const rangeDir = "../apextest/testdata/conformance/outbound_template_stock_view_range"
	// probe turns a captured anonymous probe's OBS line into an assertion.
	probe := func(dir, file, debug, value string) string {
		source := readServerTestText(t, filepath.Join(dir, file))
		if !strings.Contains(source, debug) {
			t.Fatalf("%s lacks %q", file, debug)
		}
		return strings.Replace(source, debug, "System.assert(false, 'AXIS|' + "+value+");", 1)
	}
	wide := probe(plainDir, "OtvWideAnonymousProbe.apex", "System.debug('OBS ' + out + '|' + cnt);", "out + '|' + cnt")
	idCount := probe(plainDir, "OtvAnonIdCountProbe.apex", "System.debug('OBS ' + idShape + ';' + c1 + ',' + c2 + ',' + c3);", "idShape + ';' + c1 + ',' + c2 + ',' + c3")
	ranged := probe(rangeDir, "OtvRangeAnonProbe.apex", "System.debug('OBS ' + idShape + ';' + lit + ';' + String.join(c, ','));", "idShape + ';' + lit + ';' + String.join(c, ',')")
	native := make(map[string]string)
	for _, dir := range []string{plainDir, rangeDir} {
		for _, line := range strings.Split(readServerTestText(t, filepath.Join(dir, "org.tsv")), "\n") {
			fields := strings.Split(line, "\t")
			if len(fields) > 5 && fields[2] == "anonymous" {
				native[fields[0]+"/"+fields[1]] = strings.ReplaceAll(strings.TrimPrefix(fields[5], "OBS "), "&#124;", "|")
			}
		}
	}
	if len(native) != 10 {
		t.Fatalf("native anonymous rows: %v", native)
	}
	countWith := func(call string) string {
		return "String out; try { out = 'count:' + " + call + "; } catch (Exception e) { out = e.getTypeName(); } System.assert(false, 'AXIS|' + out);"
	}
	const userModeArg = "Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView', AccessLevel.USER_MODE)"
	const withUserMode = "Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WITH USER_MODE')"
	const withSystemMode = "Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WITH SYSTEM_MODE')"
	literal := "String out; try { out = String.valueOf(Id.valueOf('1z9000000000001').getSObjectType()); } catch (Exception e) { out = e.getTypeName(); } System.assert(false, 'AXIS|' + out);"
	cases := []struct{ name, api, body, want string }{
		{"read-62", "62.0", read, "System.QueryException"},
		{"read-63", "63.0", read, "rows:15"},
		{"read-68", "68.0", read, "rows:15"},
		{"count-63", "63.0", count, "System.ExternalObjectException"},
		{"count-68", "68.0", count, "System.ExternalObjectException"},
		{"count-62", "62.0", count, "System.QueryException"},
		{"wide-63", "63.0", wide, native["OtvWideAnonymousProbe/63.0"]},
		{"wide-68", "68.0", wide, native["OtvWideAnonymousProbe/68.0"]},
		{"id-count-63", "63.0", idCount, native["OtvAnonIdCountProbe/63.0"]},
		{"id-count-68", "68.0", idCount, native["OtvAnonIdCountProbe/68.0"]},
		{"count-system-mode-62", "62.0", countWith("Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView', AccessLevel.SYSTEM_MODE)"), "System.SecurityException"},
		// The range rows split the probe's access modes into single cells.
		{"count-user-mode-63", "63.0", countWith(userModeArg), "System.ExternalObjectException"},
		{"count-user-mode-68", "68.0", countWith(userModeArg), "System.ExternalObjectException"},
		{"count-with-user-mode-63", "63.0", countWith(withUserMode), "System.ExternalObjectException"},
		{"count-with-user-mode-68", "68.0", countWith(withUserMode), "System.ExternalObjectException"},
		{"count-with-system-mode-63", "63.0", countWith(withSystemMode), "System.SecurityException"},
		{"count-with-system-mode-68", "68.0", countWith(withSystemMode), "System.SecurityException"},
		{"literal-prefix-63", "63.0", literal, "OutboundEngagementTmplView"},
		{"literal-prefix-68", "68.0", literal, "OutboundEngagementTmplView"},
		// No native row: merge-base behavior.
		{"count-user-mode-62", "62.0", countWith(userModeArg), "System.QueryException"},
		{"count-with-user-mode-62", "62.0", countWith(withUserMode), "System.QueryException"},
		{"count-with-system-mode-62", "62.0", countWith(withSystemMode), "System.QueryException"},
		{"read-with-system-mode-68", "68.0", "String out; try { out = 'rows:' + Database.query('SELECT Id FROM OutboundEngagementTmplView WITH SYSTEM_MODE LIMIT 1').size(); } catch (Exception e) { out = e.getTypeName(); } System.assert(false, 'AXIS|' + out);", "System.QueryException"},
		{"count-user-mode-where-68", "68.0", countWith("Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WHERE Id != null', AccessLevel.USER_MODE)"), "System.QueryException"},
		{"count-with-user-mode-limit-68", "68.0", countWith("Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WITH USER_MODE LIMIT 1')"), "System.QueryException"},
		{"count-with-system-mode-where-68", "68.0", countWith("Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WHERE Id != null WITH SYSTEM_MODE')"), "System.QueryException"},
		{"count-arg-and-clause-68", "68.0", countWith("Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WITH SYSTEM_MODE', AccessLevel.SYSTEM_MODE)"), "System.SecurityException"},
		{"literal-prefix-62", "62.0", literal, "System.SObjectException"},
		{"literal-other-prefix-68", "68.0", strings.Replace(literal, "1z9000000000001", "1z8000000000001", 1), "System.SObjectException"},
	}
	for _, api := range []string{"63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		cases = append(cases, struct{ name, api, body, want string }{"range-" + api, api, ranged, native["OtvRangeAnonProbe/"+api]})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stage, value := executeAnonymousObservation(t, handler, "anonymous", tc.api, tc.body)
			if stage != "exception" || value != prefix+tc.want {
				t.Fatalf("response = %s %q, want exception %q", stage, value, prefix+tc.want)
			}
		})
	}
}

func readServerTestText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
