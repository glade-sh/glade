@IsTest
private class CallT {
    @IsTest
    static void delete1() {
        List<Account> rows = CallLog.make(1);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            delete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void undelete1() {
        List<Account> rows = CallLog.make(1);
        insert rows;
        delete rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            undelete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void delete200() {
        List<Account> rows = CallLog.make(200);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            delete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void undelete200() {
        List<Account> rows = CallLog.make(200);
        insert rows;
        delete rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            undelete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertEverySecond200() {
        List<Account> rows = CallLog.half(200, false);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertOldFirst200() {
        List<Account> rows = CallLog.half(200, true);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertAllNew200() {
        List<Account> rows = CallLog.make(200);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertAllOld200() {
        List<Account> rows = CallLog.make(200);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void insert200() {
        List<Account> rows = CallLog.make(200);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            insert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void update200() {
        List<Account> rows = CallLog.make(200);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            update rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void delete201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            delete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void undelete201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        delete rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            undelete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertEverySecond201() {
        List<Account> rows = CallLog.half(201, false);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertOldFirst201() {
        List<Account> rows = CallLog.half(201, true);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertAllNew201() {
        List<Account> rows = CallLog.make(201);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertAllOld201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void insert201() {
        List<Account> rows = CallLog.make(201);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            insert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void update201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            update rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void delete401() {
        List<Account> rows = CallLog.make(401);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            delete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void undelete401() {
        List<Account> rows = CallLog.make(401);
        insert rows;
        delete rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            undelete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertEverySecond401() {
        List<Account> rows = CallLog.half(401, false);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertOldFirst401() {
        List<Account> rows = CallLog.half(401, true);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertAllNew401() {
        List<Account> rows = CallLog.make(401);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertAllOld401() {
        List<Account> rows = CallLog.make(401);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            upsert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void insert401() {
        List<Account> rows = CallLog.make(401);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            insert rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void update401() {
        List<Account> rows = CallLog.make(401);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            update rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void delete1001() {
        List<Account> rows = CallLog.make(1001);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            delete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void undelete1001() {
        List<Account> rows = CallLog.make(1001);
        insert rows;
        delete rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            undelete rows;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void undeletePartial201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        delete rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            Database.undelete(rows, false);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void deletePartial201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            Database.delete(rows, false);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void upsertPartial201() {
        List<Account> rows = CallLog.half(201, false);
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            Database.upsert(rows, false);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void deleteIds201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            Database.delete(new List<Id>(new Map<Id, Account>(rows).keySet()));
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void undeleteIds201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        List<Id> ids = new List<Id>(new Map<Id, Account>(rows).keySet());
        delete rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            Database.undelete(ids);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void deleteQueried201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            delete [SELECT Id FROM Account WHERE Name LIKE 'row %' ORDER BY Id];
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
    @IsTest
    static void undeleteQueried201() {
        List<Account> rows = CallLog.make(201);
        insert rows;
        delete rows;
        CallLog.calls.clear();
        String thrown = 'none';
        try {
            undelete [SELECT Id FROM Account WHERE Name LIKE 'row %' ORDER BY Id ALL ROWS];
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, CallLog.seen(thrown));
    }
}
