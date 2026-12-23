package apextest

import (
	"slices"
	"strings"
	"testing"
)

// NATIVE feed-editor internal/apextest/testdata/conformance/historical_lookup_debug/feed-editor/org.tsv:2-17 saved 50.0,66.0
// NATIVE loaded-comment internal/apextest/testdata/conformance/historical_lookup_debug/feed-editor/org.tsv:20-21,24-25 saved 67.0
// NATIVE loaded-comment internal/apextest/testdata/conformance/historical_lookup_debug/feed-editor/org.tsv:28-29,32-33 saved 68.0
// The input column is <parent>-<loaded defaults>-<editor>.
func TestSavedFeedEditor(t *testing.T) {
	rows := tier2NativeRows(t, "testdata/conformance/historical_lookup_debug/feed-editor/org.tsv")
	if len(rows) != 32 {
		t.Fatalf("got %d comment controls", len(rows))
	}
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			const code = `@isTest private class CommentWriter{
    @isTest static void probe() {
     Account a=new Account(Name='Parent');
     insert a;
     FeedItem post=new FeedItem(ParentId=a.Id,Body='New post');
     insert post;
     for(Boolean editor:new List<Boolean>{false,true}){
      SObject row=Schema.getGlobalDescribe().get('FeedComment').newSObject(null,LOADED);
      row.put('FeedItemId',post.Id);
      row.put('CommentBody','Reply');
      if(editor) row.put('LastEditById',UserInfo.getUserId());
      Database.SaveResult sr=Database.insert(row,false);
      System.debug(sr.isSuccess()?'OK':String.valueOf(sr.getErrors()[0].getStatusCode()));
     }
    }
   }`
			for _, parent := range []string{"lastEdit", "caseFeedEdit"} {
				for _, loaded := range []string{"false", "true"} {
					var expected []string
					for _, r := range rows {
						if r[1] == api && strings.HasPrefix(r[3], parent+"-"+loaded+"-") {
							expected = append(expected, r[4])
						}
					}
					source := strings.Replace(code, "LOADED", loaded, 1)
					if parent == "caseFeedEdit" {
						source = source[:strings.Index(source, "Account a=")] + `SObject post=Database.query('SELECT Id FROM CaseFeed ORDER BY Id LIMIT 1')[0];` + source[strings.Index(source, "for(Boolean editor"):]
					}
					got, problem := runTier2SavedProbe(t, api, map[string]string{"CommentWriter": source}, "CommentWriter", "probe")
					if problem != nil || len(expected) != 2 || !slices.Equal(got, expected) {
						t.Errorf("%s loaded=%s got %v, problem %+v, native %v", parent, loaded, got, problem, expected)
					}
				}
			}
		})
	}
}
