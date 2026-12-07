@IsTest(SeeAllData=false)
private class PaginationCursorFetchTest {
    // Record ids are labeled by readback position ($account1, $account2, ...)
    // so the emitted observation matches the scrubbed native rows.
    private static Map<Id, String> labels;

    private static List<Object> counters() {
        return new List<Object>{Limits.getQueries(), Limits.getQueryRows(),
            Limits.getApexPaginationCursors(), Limits.getApexPaginationCursorRows()};
    }
    private static List<Id> idsOf(List<SObject> rows) {
        List<Id> ids = new List<Id>();
        for (SObject row : rows) { ids.add((Id)row.get('Id')); }
        return ids;
    }
    private static void labelByReadback(List<Id> readback) {
        labels = new Map<Id, String>();
        for (Integer i = 0; i < readback.size(); i++) {
            labels.put(readback[i], '$account' + (i + 1));
        }
    }
    private static List<String> labeled(List<Id> ids) {
        List<String> out = new List<String>();
        for (Id id : ids) { out.add(labels.get(id)); }
        return out;
    }
    private static List<SObject> readOwned(Set<Id> ids) {
        return Database.queryWithBinds('SELECT Id FROM Account WHERE Id IN :ids ORDER BY Id',
            new Map<String,Object>{'ids' => ids}, AccessLevel.SYSTEM_MODE);
    }
    private static Database.PaginationCursor createCursor(Set<Id> ids) {
        return Database.getPaginationCursorWithBinds(
            'SELECT Id FROM Account WHERE Id IN :ids ORDER BY Id',
            new Map<String,Object>{'ids' => ids}, AccessLevel.SYSTEM_MODE);
    }
    private static Map<String,Object> page(Database.PaginationCursor cursor,
                                            Integer startIndex, Integer pageSize) {
        Map<String,Object> row = new Map<String,Object>{
            'b' => counters()};
        Database.CursorFetchResult fetched;
        try {
            fetched = cursor.fetchPage(startIndex, pageSize);
            row.put('a', counters());
        } catch (Exception e) {
            row.put('a', counters());
            row.put('e', new List<Object>{'fetchPage', e.getTypeName(), e.getMessage()});
            return row;
        }
        // Each getter is isolated so a metadata failure cannot hide record membership.
        try { row.put('r', labeled(idsOf(fetched.getRecords()))); }
        catch (Exception e) { row.put('re', new List<Object>{'getRecords', e.getTypeName(), e.getMessage()}); }
        try { row.put('n', fetched.getNextIndex()); }
        catch (Exception e) { row.put('ne', new List<Object>{'getNextIndex', e.getTypeName(), e.getMessage()}); }
        try { row.put('d', fetched.getNumDeletedRecords()); }
        catch (Exception e) { row.put('de', new List<Object>{'getNumDeletedRecords', e.getTypeName(), e.getMessage()}); }
        return row;
    }
    private static Map<String,Object> independentWindow(Set<Id> ids,
                                                        Integer startIndex, Integer pageSize) {
        Map<String,Object> row = new Map<String,Object>();
        try {
            Database.PaginationCursor cursor = createCursor(ids);
            row.put('p', page(cursor, startIndex, pageSize));
        } catch (Exception e) {
            row.put('e', new List<Object>{'createCursor', e.getTypeName(), e.getMessage()});
        }
        return row;
    }

    @IsTest static void fetchAccounting() {
        Map<String,Object> observations = new Map<String,Object>();
        String stage = 'fixtureInsert';
        try {
            Account fixture = new Account(Name='Pagination Fetch One');
            insert as system fixture;
            Set<Id> ids = new Set<Id>{fixture.Id};
            stage = 'fixtureReadback';
            List<Id> readback = idsOf(readOwned(ids));
            labelByReadback(readback);
            observations.put('i', labels.get(fixture.Id));
            observations.put('r', labeled(readback));
            observations.put('f', readback.size() == 1 && readback[0] == fixture.Id);
            if (readback.size() == 1 && readback[0] == fixture.Id) {
                stage = 'createCursor';
                observations.put('b', counters());
                Database.PaginationCursor cursor = createCursor(ids);
                observations.put('a', counters());
                stage = 'p1';
                observations.put('p1', page(cursor, 0, 1));
                stage = 'p2';
                observations.put('p2', page(cursor, 0, 1));
                stage = 'noOperationControl';
                observations.put('nb', counters());
                observations.put('na', counters());
            }
        } catch (Exception e) {
            observations.put('e', new List<Object>{stage, e.getTypeName(), e.getMessage()});
        }
        System.assert(false, 'OBSERVED|fetchAccounting|' + JSON.serialize(observations));
    }

    @IsTest static void postCreationDelete() {
        Map<String,Object> observations = new Map<String,Object>();
        String stage = 'fixtureInsert';
        try {
            List<Account> fixtures = new List<Account>{
                new Account(Name='Pagination Fetch A'),
                new Account(Name='Pagination Fetch B'),
                new Account(Name='Pagination Fetch C')};
            insert as system fixtures;
            Set<Id> ids = new Map<Id,Account>(fixtures).keySet();
            stage = 'fixtureReadback';
            List<Id> readback = idsOf(readOwned(ids));
            labelByReadback(readback);
            observations.put('r', labeled(readback));
            observations.put('f', readback.size() == 3);
            if (readback.size() == 3) {
                stage = 'control';
                observations.put('control', independentWindow(ids, 0, 1));
                stage = 'createCandidateCursor';
                observations.put('b', counters());
                Database.PaginationCursor cursor = createCursor(ids);
                observations.put('a', counters());
                Account victim = new Account(Id=readback[0]);
                observations.put('victim', labels.get(victim.Id));
                stage = 'deleteOwnedFirstRow';
                delete as system victim;
                stage = 'verifyOwnedDeletion';
                List<Id> remaining = idsOf(readOwned(ids));
                observations.put('left', labeled(remaining));
                Boolean deletionAdmitted = remaining.size() == 2 && !remaining.contains(victim.Id);
                observations.put('d', deletionAdmitted);
                if (deletionAdmitted) {
                    stage = 'postDeleteFetch';
                    observations.put('post', page(cursor, 0, 1));
                }
            }
        } catch (Exception e) {
            observations.put('e', new List<Object>{stage, e.getTypeName(), e.getMessage()});
        }
        System.assert(false, 'OBSERVED|postCreationDelete|' + JSON.serialize(observations));
    }
}
