@IsTest
private class KnowledgeArgsTest {
    private static final String TOP = 'all.Knowledge.getTopViewedArticlesForTopic(String,String,Integer)|';
    private static final String TRENDING = 'all.Knowledge.getTrendingArticles(String,Integer)|';
    private static final String TREND_TOPIC = 'all.Knowledge.getTrendingArticlesForTopic(String,String,Integer)|';
    private static final String TOPIC_ID = '0TO000000000001';

    private static String observe(String method, String communityId, String topicId) {
        try {
            if (method == TOP) {
                ConnectApi.Knowledge.getTopViewedArticlesForTopic(communityId, topicId, 1);
            } else if (method == TRENDING) {
                ConnectApi.Knowledge.getTrendingArticles(communityId, 1);
            } else {
                ConnectApi.Knowledge.getTrendingArticlesForTopic(communityId, topicId, 1);
            }
            return 'OK';
        } catch (Exception e) {
            return 'EX|' + e.getTypeName() + '|' + e.getMessage().replace(UserInfo.getUserId(), '{userId}');
        }
    }

    @IsTest static void arguments() {
        Map<String, String> inputs = new Map<String, String>{
            'bad' => 'abc', 'me' => 'me', 'null' => null,
            'topic' => TOPIC_ID, 'user' => UserInfo.getUserId()
        };
        List<String> rows = new List<String>();
        for (String label : inputs.keySet()) {
            String value = inputs.get(label);
            rows.add(TOP + 'communityId=' + label + '\t' + observe(TOP, value, null));
            rows.add(TOP + 'topicId=' + label + '\t' + observe(TOP, null, value));
            String communityResult = observe(TREND_TOPIC, value, null);
            rows.add(TREND_TOPIC + 'communityId=' + label + '\t' + communityResult);
            if (label == 'user') {
                System.assertEquals(communityResult, observe(TREND_TOPIC, value, TOPIC_ID));
            }
            // Valid trending calls fail outside the catch and run in their own test methods.
            if (label != 'null') {
                rows.add(TRENDING + 'communityId=' + label + '\t' + observe(TRENDING, value, null));
            }
            if (label != 'topic') {
                rows.add(TREND_TOPIC + 'topicId=' + label + '\t' + observe(TREND_TOPIC, null, value));
            }
        }
        System.assert(false, 'ROWS\n' + String.join(rows, '\n') + '\nEND');
    }

    @IsTest static void prefixes() {
        List<String> topCommunities = new List<String>();
        List<String> topTopics = new List<String>();
        List<String> trendingCommunities = new List<String>();
        List<String> trendingTopics = new List<String>();
        String badCommunity = 'EX|ConnectApi.ConnectApiException|Illegal value for parameter: \'communityId\': ';
        String badTopic = 'EX|ConnectApi.ConnectApiException|Illegal value for parameter: \'topicId\': ';
        ConnectApi.KnowledgeArticleVersionCollection empty = new ConnectApi.KnowledgeArticleVersionCollection();
        for (String prefix : '{{PREFIXES}}'.split(',')) {
            String id = prefix + '000000000001';
            ConnectApi.Knowledge.setTestGetTrendingArticles(id, 1, empty);
            ConnectApi.Knowledge.setTestGetTrendingArticlesForTopic(null, id, 1, empty);
            if (!observe(TOP, id, null).startsWith(badCommunity)) {
                topCommunities.add(prefix);
            }
            if (!observe(TOP, null, id).startsWith(badTopic)) {
                topTopics.add(prefix);
            }
            if (!observe(TRENDING, id, null).startsWith(badCommunity)) {
                trendingCommunities.add(prefix);
            }
            if (!observe(TREND_TOPIC, null, id).startsWith(badTopic)) {
                trendingTopics.add(prefix);
            }
        }
        List<String> rows = new List<String>{
            TOP + 'communityId prefixes\t' + String.join(topCommunities, ','),
            TOP + 'topicId prefixes\t' + String.join(topTopics, ','),
            TRENDING + 'communityId prefixes\t' + String.join(trendingCommunities, ','),
            TREND_TOPIC + 'topicId prefixes\t' + String.join(trendingTopics, ',')
        };
        System.assert(false, 'ROWS\n' + String.join(rows, '\n') + '\nEND');
    }

    @IsTest static void missingTrending() {
        observe(TRENDING, null, null);
    }

    @IsTest static void missingTrendingTopic() {
        observe(TREND_TOPIC, null, TOPIC_ID);
    }
}
