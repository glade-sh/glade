package apextest

import "testing"

func TestStringFormatQuoteVersionNativeConformance(t *testing.T) {
	replaySavedValueProbes(t, "api50_51_gates", map[string]savedValueProbe{
		"fmt_quotes": {class: "FmtQuotes", source: `@IsTest
private class FmtQuotes {
    @IsTest
    static void probe() {
        String lone = String.format('it\'s {0}', new List<Object>{'X'});
        String quoted = String.format('a \'{0}\' tail', new List<Object>{'Y'});
        String ctl = String.format('plain {0}', new List<Object>{'Z'});
        System.assert(false, 'FMT_OBS|lone=[' + lone + ']|quoted=[' + quoted + ']|ctl=[' + ctl + ']');
    }
}
`},
	}, len(conformanceAPIs50Through68()))
}
