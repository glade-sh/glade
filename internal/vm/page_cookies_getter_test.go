package vm

import (
	"slices"
	"testing"
)

// The map that getCookies gave is the page's own: it shows cookies that are set
// later, and the page shows what is removed from it.
//
// NATIVE internal/apextest/testdata/conformance/platform_collection_getters/org.tsv PlfCookiesT.run istest 50.0, 62.0, 67.0, 68.0
func TestCookiesTakenBeforeASetStayThePagesOwn(t *testing.T) {
	program, err := CompileAnonymous(`
PageReference page = new PageReference('/apex/none');
page.setCookies(new List<Cookie>{ new Cookie('a', '1', null, -1, false) });
Map<String, Cookie> taken = page.getCookies();
page.setCookies(new List<Cookie>{ new Cookie('b', '2', null, -1, false) });
System.debug('taken ' + taken.size() + ' ' + String.join(new List<String>(taken.keySet()), ','));
taken.remove('a');
System.debug('page ' + page.getCookies().size() + ' ' + page.getCookies().containsKey('a'));
taken.clear();
System.debug('cleared ' + page.getCookies().size());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"taken 2 a,b", "page 1 false", "cleared 0"} {
		if !slices.Contains(result.Debug, want) {
			t.Errorf("got %q, want %q", result.Debug, want)
		}
	}
	if kept := machine.Globals["page"].Fields["responseCookies"]; len(kept.Coll.GetMap()) != 0 {
		t.Errorf("the response still sends %d cookies", len(kept.Coll.GetMap()))
	}
}
