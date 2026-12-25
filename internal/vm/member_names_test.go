package vm

import (
	"strings"
	"testing"
)

func memberNameTables() map[string]*memberNames {
	return map[string]*memberNames{
		"List": listMemberNames, "Set": setMemberNames, "Map": mapMemberNames,
		"Integer": integerStdlibNames, "String": stringStdlibNames, "Decimal": decimalStdlibNames,
		"List helper": listStdlibNames, "Set helper": setStdlibNames, "Map helper": mapStdlibNames,
		"enum": enumMemberNames, "platform object": platformObjectMemberNames, "exception": exceptionObjectMemberNames,
		"Limits": limitGetterNames, "JSONGenerator": jsonGeneratorMemberNames, "JSONParser": jsonParserMemberNames,
		"SObject": sObjectMemberNames, "SObject call": sObjectCallShapeNames, "Pattern": patternMemberNames, "Matcher": matcherMemberNames,
		"HttpRequest": httpRequestMemberNames, "HttpResponse": httpResponseMemberNames, "PageReference": pageReferenceMemberNames,
	}
}

// A table gives the answer the search through its list gives, for every
// spelling.
func TestMemberNameTablesAnswerLikeTheSearch(t *testing.T) {
	for table, names := range memberNameTables() {
		for _, name := range names.names {
			for _, spelling := range []string{name, strings.ToLower(name), strings.ToUpper(name), strings.ToUpper(name[:1]) + name[1:], name + "x", name[1:],
				strings.ReplaceAll(name, "k", "\u212a"), strings.ReplaceAll(name, "s", "\u017f"), strings.Repeat(name, 20)} {
				if got, want := names.canonical(spelling), canonicalStdlibMemberName(spelling, names.names...); got != want {
					t.Errorf("%s: %q is %q, the search says %q", table, spelling, got, want)
				}
			}
		}
	}
	for _, spelling := range []string{"", "getDMLStatements", "nothingLikeThis"} {
		if got, want := limitGetterNames.canonical(spelling), canonicalStdlibMemberName(spelling, limitGetterNames.names...); got != want {
			t.Errorf("%q is %q, the search says %q", spelling, got, want)
		}
	}
}

func TestMemberNameTablesDoNotAllocate(t *testing.T) {
	for _, spelling := range []string{"getTemplateId", "gettemplateid", "GETSTACKTRACESTRING", "nothingLikeThis"} {
		if allocs := testing.AllocsPerRun(100, func() { canonicalPlatformObjectMemberName("System.DmlException", spelling) }); allocs != 0 {
			t.Errorf("%q allocates %.0f times", spelling, allocs)
		}
	}
}
