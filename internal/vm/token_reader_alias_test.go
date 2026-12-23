package vm

import (
	"fmt"
	"testing"
)

// Reading a document into a list must not search the reader's tokens for that
// list on every add. The tokens are parsed text and can hold no Apex value, so
// four times the document may cost about four times the visits.
func TestTokenReaderIsNotSearchedForAliases(t *testing.T) {
	visits := func(nodes int) uint64 {
		t.Helper()
		machine := New(nil)
		recorder := NewPerfRecorder()
		machine.SetPerfRecorder(recorder)
		program, err := CompileAnonymous(fmt.Sprintf(`
String xml = '<root>';
for (Integer i = 0; i < %[1]d; i++) { xml += '<node>text</node>'; }
xml += '</root>';
XmlStreamReader reader = new XmlStreamReader(xml);
Map<String, Object> holder = new Map<String, Object>();
holder.put('items', new List<Object>());
while (reader.hasNext()) {
    if (reader.getEventType() == XmlTag.CHARACTERS) {
        ((List<Object>) holder.get('items')).add(reader.getText());
    }
    reader.next();
}
System.assertEquals(%[1]d, ((List<Object>) holder.get('items')).size());
`, nodes))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
		return recorder.Snapshot().ScopeAlias.RecursiveVisits
	}
	few, many := visits(50), visits(200)
	if many > 6*few {
		t.Errorf("50 nodes visited %d values, 200 nodes %d", few, many)
	}
}
