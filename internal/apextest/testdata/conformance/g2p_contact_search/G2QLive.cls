public with sharing class G2QLive {
    public static String observe(Id readableContactId, Id hiddenContactId) {
        List<List<SObject>> matches = [FIND 'Gladecontactprobe*' IN NAME FIELDS RETURNING Contact(Id)];
        List<Id> found = new List<Id>();
        for (SObject item : matches[0]) found.add((Id)item.get('Id'));
        return G2QRows.counts(found, readableContactId, hiddenContactId);
    }
}
