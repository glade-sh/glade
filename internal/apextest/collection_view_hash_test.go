package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Salesforce refuses to assign a Map<Id,Integer> to a Map<Object,Object>
// (collection_id_views/org.tsv); Glade refuses a cast through Object too, and
// the map stays as it was.
func TestRefusedObjectViewOfAnIdMap(t *testing.T) {
	const source = `@IsTest private class IdViews {
    @IsTest static void refused() {
        Id a = Id.valueOf('001000000000001');
        Map<Id,Integer> m = new Map<Id,Integer>{a => 1};
        Object held = m;
        try {
            Map<Object,Object> o = (Map<Object,Object>)held;
            System.assert(false, 'cast');
        } catch (TypeException e) {
        }
        m.put(a, 7);
        System.assertEquals(1, m.size());
        System.assertEquals(7, m.get(a));
    }
}`
	runBothTiers(t, map[string]string{"IdViews": source})
}

// A class of the program named TimeZone prints as any class.
func TestProgramTimeZoneClassText(t *testing.T) {
	runBothTiers(t, map[string]string{
		"TimeZone": "public class TimeZone { public String id = 'x'; }",
		"TimeZoneTextTest": `@IsTest private class TimeZoneTextTest {
    @IsTest static void text() {
        System.assertEquals('TimeZone:[id=x]', String.valueOf(new TimeZone()));
    }
}`,
	})
	runBothTiers(t, map[string]string{"PlatformZoneTest": `@IsTest private class PlatformZoneTest {
    @IsTest static void text() {
        TimeZone zone = TimeZone.getTimeZone('America/Vancouver');
        System.assertEquals('America/Vancouver', String.valueOf(zone));
        System.assertEquals(-25200000, zone.getOffset(Datetime.newInstanceGmt(2026, 12, 15, 12, 0, 0)));
    }
}`})
}

func runBothTiers(t *testing.T, classes map[string]string) {
	t.Helper()
	root := writeApexProject(t, "67.0", classes)
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		said := runProgram(t, root, bound, bound)
		if len(said) == 0 {
			t.Errorf("%s: no test ran", tier)
		}
		for method, got := range said {
			if !slices.Equal(got, []string{"ends pass"}) {
				t.Errorf("%s %s: %q", tier, method, got)
			}
		}
	}
}

// A List<String> cast to List<Id> keeps its text: its contains and indexOf
// compare the text, and a Set reads its members as Ids. The direct view of a
// map in obj* and str* does not compile in Salesforce; Glade still accepts it.
func TestCastIdListNativeRows(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "collection_id_views")
	for _, file := range []string{"org.tsv", "second-org.tsv"} {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		rows := 0
		for line, text := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
			row := strings.Split(text, "\t")
			id, api, outcome := row[0], row[1], row[5]
			if !strings.HasPrefix(id, "cast") {
				continue
			}
			rows++
			t.Run(fmt.Sprintf("%s/%s/%s", file, id, api), func(t *testing.T) {
				want, got := g2p004Payload(outcome), g2p004Payload(g2p004Replay(t, dir, id, api, "anonymous"))
				if want == "" || got != want {
					t.Errorf("NATIVE collection_id_views/%s:%d\n native: %s\n glade:  %s", file, line+2, want, got)
				}
			})
		}
		if rows != 16 {
			t.Errorf("%s: %d cast rows", file, rows)
		}
	}
}
