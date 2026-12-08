package apextest

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestSavedFeedParentQueriesNative(t *testing.T) {
	rows, err := readTSV("testdata/conformance/feed_parent_targets/query-controls.tsv")
	if err != nil {
		t.Fatal(err)
	}
	countRows, err := readTSV("testdata/conformance/feed_parent_targets/count-controls.tsv")
	if err != nil {
		t.Fatal(err)
	}
	const probe = `@IsTest private class ParentQueries {
		static void observe(String obj, Integer variant) {
			if (!Schema.getGlobalDescribe().containsKey(obj)) {
				System.debug('OBJECT|' + JSON.serialize('absent'));
				return;
			}
			Schema.DescribeSObjectResult d = Schema.getGlobalDescribe().get(obj).getDescribe();
			System.debug('ACCESS|' + JSON.serialize(new List<Boolean>{d.isAccessible(), d.isCreateable(),
				d.isUpdateable(), d.isDeletable(), d.isQueryable(), d.isSearchable()}));
			List<String> tails = new List<String>{'', ' LIMIT 1', ' ORDER BY Id LIMIT 1',
				' ORDER BY Id LIMIT 2', ' WHERE Id = null LIMIT 1', ' WHERE CreatedDate = TODAY LIMIT 1'};
			try {
				if (variant == null) {
					System.debug('COUNT|' + Database.countQuery('SELECT COUNT() FROM ' + obj));
					return;
				}
				List<SObject> records = Database.query('SELECT Id FROM ' + obj + tails[variant]);
				System.debug('VISIBLE|' + records.size());
			} catch (Exception e) {
				System.debug('QUERY|' + JSON.serialize(new List<String>{e.getTypeName(), e.getMessage()}));
			}
		}
		@IsTest static void queries() { %s }
	}`
	allRows := append(rows[1:], countRows[1:]...)
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			var calls strings.Builder
			var want []string
			var queries, counts int
			for _, row := range allRows {
				if row[0] != api {
					continue
				}
				var messages []string
				if err := json.Unmarshal([]byte(row[3]), &messages); err != nil || row[2] != "Pass" || len(messages) == 0 {
					t.Fatalf("invalid native query result for %s", row[1])
				}
				if obj, ok := strings.CutPrefix(row[1], "FeedAccess.count"); ok {
					fmt.Fprintf(&calls, "observe('%s', null);\n", obj)
					counts++
				} else {
					method := strings.TrimPrefix(row[1], "FeedAccess.query")
					idx := strings.LastIndexByte(method, '_')
					fmt.Fprintf(&calls, "observe('%s', %s);\n", method[:idx], method[idx+1:])
					queries++
				}
				want = append(want, messages...)
			}
			if queries != 14 || counts != 4 {
				t.Fatalf("got %d query and %d count controls, want 14 and 4", queries, counts)
			}
			src := fmt.Sprintf(probe, calls.String())
			got, problem := runTier2SavedProbe(t, api, map[string]string{"ParentQueries": src}, "ParentQueries", "queries")
			if problem != nil || !slices.Equal(got, want) {
				t.Fatalf("query results: %v\ngot %q\nwant %q", problem, got, want)
			}
		})
	}
}
