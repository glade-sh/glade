package schema

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"
)

func TestCase323XMLRepairBytes(t *testing.T) {
	old := func(data []byte) []byte {
		s := string(data)
		var out strings.Builder
		for {
			idx := strings.Index(s, "&")
			if idx == -1 {
				out.WriteString(s)
				break
			}
			out.WriteString(s[:idx])
			s = s[idx+1:]
			if validEntityRE.MatchString(s) {
				out.WriteString("&")
			} else {
				out.WriteString("&amp;")
			}
		}
		return []byte(out.String())
	}
	for _, in := range []string{"", "<x/>", "<x>é</x>", "<x>&</x>", "&amp; &lt; &#12; &#xAB;", "&bad; && #x", "\xff"} {
		if got, want := escapeBareAmpersands([]byte(in)), old([]byte(in)); !bytes.Equal(got, want) {
			t.Fatalf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestRepairedMetadataKeepsOriginalFieldPosition(t *testing.T) {
	// Cover an expansion before the field's line, another on its line, and
	// an already-escaped entity, which leaves parser offsets unchanged.
	body := []byte("<CustomObject><!-- A & B -->\n<label>X &amp; Y & Z</label><fields><fullName>Sample__c</fullName></fields></CustomObject>")
	escaped, expansions := escapeMetadataXML(body)
	var raw customObjectXML
	if err := xml.Unmarshal(escaped, &raw); err != nil {
		t.Fatal(err)
	}
	pos := expansions.sourcePosition(raw.Fields[0].start)
	at := bytes.Index(body, []byte("<fullName>"))
	if pos.Offset != at || pos.Line != 2 || pos.Column != at-bytes.IndexByte(body, '\n') {
		t.Fatalf("actual field position %+v differs from original source offset %d", pos, at)
	}
}
