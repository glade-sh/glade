public class LgBatch implements Database.Batchable<Integer> {
    public String failAt; public LgBatch(String f) { failAt = f; }
    void check(String at) { System.debug('LG|batch ' + at + ' cpu=' + Limits.getCpuTime()); if (failAt == at) { Integer x = 1 / 0; } }
    public Iterable<Integer> start(Database.BatchableContext c) { check('start'); return new List<Integer>{ 1, 2, 3 }; }
    public void execute(Database.BatchableContext c, List<Integer> l) { check('execute' + l[0]); }
    public void finish(Database.BatchableContext c) { check('finish'); }
}
