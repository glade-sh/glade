package apexast

import (
	"strings"
	"testing"
)

// A class declared inside an inner type with both "with sharing" and
// "without sharing" gets no parse error: Salesforce reports only the nesting
// error there (depth 2) or nothing (depth 3), and sema reports that.
// NATIVE depth-two-sharing-pair-single-error
// internal/apextest/testdata/conformance/inner_type_nesting_modifiers/org.tsv:5-10.
// Every other shape keeps its merge-base parse error.
func TestSharingPairParseErrorByNestingDepth(t *testing.T) {
	const pair = "withSharing classes cannot be withoutSharing"
	cases := []struct {
		name, source, want string
	}{
		{"depth0-pair", "public with sharing without sharing class A {}\n", pair},
		{"depth1-pair", "public class A { public with sharing without sharing class B {} }\n", pair},
		{"depth1-pair-sibling-of-mid", "public class A { public class Mid {} with sharing without sharing class B {} }\n", pair},
		{"depth2-inherited-with", "public class A { public class Mid { inherited sharing with sharing class B {} } }\n", "inheritedSharing classes cannot be withSharing"},
		{"depth2-class-first", "public class A { public class Mid { class B with sharing {} } }\n", "Unexpected token 'class'."},
		{"depth2-pair", "public class A { public class Mid { public with sharing without sharing class B {} } }\n", ""},
		{"depth3-pair", "public class A { public class Mid { class Deeper { with sharing without sharing class B {} } } }\n", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			file := ParseSource("A.cls", tc.source)
			var sharing []string
			for _, d := range file.Diagnostics {
				if strings.Contains(d.Message, "Sharing") || strings.Contains(d.Message, "Unexpected token 'class'") {
					sharing = append(sharing, d.Message)
				}
			}
			if tc.want == "" {
				if len(sharing) != 0 || len(file.Diagnostics) != 0 {
					t.Fatalf("want no parse error; got %v", file.Diagnostics)
				}
				return
			}
			if len(sharing) != 1 || sharing[0] != tc.want {
				t.Fatalf("want %q; got %v", tc.want, file.Diagnostics)
			}
		})
	}
}
