public with sharing class G2QSuggest {
    public static String observe(Id readableContactId, Id hiddenContactId) {
        Search.SuggestionResults response = Search.suggest('Gladecontactprobe', 'Contact', null);
        List<Id> found = new List<Id>();
        for (Search.SuggestionResult result : response.getSuggestionResults()) {
            SObject record = result.getSObject();
            if (record != null) found.add((Id)record.get('Id'));
        }
        return G2QRows.counts(found, readableContactId, hiddenContactId);
    }
}
