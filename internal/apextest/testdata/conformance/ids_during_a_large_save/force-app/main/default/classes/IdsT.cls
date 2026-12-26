@IsTest
private class IdsT {
    @IsTest
    static void insert1() {
        List<Account> held = IdsRun.make(1);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insert200() {
        List<Account> held = IdsRun.make(200);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insert201() {
        List<Account> held = IdsRun.make(201);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insert401() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertPartial401() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            Integer ok = 0;
            for (Database.SaveResult s : Database.insert(held, false)) {
                ok += s.isSuccess() ? 1 : 0;
            }
            r = ok + ' saved';
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertPartialRefused0() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 0';
        String r = 'done';
        try {
            Integer ok = 0;
            for (Database.SaveResult s : Database.insert(held, false)) {
                ok += s.isSuccess() ? 1 : 0;
            }
            r = ok + ' saved';
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertPartialRefused400() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 400';
        String r = 'done';
        try {
            Integer ok = 0;
            for (Database.SaveResult s : Database.insert(held, false)) {
                ok += s.isSuccess() ? 1 : 0;
            }
            r = ok + ' saved';
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertPartialRefused0After() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 0 after';
        String r = 'done';
        try {
            Integer ok = 0;
            for (Database.SaveResult s : Database.insert(held, false)) {
                ok += s.isSuccess() ? 1 : 0;
            }
            r = ok + ' saved';
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertPartialRefused400After() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 400 after';
        String r = 'done';
        try {
            Integer ok = 0;
            for (Database.SaveResult s : Database.insert(held, false)) {
                ok += s.isSuccess() ? 1 : 0;
            }
            r = ok + ' saved';
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertRefused0() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 0';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertRefused400() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 400';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertRefused400After() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 400 after';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertThrows400() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'throw 400';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertThrows400After() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'throw 400 after';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertPartialThrows400() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = 'throw 400';
        String r = 'done';
        try {
            Integer ok = 0;
            for (Database.SaveResult s : Database.insert(held, false)) {
                ok += s.isSuccess() ? 1 : 0;
            }
            r = ok + ' saved';
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertRefusedOneAfter() {
        List<Account> held = IdsRun.make(1);
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 0 after';
        String r = 'done';
        try {
            insert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void upsert401() {
        List<Account> held = IdsRun.make(401);
        List<Account> old = new List<Account>();
        for (Integer i = 0; i < held.size(); i += 2) {
            old.add(held[i]);
        }
        insert old;
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            upsert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void upsertAllNew401() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            upsert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void upsertPartial401() {
        List<Account> held = IdsRun.make(401);
        List<Account> old = new List<Account>();
        for (Integer i = 0; i < held.size(); i += 2) {
            old.add(held[i]);
        }
        insert old;
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            Integer ok = 0;
            for (Database.UpsertResult s : Database.upsert(held, false)) {
                ok += s.isSuccess() ? 1 : 0;
            }
            r = ok + ' saved';
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void upsertRefused400() {
        List<Account> held = IdsRun.make(401);
        List<Account> old = new List<Account>();
        for (Integer i = 0; i < held.size(); i += 2) {
            old.add(held[i]);
        }
        insert old;
        IdsRun.rows = held.clone();
        IdsRun.how = 'refuse 400';
        String r = 'done';
        try {
            upsert held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void rolledBack() {
        List<Account> held = IdsRun.make(2);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            Savepoint sp = Database.setSavepoint();
            insert held;
            Database.rollback(sp);
            r = 'rolled back';
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertStaticItself() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            insert IdsRun.rows;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
    @IsTest
    static void insertAsSObjects() {
        List<Account> held = IdsRun.make(401);
        IdsRun.rows = held.clone();
        IdsRun.how = '';
        String r = 'done';
        try {
            insert (List<SObject>) held;
        } catch (Exception e) {
            r = IdsRun.said(e);
        }
        System.assert(false, IdsRun.finish(r, held));
    }
}
