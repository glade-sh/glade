package apextest

import (
	"slices"
	"testing"
)

func TestInstanceFieldBeforePlatformClass(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"Formatter": `public class Formatter {
	public String serialize(String s) { return 'json'; }
	public Integer abs(Integer i) { return i; }
	public String urlEncode(String s, String charset) { return 'encoded'; }
	public String forName(String s) { return 'type'; }
}`,
		"Caller": `public class Caller {
	Formatter JSON = new Formatter();
	Formatter Math = new Formatter();
	Formatter EncodingUtil = new Formatter();
	Formatter Type = new Formatter();
	public void show() {
		System.debug(json.serialize('s'));
		System.debug(Math.abs(-2));
		System.debug(EncodingUtil.urlEncode('a', 'UTF-8'));
		System.debug(Type.forName('Account'));
		System.debug(System.Math.abs(-2));
	}
}`,
		"CallerTest": `@IsTest private class CallerTest {
	@IsTest static void calls() { new Caller().show(); }
}`,
	})
	want := []string{"json", "-2", "encoded", "type", "2"}
	for tier, got := range map[string][]string{"interpreted": interpreted["calls"], "bound": bound["calls"]} {
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", tier, got, want)
		}
	}
}
