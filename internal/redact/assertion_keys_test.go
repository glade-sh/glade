package redact

import "testing"

func TestAssertionKeys(t *testing.T) {
	r := Redactor{exact: []string{"first-fixture", "second-fixture"}}
	message := `[check] Expected: { "first-\u0066ixture" : 1.00, "second-fixture": [{"prefix-first-fixture":null}] }, Actual: {"[REDACTED]":1,"[REDACTED]#1":2,"second-fixture":3,"first-fixture":"first-fixture"}`
	want := `[check] Expected: { "[REDACTED]#2" : 1.00, "[REDACTED]#3": [{"prefix-[REDACTED]":null}] }, Actual: {"[REDACTED]":1,"[REDACTED]#1":2,"[REDACTED]#3":3,"[REDACTED]#2":"first-fixture"}`
	if got := r.AssertionKeys(message); got != want {
		t.Errorf("masked assertion = %q, want %q", got, want)
	}
}

func TestAssertionKeysKeepOtherText(t *testing.T) {
	r := Redactor{exact: []string{"first-fixture"}}
	for _, message := range []string{
		`"first-fixture": prose, followed by an incomplete object {"first-fixture":`,
		`[check] {"password=example":1, "password=another":2, "note":"{\"first-fixture\":0}", "sessionId":null}`,
	} {
		if got := r.AssertionKeys(message); got != message {
			t.Errorf("assertion changed to %q, want %q", got, message)
		}
	}
}
