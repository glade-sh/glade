package gladecli

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The describeFull probe stores 2,000 describe results in two maps and reads
// the heap after the first, the 1,000th and the last. The rows do not tell
// what each object costs, so the growth between the readings may differ from
// the native one by 3 percent. Before, each result was charged with its whole
// field table, some 5,400 bytes instead of about 60.
func TestDescribeResultHeapNativeConformance(t *testing.T) {
	const program = `
Map<String, Schema.SObjectType> available = Schema.getGlobalDescribe();
List<String> names = new List<String>(available.keySet());
names.sort();
System.assertEquals(%d, names.size());
Map<String, Schema.DescribeSObjectResult> first = new Map<String, Schema.DescribeSObjectResult>();
Map<String, Schema.DescribeSObjectResult> second = new Map<String, Schema.DescribeSObjectResult>();
List<Integer> samples = new List<Integer>();
for (Integer i = 0; i < 2000; i++) {
    String name = names[Math.mod(i, names.size())];
    String key = i + ':' + name;
    Schema.DescribeSObjectResult description = available.get(name).getDescribe();
    first.put(key, description);
    second.put(key, description);
    if (i == 0 || i == 999 || i == 1999) {
        samples.add(Limits.getHeapSize());
    }
}
List<Integer> captured = new List<Integer>{ %d, %d };
for (Integer i = 0; i < 2; i++) {
    Integer grown = samples[i + 1] - samples[i];
    System.assert(Math.abs(grown - captured[i]) * 100 <= captured[i] * 3, 'part ' + i + ' grew by ' + grown + ' bytes, native ' + captured[i]);
}
System.assert(!first.get('0:' + names[0]).fields.getMap().isEmpty());`
	reading := regexp.MustCompile(`(objects|mapHeap)@\d+=(\d+)`)
	cells := 0
	for _, row := range readSemaNativeTSV(t, "../apextest/testdata/conformance/heap_check_timing", "org.tsv")[1:] {
		api, route := row[1], row[2]
		// Left out: the scratch org of the API 67.0 anonymous row lists 109 more
		// objects than the captured global inventory.
		if row[0] != "describeFull" || route == "anonymous" && api == "67.0" {
			continue
		}
		var values []int
		for _, match := range reading.FindAllStringSubmatch(row[len(row)-1], -1) {
			value, err := strconv.Atoi(match[2])
			if err != nil {
				t.Fatal(err)
			}
			values = append(values, value)
		}
		if len(values) != 4 {
			t.Fatalf("%s %s: %d readings in %q", api, route, len(values), row[len(row)-1])
		}
		name := api + "/" + route
		if cells++; cells > 5 {
			break // API 50.0 was captured twice with equal readings.
		}
		t.Run(name, func(t *testing.T) {
			body := fmt.Sprintf(program, values[0], values[2]-values[1], values[3]-values[2])
			saved := "@IsTest private class Probe62 { @IsTest static void runProbe() {" + strings.TrimSpace(body) + "} }"
			runPlainDescribeSources(t, api, route, `{"edition":"Developer","features":[],"settings":{}}`, body, saved)
		})
	}
	if cells < 5 {
		t.Fatalf("%d cells, want 50.0 and 62.0 on both routes, 67.0 in a saved test", cells)
	}
}
