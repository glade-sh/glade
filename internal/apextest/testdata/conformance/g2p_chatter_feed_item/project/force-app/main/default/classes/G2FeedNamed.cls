@IsTest private class G2FeedNamed {
    private static Map<String, Object> observe(String probe) {
        Map<String, Object> row = new Map<String, Object>();
        try {
            ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
            input.subjectId = 'me';
            input.feedElementType = ConnectApi.FeedElementType.FeedItem;
            ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
            ConnectApi.TextSegmentInput text = new ConnectApi.TextSegmentInput();
            text.text = 'Synthetic message';
            body.messageSegments = new List<ConnectApi.MessageSegmentInput>{text};
            input.body = body;
            String communityId = null;
            if (probe == 'explicitUser') {
                input.subjectId = UserInfo.getUserId();
            }
            if (probe == 'onRecord') {
                Account a = new Account(Name='Synthetic Chatter sample');
                insert a;
                input.subjectId = a.Id;
            }
            if (probe == 'onGroup') {
                CollaborationGroup grp = new CollaborationGroup(Name='Synthetic message group', CollaborationType='Public');
                insert grp;
                input.subjectId = grp.Id;
            }
            if (probe == 'community') {
                List<SObject> networks = Database.query('SELECT Id FROM Network LIMIT 1');
                if (networks.isEmpty()) {
                    return new Map<String, Object>{'availableNetworks' => 0};
                }
                communityId = (String)networks[0].get('Id');
            }
            if (probe == 'mention') {
                ConnectApi.MentionSegmentInput who = new ConnectApi.MentionSegmentInput();
                who.id = UserInfo.getUserId();
                body.messageSegments.add(who);
            }
            if (probe == 'markup') {
                ConnectApi.MarkupBeginSegmentInput beginTag = new ConnectApi.MarkupBeginSegmentInput();
                ConnectApi.MarkupEndSegmentInput endTag = new ConnectApi.MarkupEndSegmentInput();
                beginTag.markupType = ConnectApi.MarkupType.Bold;
                endTag.markupType = ConnectApi.MarkupType.Bold;
                body.messageSegments = new List<ConnectApi.MessageSegmentInput>{beginTag, text, endTag};
            }
            if (probe == 'capability') {
                ConnectApi.FeedElementCapabilitiesInput capabilities = new ConnectApi.FeedElementCapabilitiesInput();
                ConnectApi.PollCapabilityInput poll = new ConnectApi.PollCapabilityInput();
                poll.choices = new List<String>{'One', 'Two'};
                capabilities.poll = poll;
                input.capabilities = capabilities;
            }
            ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(communityId, input);
            if (probe == 'serialized') {
                Map<String, Object> fields = (Map<String, Object>)JSON.deserializeUntyped(JSON.serialize(posted));
                for (String field : fields.keySet()) {
                    Object val = fields.get(field);
                    if (val instanceof Map<String, Object>) {
                        row.put(field, '<object>');
                    } else if (val instanceof List<Object>) {
                        row.put(field, '<list>');
                    } else if (val != null && new Set<String>{'id','url','createdDate','modifiedDate','relativeCreatedDate','relativeModifiedDate','photoUrl'}.contains(field)) {
                        row.put(field, String.isBlank(String.valueOf(val)) ? '' : '<generated>');
                    } else {
                        row.put(field, val);
                    }
                }
            } else if (probe == 'subtypeFields') {
                Map<String, Object> fields = (Map<String, Object>)JSON.deserializeUntyped(JSON.serialize(posted));
                Set<String> inherited = new Set<String>{'body', 'capabilities', 'createdDate', 'feedElementType', 'header', 'id', 'modifiedDate', 'parent', 'relativeCreatedDate', 'url'};
                for (String field : fields.keySet()) {
                    if (!inherited.contains(field)) {
                        row.put(field, fields.get(field));
                    }
                }
            } else {
                row.put('isFeedItem', posted instanceof ConnectApi.FeedItem);
                try {
                    ConnectApi.FeedItem concrete = (ConnectApi.FeedItem)posted;
                    row.put('castNonNull', concrete != null);
                } catch (System.TypeException error) {
                    row.put('castError', error.getMessage());
                }
                try {
                    Date impossible = (Date)(Object)posted;
                    row.put('dateCast', true);
                } catch (System.TypeException error) {
                    row.put('typeDiagnostic', error.getMessage());
                }
            }
        } catch (Exception error) {
            row.put('error', error.getTypeName());
            row.put('message', error.getMessage());
        }
        return row;
    }

    @IsTest(SeeAllData=true) static void personal() {
        System.assert(false, 'OBSERVED|personal|' + JSON.serialize(observe('personal')));
    }

    @IsTest(SeeAllData=true) static void explicitUser() {
        System.assert(false, 'OBSERVED|explicitUser|' + JSON.serialize(observe('explicitUser')));
    }

    @IsTest(SeeAllData=true) static void onRecord() {
        System.assert(false, 'OBSERVED|onRecord|' + JSON.serialize(observe('onRecord')));
    }

    @IsTest(SeeAllData=true) static void onGroup() {
        System.assert(false, 'OBSERVED|onGroup|' + JSON.serialize(observe('onGroup')));
    }

    @IsTest(SeeAllData=true) static void community() {
        System.assert(false, 'OBSERVED|community|' + JSON.serialize(observe('community')));
    }

    @IsTest(SeeAllData=true) static void mention() {
        System.assert(false, 'OBSERVED|mention|' + JSON.serialize(observe('mention')));
    }

    @IsTest(SeeAllData=true) static void markup() {
        System.assert(false, 'OBSERVED|markup|' + JSON.serialize(observe('markup')));
    }

    @IsTest(SeeAllData=true) static void capability() {
        System.assert(false, 'OBSERVED|capability|' + JSON.serialize(observe('capability')));
    }

    @IsTest(SeeAllData=true) static void serialized() {
        System.assert(false, 'OBSERVED|serialized|' + JSON.serialize(observe('serialized')));
    }

    @IsTest(SeeAllData=true) static void subtypeFields() {
        System.assert(false, 'OBSERVED|subtypeFields|' + JSON.serialize(observe('subtypeFields')));
    }

    @IsTest static void siloed() {
        System.assert(false, 'OBSERVED|siloed|' + JSON.serialize(observe('personal')));
    }

    @IsTest static void constructed() {
        ConnectApi.FeedElement element = new ConnectApi.FeedItem();
        System.assert(false, 'OBSERVED|constructed|' + JSON.serialize(new Map<String, Object>{
            'isFeedItem' => element instanceof ConnectApi.FeedItem,
            'serialized' => (Map<String, Object>)JSON.deserializeUntyped(JSON.serialize(element))
        }));
    }
}
