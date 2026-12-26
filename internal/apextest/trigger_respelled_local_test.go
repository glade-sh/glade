package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A local of a block, a loop or a catch clause hides a variable of the trigger
// that differs in upper and lower case only, however the trigger writes the
// name, from its declaration on. The methods of the trigger keep the variable. The trigger runs many
// times, as the answer depended on the order of a Go map.
//
// NATIVE internal/apextest/testdata/conformance/release_review_rows/org.tsv RvwE1, RvwE2 istest 50.0, 62.0, 67.0, 68.0
func TestLocalInAnotherCaseHidesTheTriggerVariable(t *testing.T) {
	const trigger = `trigger Respell on Account (before insert) {
	String token = 'outer';
	String read() { return Token; }
	void write(String value) { TOKEN = value; }
	String said = '';
	if (true) {
		String Token = 'inner';
		said += token + ' ' + TOKEN + ' ' + Token + ' ' + read();
		write('changed');
		token = 'local';
		said += ', ' + Token + ' ' + read();
	}
	said += ', ' + token + ' ' + read();
	for (String TOKEN : new List<String>{ 'one', 'two' }) { said += ', ' + token + ' ' + read(); }
	for (String ToKen = 'l'; token.length() < 3; ToKen += 'l') { said += ', ' + TOKEN + ' ' + read(); }
	try { throw new IllegalArgumentException('thrown'); } catch (Exception TOKEN) { said += ', ' + token.getMessage() + ' ' + read(); }
	if (true) {
		token = 'before';
		said += ', ' + TOKEN + ' ' + read();
		String Token = token + ' declared';
		said += ', ' + token + ' ' + read();
	}
	Trigger.new[0].Description = said + ', ' + TOKEN;
}`
	root := writeApexProject(t, "67.0", map[string]string{"RespellTest": `@IsTest private class RespellTest {
	@IsTest static void run() {
		for (Integer i = 0; i < 10; i++) {
			Account a = new Account(Name = 'a' + i);
			insert a;
			System.debug([SELECT Description FROM Account WHERE Id = :a.Id].Description);
		}
	}
}`})
	path := filepath.Join(root, "force-app/main/default/triggers/Respell.trigger")
	writeFile(t, path, trigger)
	writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexTrigger>`)
	want := append(slices.Repeat([]string{strings.Join([]string{
		"inner inner inner outer", "local changed", "changed changed", "one changed", "two changed",
		"l changed", "ll changed", "thrown changed", "before before", "before declared before", "before",
	}, ", ")}, 10), "ends pass")
	if got := runProgram(t, root, false, false)["RespellTest.run"]; !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
