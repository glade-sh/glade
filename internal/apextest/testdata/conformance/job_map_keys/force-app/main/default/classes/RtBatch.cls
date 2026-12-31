public class RtBatch implements Database.Batchable<Integer>, Database.Stateful {
    public Map<RtKey, String> m = new Map<RtKey, String>(); public Set<RtKey> set1 = new Set<RtKey>(); public RtKey one; public String said = '';
    public RtBatch() { for (String k : new List<String>{ 'a', 'b', 'c' }) { RtKey x = new RtKey(k); if (one == null) one = x; m.put(x, k); set1.add(x); } RtKey.now(); }
    public Iterable<Integer> start(Database.BatchableContext c) { said += 'start: ' + RtKey.now(); return new List<Integer>{ 1, 2 }; }
    public void execute(Database.BatchableContext c, List<Integer> l) {
        String s = 'start ' + RtKey.now(); s += ' | size ' + m.size() + ' ' + RtKey.now(); Boolean b = m.containsKey(new RtKey('a')); s += ' | containsKey ' + b + ' ' + RtKey.now(); b = set1.contains(new RtKey('b')); s += ' | set contains ' + b + ' ' + RtKey.now(); s += ' | same object ' + m.containsKey(one) + ' ' + RtKey.now();
        said += ' || execute: ' + s;
    }
    public void finish(Database.BatchableContext c) { said += ' || finish: ' + RtKey.now(); insert new RtObj__c(Name = 'batch', Say__c = said); }
}
