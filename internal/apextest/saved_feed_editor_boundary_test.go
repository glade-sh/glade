package apextest

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The captured rows select the stock CaseFeed post with a default dynamic
// select before any comment exists. These shapes have no native row and keep
// the merge-base outcome.

func checkSavedCommentBoundary(t *testing.T, api, body string, want ...string) {
	t.Helper()
	source := "@isTest private class CommentBoundary {\n@isTest static void probe() {\n" + body + "\n}\n}"
	got, problem := runTier2SavedProbe(t, api, map[string]string{"CommentBoundary": source}, "CommentBoundary", "probe")
	if problem != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, problem %+v, want %v", got, problem, want)
	}
}

const savedCommentOutcome = `
Database.SaveResult result = Database.insert(reply, false);
System.debug(result.isSuccess() ? 'OK' : String.valueOf(result.getErrors()[0].getStatusCode()));
`

// The stock Case feed holds four posts of the running user at every version.
//
// NATIVE feed internal/apextest/testdata/conformance/historical_lookup_debug/stock-all-apis/org.tsv:5 istest 50.0-68.0
func TestSavedCaseFeedStockPostsMatchNative(t *testing.T) {
	const fixture = "testdata/conformance/historical_lookup_debug/stock-all-apis/"
	captured, err := os.ReadFile(fixture + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	var row []string
	for _, line := range strings.Split(string(captured), "\n") {
		if fields := strings.Split(line, "\t"); len(fields) == 3 && fields[1] == "feed" {
			row = fields
		}
	}
	if row == nil || len(strings.Fields(row[0])) != 19 {
		t.Fatalf("native feed row = %q", row)
	}
	want := strings.ReplaceAll(row[2], `\n`, "\n")
	source := readSavedApexFixture(t, fixture+"L2Sq.cls")
	for _, api := range strings.Fields(row[0]) {
		t.Run(api, func(t *testing.T) {
			_, problem := runTier2SavedProbe(t, api, map[string]string{"L2Sq": source}, "L2Sq", "feed")
			if problem == nil || !strings.HasSuffix(problem.Message, want) {
				t.Errorf("got %+v, want %q", problem, want)
			}
		})
	}
}

// A select after a reply does not report stock counters for the post.
func TestSavedCaseFeedSelectAfterReplyKeepsMergeBase(t *testing.T) {
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			checkSavedCommentBoundary(t, api, `
List<SObject> posts = Database.query('SELECT Id FROM CaseFeed ORDER BY Id LIMIT 1');
Id observed = posts[0].Id;
SObject reply = Schema.getGlobalDescribe().get('FeedComment').newSObject(null, false);
reply.put('FeedItemId', observed);
reply.put('CommentBody', 'Text');`+savedCommentOutcome+`
System.debug(Database.query('SELECT CommentCount FROM CaseFeed WHERE Id = :observed').size());`, "OK", "0")
		})
	}
}

const savedStockPostSelect = `
Id stock = Database.query('SELECT Id FROM CaseFeed ORDER BY Id LIMIT 1')[0].Id;
`

// The captured select projects only Id. A select of another stock column
// has no native row for its value or row order and keeps the empty feed.
func TestSavedCaseFeedColumnSelectKeepsMergeBase(t *testing.T) {
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			checkSavedCommentBoundary(t, api, `
System.debug(Database.query('SELECT Type FROM CaseFeed ORDER BY Id LIMIT 1').size());
System.debug(Database.query('SELECT Id, Type FROM CaseFeed ORDER BY Id LIMIT 1').size());`, "0", "0")
		})
	}
}

// Delete of the selected stock post takes the ordinary delete path for an
// identity storage does not hold, as on the merge base.
func TestSavedStockPostDeleteKeepsMergeBase(t *testing.T) {
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			checkSavedCommentBoundary(t, api, savedStockPostSelect+`
Database.DeleteResult result = Database.delete(stock, false);
System.debug(result.isSuccess() ? 'OK' : String.valueOf(result.getErrors()[0].getStatusCode()));`, "ENTITY_IS_DELETED")
		})
	}
}
