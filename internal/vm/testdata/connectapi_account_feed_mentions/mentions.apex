// Run in a Chatter-enabled scratch org. This file owns all records it writes.
Savepoint start = Database.setSavepoint();
try {
    Account account = new Account(Name='Local record feed mention capture');
    insert account;
    String actorId = UserInfo.getUserId();
    String actorName = UserInfo.getName();
    String accountId = String.valueOf(account.Id);

    for (String scenario : new List<String>{'helper-default', 'explicit-kind', 'mention-only',
            'literal-at', 'wrong-target-type', 'missing-target'}) {
        try {
            ConnectApi.TextSegmentInput before = new ConnectApi.TextSegmentInput();
            before.text = 'Review with ';
            ConnectApi.TextSegmentInput after = new ConnectApi.TextSegmentInput();
            after.text = ' today.';
            ConnectApi.MentionSegmentInput mention = new ConnectApi.MentionSegmentInput();
            mention.id = scenario == 'wrong-target-type' ? accountId
                : scenario == 'missing-target' ? '005000000000XYZ' : actorId;
            ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
            if (scenario == 'literal-at') {
                before.text = 'Review with @' + actorName + ' today.';
                body.messageSegments = new List<ConnectApi.MessageSegmentInput>{before};
            } else if (scenario == 'mention-only') {
                body.messageSegments = new List<ConnectApi.MessageSegmentInput>{mention};
            } else {
                body.messageSegments = new List<ConnectApi.MessageSegmentInput>{before, mention, after};
            }
            ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
            input.subjectId = accountId;
            input.body = body;
            if (scenario != 'helper-default') {
                input.feedElementType = ConnectApi.FeedElementType.FeedItem;
            }

            ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(null, input);
            Id postId = (Id) posted.id;
            FeedItem stored = [SELECT ParentId, Body, Type, IsRichText FROM FeedItem WHERE Id = :postId];
            String normalizedStored = stored.Body == null ? null : stored.Body.replace(actorId, '<ACTOR_ID>')
                .replace(actorId.substring(0, 15), '<ACTOR_ID>').replace(actorName, '<ACTOR>');
            System.debug('GLADE_RICH_FEED=' + JSON.serialize(new Map<String, Object>{
                'scenario' => scenario, 'stage' => 'stored', 'sameParent' => stored.ParentId == account.Id,
                'type' => stored.Type, 'isRichText' => stored.IsRichText, 'body' => normalizedStored
            }));

            ConnectApi.FeedElement read = ConnectApi.ChatterFeeds.getFeedElement(null, posted.id);
            ConnectApi.FeedElement listed;
            ConnectApi.FeedElementPage feed = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(
                null, ConnectApi.FeedType.Record, accountId);
            for (ConnectApi.FeedElement item : feed.elements) {
                if (item.id == posted.id) listed = item;
            }
            Map<String, ConnectApi.FeedElement> snapshots = new Map<String, ConnectApi.FeedElement>{
                'post' => posted, 'read' => read, 'list' => listed
            };
            for (String stage : new List<String>{'post', 'read', 'list'}) {
                ConnectApi.FeedElement item = snapshots.get(stage);
                List<Object> segments = new List<Object>();
                if (item != null && item.body != null && item.body.messageSegments != null) {
                    for (ConnectApi.MessageSegment segment : item.body.messageSegments) {
                        String text = segment.text == null ? null : segment.text.replace(actorName, '<ACTOR>');
                        Map<String, Object> row = new Map<String, Object>{
                            'type' => String.valueOf(segment.type), 'text' => text
                        };
                        if (segment instanceof ConnectApi.MentionSegment) {
                            ConnectApi.MentionSegment output = (ConnectApi.MentionSegment) segment;
                            row.put('subjectMatchesActor', output.record != null && (Id) output.record.id == UserInfo.getUserId());
                            row.put('accessible', output.accessible);
                            row.put('nameMatchesActor', output.name == actorName);
                        }
                        segments.add(row);
                    }
                }
                System.debug('GLADE_RICH_FEED=' + JSON.serialize(new Map<String, Object>{
                    'scenario' => scenario, 'stage' => stage, 'found' => item != null,
                    'sameId' => item != null && item.id == posted.id,
                    'isFeedItem' => item != null && item instanceof ConnectApi.FeedItem,
                    'isRichText' => item != null && item.body != null ? item.body.isRichText : null,
                    'body' => item != null && item.body != null && item.body.text != null
                        ? item.body.text.replace(actorName, '<ACTOR>') : null,
                    'segments' => segments
                }));
            }
        } catch (Exception error) {
            String message = error.getMessage();
            if (message != null) {
                message = message.replace(accountId, '<PARENT_ID>').replace(actorId, '<ACTOR_ID>')
                    .replace(actorId.substring(0, 15), '<ACTOR_ID>').replace(actorName, '<ACTOR>');
            }
            System.debug('GLADE_RICH_FEED=' + JSON.serialize(new Map<String, Object>{
                'scenario' => scenario, 'stage' => 'error', 'type' => error.getTypeName(), 'message' => message
            }));
        }
    }
} finally {
    Database.rollback(start);
}
