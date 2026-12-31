@IsTest
private class FmLevelTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static FmMid__c mid;
    static void start() { FmTop__c t = new FmTop__c(Name = 't'); insert t; mid = new FmMid__c(Name = 'm', Top__c = t.Id); insert mid; }
    static void run(List<SObject> l, String op) {
        FmState.active = true; String got = 'done'; try { if (op == 'insert') insert l; else if (op == 'delete') delete l; else update l; } catch (DmlException e) { got = e.getMessage(); } FmState.active = false;
        System.assert(false, 'OBS ' + String.join(FmState.log, ' ') + ' result=' + got + ' stored=' + FmState.stored());
    }
    static void ins(String name) { start(); run(new List<SObject>{ new FmDet__c(Name = name, Mid__c = mid.Id, Amount__c = 1) }, 'insert'); }
    static void ren(String name, Decimal amount) { start(); FmDet__c d = new FmDet__c(Name = 'plain', Mid__c = mid.Id, Amount__c = 1); insert d; d = new FmDet__c(Id = d.Id); d.Name = name; if (amount != null) d.Amount__c = amount; run(new List<SObject>{ d }, 'update'); }
    static void two(String name) { start(); run(new List<SObject>{ new FmDet__c(Name = name, Mid__c = mid.Id, Amount__c = 1), new FmDet__c(Name = 'plain', Mid__c = mid.Id, Amount__c = 2) }, 'insert'); }
    @IsTest static void insert_plain() { ins('plain'); }
    @IsTest static void rename_plain() { ren('plain', null); }
    @IsTest static void amount_plain() { ren('plain', 5); }
    @IsTest static void two_plain() { two('plain'); }
    @IsTest static void insert_up() { ins('up'); }
    @IsTest static void rename_up() { ren('up', null); }
    @IsTest static void amount_up() { ren('up', 5); }
    @IsTest static void two_up() { two('up'); }
    @IsTest static void insert_flow() { ins('flow'); }
    @IsTest static void rename_flow() { ren('flow', null); }
    @IsTest static void amount_flow() { ren('flow', 5); }
    @IsTest static void two_flow() { two('flow'); }
}
