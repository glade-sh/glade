public with sharing class G2QRows {
    public static String counts(List<Id> rows, Id readableContactId, Id hiddenContactId) {
        Integer readable = 0;
        Integer hidden = 0;
        for (Id item : rows) {
            if (item == readableContactId) readable++;
            if (item == hiddenContactId) hidden++;
        }
        return 'readable=' + readable + ',hidden=' + hidden;
    }
}
