package apextest

import (
	"strconv"
	"testing"
)

// The separate sweep has no replayable input in this series.
func TestSavedLookupDeferredSweepShapesKeepMergeBase(t *testing.T) {
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			accepted := strconv.FormatBool(api < "67")
			checkLookupBoundary(t, api, plainLookupOrg, "", `
		Account parent = new Account(Name = 'Sweep');
		insert parent;
		FeedItem post = new FeedItem(ParentId = parent.Id, Body = 'Post');
		insert post;
		List<SObject> comments = new List<SObject>();
		for (Integer i = 0; i < 3; i++) {
			SObject row = Schema.getGlobalDescribe().get('FeedComment').newSObject(null, true);
			row.put('FeedItemId', post.Id);
			row.put('CommentBody', 'Comment ' + i);
			comments.add(row);
		}
		// NATIVE null_order_setup/org.tsv L4Fc clone_P, deepList_P istest 50.0-68.0
		for (Database.SaveResult saved : Database.insert(comments, false)) {
			System.assertEquals(`+accepted+`, saved.isSuccess(), String.valueOf(saved.getErrors()));
		}
		List<SObject> events = new List<SObject>();
		for (Integer i = 0; i < 2; i++) {
			SObject row = Schema.getGlobalDescribe().get('Event').newSObject(null, true);
			row.put('ActivityDateTime', System.now());
			row.put('WhatId', parent.Id);
			events.add(row);
		}
		for (Database.SaveResult saved : Database.insert(events, false)) {
			System.debug(LoggingLevel.ERROR, 'EVENT|' + saved.isSuccess() + '|' + (saved.isSuccess() ? '' : String.valueOf(saved.getErrors()[0].getStatusCode())));
			System.assert(saved.isSuccess() || !saved.getErrors()[0].getMessage().contains('inaccessible'), String.valueOf(saved.getErrors()));
		}
	`)
		})
	}
}
