package vm

import (
	"reflect"
	"strings"
	"testing"
)

func TestExecXmlStreamReaderNavigatesElementsTextAndAttributes(t *testing.T) {
	program, err := CompileAnonymous(`
XmlStreamReader reader = new XmlStreamReader('<root xmlns:p="urn:p" p:id="7" name="Acme"><child> text </child> </root>');
System.assertEquals(XmlTag.START_DOCUMENT, reader.getEventType());
System.assert(reader.hasNext());

System.assertEquals(1, reader.next());
System.assert(reader.isStartElement());
System.assertEquals(XmlTag.START_ELEMENT, reader.getEventType());
System.assertEquals('root', reader.getLocalName());
System.assertEquals('Line: 1 Column: 44', reader.getLocation());
System.assertEquals(null, reader.getNamespace());
System.assertEquals('', reader.getPrefix());
try {
  reader.getPIData();
  System.assert(false);
} catch (XmlException e) {
  System.assert(e.getMessage().contains('Illegal State'));
}
try {
  reader.getPITarget();
  System.assert(false);
} catch (XmlException e) {
  System.assert(e.getMessage().contains('Illegal State'));
}
System.assertEquals(2, reader.getAttributeCount());
System.assertEquals('id', reader.getAttributeLocalName(0));
System.assertEquals('7', reader.getAttributeValueAt(0));
System.assertEquals('7', reader.getAttributeValue('urn:p', 'id'));
System.assertEquals(1, reader.getNamespaceCount());
System.assertEquals('p', reader.getNamespacePrefix(0));
System.assertEquals('urn:p', reader.getNamespaceURI('p'));

System.assertEquals(1, reader.nextTag());
System.assertEquals('child', reader.getLocalName());
System.assertEquals(4, reader.next());
System.assert(reader.isCharacters());
System.assertEquals(' text ', reader.getText());
System.assertEquals(2, reader.nextTag());
System.assert(reader.isEndElement());
System.assertEquals('child', reader.getLocalName());
System.assertEquals(4, reader.next());
System.assert(reader.isCharacters());
System.assert(reader.isWhitespace());
System.assertEquals(' ', reader.getText());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecXmlStreamReaderReturnsDeclaredVersion(t *testing.T) {
	program, err := CompileAnonymous(`
XmlStreamReader reader = new XmlStreamReader('<?xml version="1.0"?><root/>');
System.assertEquals('1.0', reader.getVersion());
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecXmlStreamReaderSafeDefaultsAndCaseInsensitiveMethods(t *testing.T) {
	program, err := CompileAnonymous(`
XmlStreamReader reader = new XmlStreamReader('<root/>');
reader.SETCOALESCING(true);
reader.setNamespaceAware(false);
System.assertEquals('', reader.getLocation());
System.assertEquals(null, reader.getVersion());
System.assertEquals(1, reader.NeXtTaG());
System.assertEquals(null, reader.getAttributeValue('', 'missing'));
System.assertEquals(null, reader.getAttributeLocalName(99));
System.assertEquals(null, reader.getNamespaceURI('missing'));
System.assertEquals(2, reader.nextTag());
System.assertEquals(8, reader.next());
System.assertEquals(false, reader.hasNext());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestStrictHeapXmlStreamReaderReusesTokenAccounting(t *testing.T) {
	source := "<root>" + strings.Repeat("<leaf>text</leaf>", 64) + "</root>"
	m := New(nil)
	m.SetLimitMode(LimitModeStrict)
	reader, err := newXmlStreamReader(source)
	if err != nil {
		t.Fatal(err)
	}
	m.Globals["reader"] = reader
	m.heapWindow = true
	account, _ := m.accountedHeap()
	if account == nil {
		t.Fatal("could not account for the reader")
	}
	calls := compileHeapSelector(t, `
reader.setCoalescing(true);
reader.setNamespaceAware(false);
reader.nextTag();
reader.getLocalName();
reader.hasNext();
reader.next();
`)
	for _, call := range calls.Instructions {
		if _, err := m.eval(call.Expr, &Result{}); err != nil {
			t.Fatal(err)
		}
		if m.heapAccount != account {
			t.Fatalf("%s discarded unchanged token accounting", call.Expr.Callee)
		}
		if got, want := account.checked, m.currentHeapSizeFullWalk(); got != want {
			t.Fatalf("%s: heap = %d, full walk = %d", call.Expr.Callee, got, want)
		}
	}

	program := compileHeapSelector(t, `
XmlStreamReader reader = new XmlStreamReader(source);
reader.setCoalescing(true);
reader.setNamespaceAware(false);
System.assertEquals(1, reader.nextTag());
Integer elements = 0;
while (reader.hasNext()) {
    if (reader.next() == 1) { elements++; }
}
System.assertEquals(64, elements);
System.debug(Limits.getHeapSize());
`)
	run := func(plansOff bool) strictHeapDiffOutcome {
		m, _ := staticHeapSelector(t, 64, 1)
		m.Globals["source"] = String(source)
		return runHeapSelector(t, m, program, plansOff, 0)
	}
	want := run(true)
	if want.err != "" {
		t.Fatal(want.err)
	}
	if got := run(false); !reflect.DeepEqual(got, want) {
		t.Fatalf("accounted %+v, full walk %+v", got, want)
	}
}
