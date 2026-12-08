public without sharing class EvProbe {
    public static String err(Exception e) { return e.getTypeName() + '|' + e.getMessage(); }
    static void seed() {
        if (Database.countQuery('SELECT COUNT() FROM Probe__c', AccessLevel.SYSTEM_MODE) < 2) {
            Database.insert(new List<Probe__c>{new Probe__c(Name = 'seed1', Val__c = 'v'), new Probe__c(Name = 'seed2', Val__c = 'v')}, AccessLevel.SYSTEM_MODE);
        }
    }
    static String bulkRes(List<Database.SaveResult> rs) {
        List<String> parts = new List<String>();
        for (Database.SaveResult r : rs) { parts.add(r.isSuccess() ? 'S' : 'F:' + r.getErrors()[0].getStatusCode() + ':' + r.getErrors()[0].getMessage()); }
        return String.join(parts, ',');
    }

    public static String tryRun(String what) {
        try {
            seed();
            List<Probe__c> seeds = Database.query('SELECT Id FROM Probe__c ORDER BY CreatedDate, Id LIMIT 2', AccessLevel.SYSTEM_MODE);
            Id pid = seeds[0].Id;
            Id pid2 = seeds[1].Id;
            if (what == 'dbInsertName') { Database.insert(new Probe__c(Name = 'u'), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbInsertVal') { Database.insert(new Probe__c(Name = 'u', Val__c = 'x'), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbInsertNum') { Database.insert(new Probe__c(Name = 'u', Num__c = 1), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbInsertChk') { Database.insert(new Probe__c(Name = 'u', Chk__c = true), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbInsertDt') { Database.insert(new Probe__c(Name = 'u', Dt__c = Date.today()), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbInsertGr') { Database.insert(new Probe__c(Name = 'u', Gr__c = 'x'), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbInsertAccount') { Database.insert(new Account(Name = 'u'), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbUpdateName') { Database.update(new Probe__c(Id = pid, Name = 'n2'), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbUpdateVal') { Database.update(new Probe__c(Id = pid, Val__c = 'y'), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbUpdateNum') { Database.update(new Probe__c(Id = pid, Num__c = 2), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbUpdateGr') { Database.update(new Probe__c(Id = pid, Gr__c = 'y'), AccessLevel.USER_MODE); return 'ok'; }
            if (what == 'dbBulkMixed') { return bulkRes(Database.insert(new List<Probe__c>{new Probe__c(Name = 'b1', Val__c = 'x'), new Probe__c(Name = 'b2')}, false, AccessLevel.USER_MODE)); }
            if (what == 'dbBulkAllDenied') { return bulkRes(Database.insert(new List<Probe__c>{new Probe__c(Name = 'b1', Val__c = 'x'), new Probe__c(Name = 'b2', Num__c = 3)}, false, AccessLevel.USER_MODE)); }
            if (what == 'dbBulkAllowed') { return bulkRes(Database.insert(new List<Probe__c>{new Probe__c(Name = 'b1'), new Probe__c(Name = 'b2')}, false, AccessLevel.USER_MODE)); }
            if (what == 'dbBulkGranted') { return bulkRes(Database.insert(new List<Probe__c>{new Probe__c(Name = 'b1', Gr__c = 'x'), new Probe__c(Name = 'b2', Val__c = 'x')}, false, AccessLevel.USER_MODE)); }
            if (what == 'dbBulkAccount') { return bulkRes(Database.insert(new List<Account>{new Account(Name = 'b1'), new Account(Name = 'b2')}, false, AccessLevel.USER_MODE)); }
            if (what == 'dbBulkUpdateMixed') { return bulkRes(Database.update(new List<Probe__c>{new Probe__c(Id = pid, Val__c = 'y'), new Probe__c(Id = pid2, Name = 'z')}, false, AccessLevel.USER_MODE)); }
            if (what == 'dbBulkAllOrNone') { return bulkRes(Database.insert(new List<Probe__c>{new Probe__c(Name = 'b1', Val__c = 'x'), new Probe__c(Name = 'b2')}, true, AccessLevel.USER_MODE)); }
            if (what.startsWith('st')) {
                Type t = Type.forName('EvStmt');
                if (t == null) { return 'noEvStmt'; }
                return ((EvRun) t.newInstance()).run(what);
            }
        } catch (Exception e) {
            return err(e);
        }
        return 'none';
    }

    static String idKind(Id uid) {
        List<Account> seeds = Database.query('SELECT CreatedById FROM Account WHERE Name = \'OBS-SEED\' LIMIT 1', AccessLevel.SYSTEM_MODE);
        List<Account> runas = Database.query('SELECT CreatedById FROM Account WHERE Name = \'OBS-RUNAS\' LIMIT 1', AccessLevel.SYSTEM_MODE);
        List<User> ap = Database.query('SELECT Id FROM User WHERE UserType = \'AutomatedProcess\' LIMIT 1', AccessLevel.SYSTEM_MODE);
        if (!ap.isEmpty() && ap[0].Id == uid) { return 'automatedProcess'; }
        if (!runas.isEmpty() && (Id) runas[0].get('CreatedById') == uid) { return 'runAsUser'; }
        if (!seeds.isEmpty() && (Id) seeds[0].get('CreatedById') == uid) { return 'testRunner'; }
        return 'other';
    }
    public static final List<String> KEYS = new List<String>{'dbInsertName', 'dbInsertVal', 'dbInsertNum', 'dbInsertChk', 'dbInsertDt', 'dbInsertGr', 'dbInsertAccount',
        'dbUpdateName', 'dbUpdateVal', 'dbUpdateNum', 'dbUpdateGr', 'dbBulkMixed', 'dbBulkAllDenied', 'dbBulkAllowed', 'dbBulkGranted', 'dbBulkAccount', 'dbBulkUpdateMixed', 'dbBulkAllOrNone',
        'stInsertName', 'stInsertVal', 'stInsertNum', 'stInsertChk', 'stInsertDt', 'stInsertGr', 'stInsertAccount', 'stUpdateName', 'stUpdateVal', 'stUpdateNum', 'stUpdateGr', 'stBulkVal'};
    public static Map<String, Object> probe() {
        Map<String, Object> o = new Map<String, Object>();
        o.put('userType', UserInfo.getUserType());
        o.put('userId', idKind(UserInfo.getUserId()));
        o.put('isFuture', System.isFuture());
        o.put('isQueueable', System.isQueueable());
        for (String k : KEYS) { o.put(k, tryRun(k)); }
        return o;
    }
    static final String DENIED = 'System.DmlException|Operation failed due to fields being inaccessible on Sobject Probe__c, check errors on Exception or Result! ';
    static final String BULKMSG = 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Operation failed due to fields being inaccessible on Sobject Probe__c, check errors on Exception or Result!  fieldNames: ';
    static String compact(Object v) {
        String t = String.valueOf(v);
        if (t == 'ok') { return 'o'; }
        return t.replace(DENIED, 'D').replace(BULKMSG, 'B:');
    }
    public static void record(String ctx) {
        Map<String, Object> o = probe();
        List<Object> compactValues = new List<Object>();
        for (String k : KEYS) { compactValues.add(compact(o.get(k))); }
        Map<String, Object> c = new Map<String, Object>{'userType' => o.get('userType'), 'userId' => o.get('userId'), 'isFuture' => o.get('isFuture'), 'isQueueable' => o.get('isQueueable'), 'v' => compactValues};
        Database.insert(new Account(Name = 'OBS:' + ctx, Description = JSON.serialize(c)), AccessLevel.SYSTEM_MODE);
    }
    public class Q implements Queueable {
        String ctx; Boolean chain; Boolean fin;
        public Q(String ctx, Boolean chain, Boolean fin) { this.ctx = ctx; this.chain = chain; this.fin = fin; }
        public void execute(QueueableContext c) {
            if (fin) { System.attachFinalizer(new Fin(ctx + ':finalizer')); }
            EvProbe.record(ctx + ':queueable');
            if (chain) { System.enqueueJob(new Q(ctx + ':child', false, false)); }
        }
    }
    public class Fin implements Finalizer {
        String ctx;
        public Fin(String ctx) { this.ctx = ctx; }
        public void execute(FinalizerContext c) { EvProbe.record(ctx); }
    }
    @future public static void fut(String ctx) { record(ctx); }
    public static void onEvent(String note) {
        record(note + ':trigger');
        if (note == 'fut') { fut('fut:future'); }
        else if (note == 'que') { System.enqueueJob(new Q('que', false, false)); }
        else if (note == 'chain') { System.enqueueJob(new Q('chain', true, false)); }
        else if (note == 'fin') { System.enqueueJob(new Q('fin', false, true)); }
    }
}
