package sema

import (
	"slices"
	"testing"
)

func TestManagedReferenceNamesType(t *testing.T) {
	for source, want := range map[string]bool{
		"nslib.Foo x;":                                  true,
		"nslib.Foo.Bar x;":                              true,
		"nslib.Foo[] x;":                                true,
		"new nslib.Foo()":                               true,
		"x instanceof nslib.Foo":                        true,
		"nslib.Foo.class":                               true,
		"class A extends nslib.Foo {":                   true,
		"class A implements B, nslib.Foo {":             true,
		"class A implements Iterable<B>, nslib.Foo {":   true,
		"List<nslib.Foo> x;":                            true,
		"Map<Id, List<nslib.Foo>> x;":                   true,
		"Map<List<Id>, nslib.Foo> x;":                   true,
		"Database.Batchable<nslib.Foo>":                 true,
		"catch (nslib.Foo e)":                           true,
		"when nslib.Foo f {":                            true,
		"o = (nslib.Foo) x;":                            true,
		"return (nslib.Foo) (x);":                       true,
		"nslib.get('a')":                                false,
		"nslib.size;":                                   false,
		"nslib.items[0]":                                false,
		"nslib.item instanceof Foo":                     false,
		"if (nslib.ready) run();":                       false,
		"while (nslib.ready) run();":                    false,
		"x = (nslib.size) + 1;":                         false,
		"x = (nslib.item) instanceof Foo;":              false,
		"run(nslib.size);":                              false,
		"run(a, nslib.size, b);":                        false,
		"run(a < nslib.size, b);":                       false,
		"run(a < b, nslib.size > c);":                   false,
		"[SELECT Id FROM A WHERE B = :nslib.b LIMIT 1]": false,
		"upsert nslib.rows Key__c;":                     false,
		"merge nslib.first second;":                     false,
		"switch on nslib.mode {":                        false,
	} {
		refs := managedPackageReferences(maskSavedSource(source), "nslib")
		if len(refs) != 1 {
			t.Errorf("%s: references %+v", source, refs)
		} else if got := managedReferenceNamesType(maskSavedSource(source), refs[0].start, refs[0].end); got != want {
			t.Errorf("%s: names a type = %t", source, got)
		}
	}
}

func TestManagedPackageReferencesOfASource(t *testing.T) {
	for source, want := range map[string][]string{
		"nslib.Foo.bar()":                     {"Foo bar"},
		"nslib.Foo/* nslib.Gone */ x;":        {"Foo "},
		"// nslib.Gone\r\nnslib.Foo x;":       {"Foo "},
		"s = 'it\\'s nslib.Gone' + nslib.Foo": {"Foo "},
		"this.nslib.get()":                    nil,
		"Flow.Interview.nslib.Name":           nil,
		"Label.nslib.Lb":                      {"label Lb "},
		"System . Label.nslib.Lb.length()":    {"label Lb length"},
		"my.Label.nslib.Lb":                   nil,
		"my.System.Label.nslib.Lb":            nil,
		"nslib.Label.nslib":                   {"Label nslib"},
	} {
		var got []string
		for _, ref := range managedPackageReferences(maskSavedSource(source), "nslib") {
			text := ref.TypeName + " " + ref.MemberName
			if ref.Label {
				text = "label " + text
			}
			got = append(got, text)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", source, got, want)
		}
	}
}
